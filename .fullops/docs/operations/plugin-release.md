---
title: plugin-release
status: approved
updated: 2026-12-25
owner: ops
tasks: [SAR-PLUGIN-RELEASE-DOC-001-OPS, SAR-PLUGIN-GH-RELEASE-001-OPS, RSI-68, SAR-FASTSHIP-001-OPS, FULLOPS-UPDATE-2.14.0]
summary: "플러그인(로컬 adapter 설치 묶음) 릴리스 절차 정본: 버전·묶음·검증·GitHub 릴리스 게시·서버 가져오기 확인·기록·되돌리기(운영 배포 제외)"
---

# plugin-release

## 0. 범위와 승인

- **운영 배포(relay·mcp·ingress·DB·`.env`)는 이 절차에 없다.** 릴리스에 서버 변경이 필요하면 멈춘다.
- 릴리스 = 버전 올림 → 묶음 5파일 생성·검증 → 해시 기록을 `main`에 커밋 → 태그 `plugin-v<판>`와 GitHub 릴리스 → 서버가 가져가 `install/<판>/`으로 게시 → 공개 확인·기록.
- **게시 = GitHub 릴리스 생성**이다. `[rsi] autonomy = "agent"`여도 사람 승인을 받는다(`fullops.toml`의 `[approval]`, 주인 결정 2026-12-24). 막힌 `gh release create` 명령을 그대로 `fullops decision add --approve '<명령>'`에 주고 그 결정 ID로 묻는다. 질문 카드의 답은 승인으로 세지 않는다.
- **사람 승인이 필요한 것**: 서버 쪽 가져오기(`deploy/knowslink/pull_plugin.py`와 compose 서비스 `plugin-puller`)의 첫 운영 배포와 이후 갱신 배포, 게시한 판 내리기(7절).
- 가져오기가 운영에 배포되기 전에는 서버가 릴리스를 받지 않는다. 그때의 게시는 [부록 A](#부록-a-가져오기-배포-전의-게시-sshscp-사람-승인-필요)를 쓴다.
- 게시된 판은 바꾸지 않는다. 고칠 것이 있으면 다음 판을 낸다.

### 멈출 조건

하나라도 해당하면 다음 단계로 가지 않고 lead에게 출력 그대로 보고한다. 확인을 지우거나 해시를 고쳐 통과시키지 않는다.

| 조건 | 보이는 곳 |
|---|---|
| 시험·검증 명령이 0이 아닌 코드로 끝남, 합격 줄이 없음 | 3절·4절·5.1 |
| 해시 불일치: 두 번 만든 해시가 다름, `RECORD-OK`·`PUBLIC-OK`가 안 나옴 | 4절·5절 |
| 태그·버전 충돌: 태그나 릴리스 `plugin-v<판>`, 공개 `install/<판>/`이 이미 있음, `already exists` | 2절·5절 |
| 서버 변경 필요(아래 1절) | 1절 |
| 서버가 10분 안에 가져가지 않음(확인 주기 2분) | 5.3 |
| 비밀값·비밀번호·새 키를 물음 | 모든 절 |

## 1. 준비

Windows의 Git Bash에서 레포 워크트리 루트에 서서 실행한다. 셸 호출이 새로 시작되면 이 블록을 다시 실행한다. `NEW`는 올릴 판(보통 patch +1), `OLD`는 지금 판이다.

```bash
export PATH="$(cygpath -u "$(git rev-parse --path-format=absolute --git-common-dir)/../.devtools")/node-v22.22.2-win-x64:$PATH"
OLD=$(python -c "import json;print(json.load(open('adapters/.claude-plugin/plugin.json'))['version'])")
NEW=<새 판>                         # 예: OLD=0.1.4 면 0.1.5
OUT=.fullops/local/plugin-release/$NEW-r1   # 이미 있으면 -r2, -r3 (지우지 않는다)
DEPLOYED=5e1463565109abfdf780b24724708209f9f8325c   # 마지막 relay 배포 SHA(D111). 새 배포가 있었으면 그 40자 SHA
node --version                      # 기대: v22.22.2
git status --porcelain              # 기대: 출력 없음
```

릴리스할 것이 있는지, 서버 변경이 필요한지 본다.

```bash
BASE=$(git rev-parse -q --verify "plugin-v$OLD^{commit}" || echo "$DEPLOYED")   # 지난 릴리스 태그, 태그 전(0.1.4)이면 배포 SHA
git diff --stat "$BASE"..HEAD -- adapters scripts/package_plugin.py scripts/autosetup ':!adapters/releases'
git diff --stat "$DEPLOYED"..HEAD -- internal/relay/install_files.go deploy/knowslink/public-ingress.yml
```

- 첫 명령(`git diff` 위쪽): 바뀐 파일이 없거나 묶음에 안 들어가는 파일(시험, `adapters/package.json`)뿐이면 릴리스하지 않고 끝낸다. 애매하면 버전을 올리기 전에 3·4절을 `NEW=$OLD`로(커밋 없이) 돌려 지난 판 해시와 비교한다. 5개가 모두 같으면 릴리스할 것이 없다.
- 둘째 명령: 출력이 있으면 **멈춘다**(설치 파일 이름·공개 경로가 바뀐 것이고 배포가 먼저다). 플러그인이 아직 배포하지 않은 relay API를 쓰는 경우도 같다.

## 2. 버전 올리기

충돌 확인:

```bash
git fetch --tags origin
git tag -l "plugin-v$NEW"                      # 기대: 출력 없음
gh release view "plugin-v$NEW" --repo tourbut/KnowsLink   # 기대: release not found
curl -s -o /dev/null -w '%{http_code}\n' "https://link.knowslog.com/install/$NEW/knowslink-setup.ps1"   # 기대: 404 (429면 60초 뒤 다시)
```

버전이 있는 곳은 `adapters/.{claude,codex,cursor,grok}-plugin/plugin.json`, `adapters/manifest.json`, `adapters/src/mcp.ts`(MCP `serverInfo`), `adapters/README.md`, `docs/hosts.md`다. 묶음 도구는 claude `plugin.json`에서 판을 읽는다.

```bash
git grep -lF "$OLD" -- adapters docs/hosts.md ':!adapters/package-lock.json' | xargs sed -i "s/${OLD//./\\.}/$NEW/g"
git grep -nF "$OLD" -- adapters docs/hosts.md ':!adapters/package-lock.json'   # 기대: 출력 없음
git diff --stat                                                                # 기대: 위 파일들만
```

`docs/hosts.md`의 "<판>가 현재 설치기 버전이다(게시 전까지 …)" 문장은 괄호 안의 판을 눈으로 고친다. 고친 뒤 바로 커밋한다(3·4절은 커밋한 깨끗한 트리에서 만들므로 다시 만들어 대조할 일이 없다).

```bash
git commit -am "release: plugin $NEW version bump" && BUILT=$(git rev-parse HEAD)   # 묶음을 만든 커밋
git status --porcelain              # 기대: 출력 없음
```

**게시하는 바이트는 `main`에 병합된 내용과 같아야 한다**(5.2의 `BUILT` 대조).

## 3. 설치·빌드

```bash
mkdir -p "$OUT"
{ npm ci --prefix adapters && npm run build --prefix adapters; } > "$OUT/npm.log" 2>&1; echo $?   # 기대: 0
```

여기서 `npm run check`·`npm test`·`test_get_registered.py`를 따로 돌리지 않는다. 5.1의 `fullops lint`(`make lint`·`make test`)가 셋을 모두 포함하며 릴리스 한 번에 시험은 그때 한 번 돈다.

## 4. 묶음 생성·검증

```bash
python scripts/package_plugin.py --verify > "$OUT/verify.log" 2>&1; echo $?     # 기대: 0
grep -E 'exit=|PASS|sha256' "$OUT/verify.log"
```

합격: `... extracted standalone MCP test exit=0` 5줄(grok, claude, codex, claude-desktop, orca-linux)과 `... preparation/private-folder boundaries PASS` 3줄(grok, claude, codex). `exit=`이 0이 아닌 줄이 있으면 멈춘다.

```bash
python scripts/package_plugin.py --release "$OUT/a" && python scripts/package_plugin.py --release "$OUT/b"
(cd "$OUT/a/$NEW" && sha256sum *) > "$OUT/sha256.txt"
(cd "$OUT/b/$NEW" && sha256sum *) | diff - "$OUT/sha256.txt" && echo REPRODUCIBLE   # 기대: REPRODUCIBLE
cat "$OUT/sha256.txt"
```

기대 파일은 정확히 5개다: `knowslink-claude-plugin.zip`, `knowslink-codex-plugin.zip`, `knowslink-orca-linux.tar.gz`, `knowslink-setup.ps1`, `knowslink-setup.sh`.

설치기 고정값과 설치 시험:

```bash
A="$OUT/a/$NEW"
grep -c $'\r' "$A/knowslink-setup.ps1" "$A/knowslink-setup.sh"        # 기대: 둘 다 :0
grep -n "^\$Version = \|^\$Base = " "$A/knowslink-setup.ps1"           # 기대: 둘 다 <새 판>
grep -n '^VERSION=\|^BASE=' "$A/knowslink-setup.sh"                    # 기대: 둘 다 <새 판>
python -m zipfile -e "$A/knowslink-claude-plugin.zip" "$OUT/x"
claude plugin validate "$OUT/x/knowslink"      # 기대: ✔ Validation passed (경고 허용)
claude plugin validate "$OUT/x"                # 기대: ✔ Validation passed (경고 허용)
```

## 5. 게시 — GitHub 릴리스

서버의 가져오기는 2분마다(무인증 GitHub API 시간당 60회 한도 안, 60초면 한도에 닿는다) `plugin-v*` 릴리스(초안·prerelease 제외)를 보고, 아래가 모두 맞는 판만 `install/<판>/`으로 옮긴다.

1. 자산 6개(묶음 5파일 + `SHA256SUMS`)가 있고 내려받은 파일이 `SHA256SUMS`와 같다.
2. `SHA256SUMS`가 `main`의 `adapters/releases/<판>.sha256`과 같다.
3. 태그가 가리키는 커밋이 `main`의 조상이다.
4. 설치기 두 개가 그 판·주소·묶음 해시에 고정돼 있다.

하나라도 틀리면 서버에 `install/.<판>.failed-<시각>`이 남고 **그 판은 다시 시도하지 않는다**(다음 판을 낸다). 네트워크 오류는 다음 주기에 다시 시도한다. 이미 있는 판 폴더는 건드리지 않는다.

### 5.1 해시 기록을 main에 넣기

```bash
(cd "$OUT/a/$NEW" && sha256sum *) | sed 's/ \*/  /' > "$OUT/SHA256SUMS"
mkdir -p adapters/releases && cp "$OUT/SHA256SUMS" "adapters/releases/$NEW.sha256"
git add "adapters/releases/$NEW.sha256" && git commit -m "release: plugin $NEW hash record"
fullops lint --from <기준>              # 기대: ERROR 0, product-lint·product-test 모두 passed(skipped면 멈춘다)
```

lint 뒤에는 `.fullops/` 기록만 커밋한다. 그러면 `fullops merge`가 이 통과 기록을 다시 쓴다(`lint: worker의 lint 결과를 재사용했다`). main이 그 사이 앞섰으면 merge가 한 번 더 돈다. 레포 규칙대로 `main`에 넣어 push한다.

### 5.2 태그와 릴리스

```bash
git fetch origin && SHA=$(git rev-parse origin/main)
git show "$SHA:adapters/releases/$NEW.sha256" | diff - "$OUT/SHA256SUMS" && echo RECORD-OK   # 기대: RECORD-OK
git diff --stat "$BUILT" "$SHA" -- adapters scripts/package_plugin.py scripts/autosetup ':!adapters/releases'   # 기대: 출력 없음(있으면 3절부터 다시)
# 담긴 항목. OLD는 지난 판(2절 뒤 1절 블록을 다시 돌렸으면 직접 적는다)
git log --oneline "plugin-v$OLD..$SHA" -- adapters scripts/package_plugin.py scripts/autosetup ':!adapters/releases' |
  grep -oE 'RSI-[0-9]+|SAR-[A-Z0-9-]+' | sort -u | while read -r k; do echo "$k $(grep -m1 '^summary:' ".fullops/tasks/$k/qa/report.md")"; done
```

노트는 위 항목마다 사용자가 겪는 변화 한 줄(과제 키는 괄호)이다. 시험만 바뀐 과제는 빼고, 남는 항목이 없으면 1절대로 애초에 릴리스하지 않는다. 비밀·토큰·내부 경로·워크트리 경로·사람 이름·이메일·`link.knowslog.com` 밖의 호스트와 IP는 넣지 않는다. 파일은 `$OUT`에 두고 커밋하지 않는다.

```bash
{ printf 'KnowsLink plugin %s\n\n' "$NEW"; cat <<'EOF'
- <사용자가 겪는 변화> (<과제 키>)

설치 안내: docs/hosts.md
EOF
} > "$OUT/notes.md"                     # <…> 자리를 채우고 실행
cat "$OUT/notes.md"                     # 기대: <…> 없음
```

```bash
git tag -a "plugin-v$NEW" "$SHA" -m "KnowsLink plugin $NEW"
git push origin "plugin-v$NEW"
gh release create "plugin-v$NEW" --repo tourbut/KnowsLink --verify-tag --title "KnowsLink plugin $NEW" \
  --notes-file "$OUT/notes.md" "$OUT/a/$NEW"/knowslink-* "$OUT/SHA256SUMS"
gh release view "plugin-v$NEW" --repo tourbut/KnowsLink --json isDraft,assets --jq '.isDraft, (.assets|length)'   # 기대: false, 6
```

자산 6개를 한 명령에 준다(`gh`가 다 올린 뒤 공개한다). 뒤에 자산을 더하거나 바꾸지 않는다. 중간에 실패하면 남은 초안(서버는 보지 않는다)을 확인해 lead에게 보고한다.

### 5.3 서버가 가져갔는지 확인 (읽기만)

```bash
for i in $(seq 40); do curl -fsS -o /dev/null "https://link.knowslog.com/install/$NEW/knowslink-setup.sh" 2>/dev/null && break; sleep 15; done
(cd "$OUT/a/$NEW" && for f in *; do
  echo "$(curl -fsS --retry 3 --retry-delay 20 "https://link.knowslog.com/install/$NEW/$f" | sha256sum | cut -d' ' -f1)  $f"
done) | diff - "$OUT/SHA256SUMS" && echo PUBLIC-OK    # 기대: PUBLIC-OK
```

10분 안에 200이 안 되면 멈춘다. 원인은 서버 로그 `docker logs knowslink-plugin-puller-1`의 `REJECTED`/`RETRY` 줄에 있다(서버 접속은 사람 승인).

## 6. 기록

5.3(부록은 A.4)이 통과한 뒤에만 한다.

- 과제 보고(`.fullops/tasks/<KEY>/qa/report.md`)에 판, 태그 `<SHA>`, 해시·크기 5줄, 게시 결과(부록이면 승인 결정 ID)를 적는다.
- [운영자설명서](ops-guide.md)에 한 절(판, 결과, 보고 링크)을 더한다.
- RSI 과제였으면 `fullops rsi release <ID> --version <새 판> --tag plugin-v<새 판>`.
- 각 PC 재설치는 사용자 설정을 바꾸므로 이 절차에 없다. 설치 명령은 [hosts.md](../../../docs/hosts.md)에 있다.

## 7. 되돌리기

| 시점 | 할 일 |
|---|---|
| 릴리스 생성 전 | 서버 변화 없음. 버전·해시 기록 커밋은 `git revert`. 로컬 `$OUT`은 두어도 된다 |
| 서버가 거부(`.failed-`) | 공개 404 그대로다. 태그·릴리스·폴더를 지우지 않고, 원인을 고쳐 다음 판을 낸다 |
| 게시 성공 뒤 문제 발견 | 게시 폴더를 건드리지 않는다. `docs/hosts.md`·`adapters/README.md`의 안내를 이전 판으로 되돌려 병합하고 알린 뒤, 고친 다음 판을 낸다 |
| 새 판을 공개에서 내려야 함 | **사람 승인 후** 서버에서 `mv -T install/<판> install/.<판>.failed-$(date -u +%Y%m%dT%H%M%SZ)` (개명만, 삭제 없음). 이 이름이 있으면 가져오기가 다시 받지 않는다. 이전 판 폴더는 어떤 경우에도 쓰지 않는다 |
| 가져오기를 꺼야 함 | **사람 승인 후** `bash deploy-puller.sh rollback` (컨테이너만 제거). `beta.sh stop` 뒤에는 `deploy-puller.sh deploy <SHA>`로 다시 켠다 |

## 8. 근거

이전 판의 스크립트·보고: [0.1.2](../../tasks/SAR-PLUGIN-RELEASE-012-OPS/qa/report.md), [0.1.3](../../tasks/SAR-PEER-NAME-DEPLOY-001-OPS/qa/report.md), [0.1.4](../../tasks/SAR-RELEASE-014-OPS/qa/report.md). 서버 가져오기: [pull_plugin.py](../../../deploy/knowslink/pull_plugin.py), 첫 배포 [deploy-puller.sh](../../tasks/SAR-PLUGIN-GH-RELEASE-001-OPS/qa/deploy-puller.sh). 묶음 생성은 [package_plugin.py](../../../scripts/package_plugin.py), 설치 파일 이름 허용은 `internal/relay/install_files.go`다.

## 부록 A. 가져오기 배포 전의 게시 (ssh/scp, 사람 승인 필요)

서버 가져오기(`plugin-puller`)가 운영에 배포되기 전까지만 쓴다. 배포 뒤에는 5절을 쓴다. 3·4절을 통과한 바이트로 하고, 게시 뒤 6절을 따른다. 태그는 5.2의 `git tag`·`git push`만 하고 GitHub 릴리스는 만들지 않아도 된다.

### A.1 게시 스크립트 만들기 (승인 전, 로컬)

가장 최근의 `.fullops/tasks/*/qa/publish-<OLD>.sh`를 `.fullops/tasks/<현재 과제 KEY>/qa/publish-<NEW>.sh`로 복사한다. 첫 기준은 [publish-0.1.4.sh](../../tasks/SAR-RELEASE-014-OPS/qa/publish-0.1.4.sh)다. 원본은 고치지 않는다. 복사본에서 바꾸는 것:

1. 머리 주석, `VER=`, `SRC` 기본값 → 새 판.
2. `NEW=` 의 해시 5줄 → `$OUT/sha256.txt`에서 `*`를 없앤 형식: `sed 's/ \*/  /' "$OUT/sha256.txt"`.
3. 원본의 `NEW` 해시를 이전 판 변수(`V14=` 식)로 옮겨 더한다.
4. `older_ok`, `precheck`의 이전 폴더 확인, `serve_check`의 이전 판 반복, 관련 메시지에 이전 판을 **더한다**. 기존 확인은 지우지 않는다. 0.1.4부터 폴더 파일은 5개다(그 앞은 3개).

```bash
S=.fullops/tasks/<KEY>/qa/publish-$NEW.sh
bash -n "$S" && echo OK                    # 기대: OK
grep -c $'\r' "$S"                          # 기대: 0
diff .fullops/tasks/<이전 KEY>/qa/publish-$OLD.sh "$S"   # 기대: 위 4가지 변경만
sha256sum "$S"
```

### A.2 승인 받기

lead가 A.3의 게시 명령을 변수 없이 실제 값으로 적어 `fullops decision add --approve '<명령>'`에 주고 그 결정 ID로 묻는다(질문 카드의 답은 승인으로 세지 않는다). 물을 때 새 판, `main` SHA, 해시 5개, 스크립트 sha256, 되돌리는 방법을 적는다. 승인 없이는 아래를 실행하지 않는다(`[rsi] autonomy = "agent"`여도). `ssh` 접속 확인도 하지 않는다.

### A.3 실행 (승인 뒤)

- 서버: `shin@64.176.237.173` (knowslink-relay-01). 접속 허용된 PC에서만 된다.
- 비밀값: SSH 개인 키 하나. 비밀번호·호스트 키 확인을 물으면(`Permission denied`, `Host key verification failed`) 멈춘다. 위치는 실행 PC의 `~/.ssh/`이고 값·파일 내용은 레포·로그·메시지에 넣지 않는다. 다른 토큰은 필요 없다.
- 아래 `ssh`·`scp`는 `BatchMode=yes`라 무엇을 물으면 실패한다. 실패하면 멈춘다.

```bash
H=shin@64.176.237.173; O="-o BatchMode=yes"
ssh $O $H "mkdir -m 0700 /tmp/knowslink-$NEW"                 # 이미 있으면 멈추고 보고(지우지 않는다)
scp $O "$OUT/a/$NEW"/* $H:/tmp/knowslink-$NEW/
scp $O "$S" $H:/tmp/publish-$NEW.sh
ssh $O $H "sha256sum /tmp/publish-$NEW.sh"                    # 기대: A.1의 sha256과 같음
ssh $O $H "bash /tmp/publish-$NEW.sh check /tmp/knowslink-$NEW $DEPLOYED"     # 아무것도 바꾸지 않음
```

`check` 합격 줄: `uploaded files: sha256 match, installers pinned to <새 판> and to their bundles`. 종료 코드가 0일 때만 게시한다.

```bash
ssh $O $H "bash /tmp/publish-$NEW.sh publish /tmp/knowslink-$NEW $DEPLOYED"
```

합격 줄: `PUBLISHED <새 판>: https://link.knowslog.com/install/<새 판>/...`. 확인에 실패하면 스크립트가 폴더를 `install/.<새 판>.failed-<시각>`으로 개명한다(삭제 없음, 공개 404). 원인이 `429`(요청 속도 제한)면 60초 뒤 `publish`를 한 번만 다시 실행한다. 그 밖의 실패나 두 번째 실패는 멈춘다.

### A.4 공개 확인 (로컬, 읽기만)

```bash
(cd "$OUT/a/$NEW" && for f in *; do
  echo "$(curl -fsS --retry 3 --retry-delay 20 "https://link.knowslog.com/install/$NEW/$f" | sha256sum | cut -d' ' -f1) *$f"
done) | diff - "$OUT/sha256.txt" && echo PUBLIC-OK    # 기대: PUBLIC-OK
```

`diff`에 줄이 나오면 6절로 가지 않고 7절로 간다.
