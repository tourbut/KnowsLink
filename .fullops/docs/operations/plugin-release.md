---
title: plugin-release
status: approved
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-DOC-001-OPS]
summary: "플러그인(로컬 adapter 설치 묶음) 릴리스 절차 정본: 버전·묶음·검증·승인 게시·기록·되돌리기(운영 배포 제외)"
---

# plugin-release

## 0. 범위와 승인

- **운영 배포(relay·mcp·ingress·DB·`.env`)는 이 절차에 없다.** 릴리스에 서버 변경이 필요하면 멈춘다.
- 릴리스 = 버전 올림 → 묶음 5파일 생성·검증 → relay 서버에 새 폴더 `install/<판>/` 게시 → 태그·기록.
- 게시된 판은 바꾸지 않는다. 고칠 것이 있으면 다음 판을 낸다.
- **사람 승인이 필요한 단계는 5절(외부 게시) 하나다.** `[rsi] autonomy = "agent"`여도 묻는다. 나머지는 에이전트가 진행한다.

### 멈출 조건

하나라도 해당하면 다음 단계로 가지 않고 lead에게 출력 그대로 보고한다. 확인을 지우거나 해시를 고쳐 통과시키지 않는다.

| 조건 | 보이는 곳 |
|---|---|
| 시험·검증 명령이 0이 아닌 코드로 끝남, 합격 줄이 없음 | 3절·4절 |
| 두 번 만든 해시가 다름 | 4절 |
| 버전 충돌: 태그 `plugin-v<판>`이나 공개 `install/<판>/`이 이미 있음, `already exists` | 2절·5절 |
| 서버 변경 필요(아래 1절) | 1절, 5절 `run deploy-... first` |
| 비밀값·비밀번호·새 키·호스트 키 확인을 물음 | 5절 `Permission denied`, `Host key verification failed` |
| 게시 승인이 없음 | 5절 |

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
git diff --stat "$BASE"..HEAD -- adapters scripts/package_plugin.py scripts/autosetup
git diff --stat "$DEPLOYED"..HEAD -- internal/relay/install_files.go deploy/knowslink/public-ingress.yml
```

- 첫 명령(`git diff` 위쪽): 바뀐 파일이 없거나 묶음에 안 들어가는 파일(시험, `adapters/package.json`)뿐이면 릴리스하지 않고 끝낸다. 애매하면 버전을 올리기 전에 3·4절을 `NEW=$OLD`로 돌려 지난 판 해시와 비교한다. 5개가 모두 같으면 릴리스할 것이 없다.
- 둘째 명령: 출력이 있으면 **멈춘다**(설치 파일 이름·공개 경로가 바뀐 것이고 배포가 먼저다). 플러그인이 아직 배포하지 않은 relay API를 쓰는 경우도 같다.

## 2. 버전 올리기

충돌 확인:

```bash
git fetch --tags origin
git tag -l "plugin-v$NEW"                      # 기대: 출력 없음
curl -s -o /dev/null -w '%{http_code}\n' "https://link.knowslog.com/install/$NEW/knowslink-setup.ps1"   # 기대: 404 (429면 60초 뒤 다시)
```

버전이 있는 곳은 `adapters/.{claude,codex,cursor,grok}-plugin/plugin.json`, `adapters/manifest.json`, `adapters/src/mcp.ts`(MCP `serverInfo`), `adapters/README.md`, `docs/hosts.md`다. 묶음 도구는 claude `plugin.json`에서 판을 읽는다.

```bash
git grep -lF "$OLD" -- adapters docs/hosts.md ':!adapters/package-lock.json' | xargs sed -i "s/${OLD//./\\.}/$NEW/g"
git grep -nF "$OLD" -- adapters docs/hosts.md ':!adapters/package-lock.json'   # 기대: 출력 없음
git diff --stat                                                                # 기대: 위 파일들만
```

`docs/hosts.md`의 "<판>가 현재 설치기 버전이다(게시 전까지 …)" 문장은 괄호 안의 판을 눈으로 고친다. 이 변경은 3·4절 통과 뒤 커밋하고, 레포 규칙(`fullops lint --from <기준>`, 병합)대로 `main`에 넣어 push한다. **게시하는 바이트는 `main`에 병합된 커밋에서 만든다.**

## 3. 시험

```bash
mkdir -p "$OUT"
{ npm ci --prefix adapters && npm run check --prefix adapters && npm test --prefix adapters; } > "$OUT/npm.log" 2>&1; echo $?
grep 'test files passed' "$OUT/npm.log"        # 기대: all <N> test files passed
python scripts/autosetup/test_get_registered.py   # 기대 마지막 줄: OK (Core ...)
```

첫 명령의 기대 출력은 `0`이다. 약 3~5분 걸린다.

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

## 5. 게시 — 사람 승인 필요

### 5.1 게시 스크립트 만들기 (승인 전, 로컬)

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

### 5.2 승인 받기

lead가 질문 카드(`AskUserQuestion`, 카드가 없으면 `fullops decision add`)로 묻는다. 카드에는 새 판, `main` SHA, 해시 5개, 스크립트 sha256, 되돌리는 방법을 적는다. 승인 없이는 아래를 실행하지 않는다. `ssh` 접속 확인도 하지 않는다.

### 5.3 실행 (승인 뒤)

- 서버: `shin@64.176.237.173` (knowslink-relay-01). 접속 허용된 PC에서만 된다.
- 비밀값: SSH 개인 키 하나. 위치는 실행 PC의 `~/.ssh/`이고 값·파일 내용은 레포·로그·메시지에 넣지 않는다. 다른 토큰은 필요 없다.
- 아래 `ssh`·`scp`는 `BatchMode=yes`라 무엇을 물으면 실패한다. 실패하면 멈춘다.

```bash
H=shin@64.176.237.173; O="-o BatchMode=yes"
ssh $O $H "mkdir -m 0700 /tmp/knowslink-$NEW"                 # 이미 있으면 멈추고 보고(지우지 않는다)
scp $O "$OUT/a/$NEW"/* $H:/tmp/knowslink-$NEW/
scp $O "$S" $H:/tmp/publish-$NEW.sh
ssh $O $H "sha256sum /tmp/publish-$NEW.sh"                    # 기대: 5.1의 sha256과 같음
ssh $O $H "bash /tmp/publish-$NEW.sh check /tmp/knowslink-$NEW $DEPLOYED"     # 아무것도 바꾸지 않음
```

`check` 합격 줄: `uploaded files: sha256 match, installers pinned to <새 판> and to their bundles`. 종료 코드가 0일 때만 게시한다.

```bash
ssh $O $H "bash /tmp/publish-$NEW.sh publish /tmp/knowslink-$NEW $DEPLOYED"
```

합격 줄: `PUBLISHED <새 판>: https://link.knowslog.com/install/<새 판>/...`. 확인에 실패하면 스크립트가 폴더를 `install/.<새 판>.failed-<시각>`으로 개명한다(삭제 없음, 공개 404). 원인이 `429`(요청 속도 제한)면 60초 뒤 `publish`를 한 번만 다시 실행한다. 그 밖의 실패나 두 번째 실패는 멈춘다.

### 5.4 공개 확인 (로컬, 읽기만)

```bash
(cd "$OUT/a/$NEW" && for f in *; do
  echo "$(curl -fsS --retry 3 --retry-delay 20 "https://link.knowslog.com/install/$NEW/$f" | sha256sum | cut -d' ' -f1) *$f"
done) | diff - "$OUT/sha256.txt" && echo PUBLIC-OK    # 기대: PUBLIC-OK
```

`diff`에 줄이 나오면 6절로 가지 않고 7절로 간다.

## 6. 태그·기록

게시와 5.4가 통과한 뒤에만 한다. `<SHA>`는 묶음을 만든 `main` 커밋이다.

```bash
git tag -a "plugin-v$NEW" <SHA> -m "KnowsLink plugin $NEW"
git push origin "plugin-v$NEW"
```

- 과제 보고(`.fullops/tasks/<KEY>/qa/report.md`)에 판, SHA, 해시·크기 5줄, 게시 결과, 승인 결정 ID를 적는다.
- [운영자설명서](ops-guide.md)에 한 절(판, 결과, 보고 링크)을 더한다.
- RSI 과제였으면 `fullops rsi release <ID> --version <새 판> --tag plugin-v<새 판>`.
- 각 PC 재설치는 사용자 설정을 바꾸므로 이 절차에 없다. 설치 명령은 [hosts.md](../../../docs/hosts.md)에 있다.

## 7. 되돌리기

| 시점 | 할 일 |
|---|---|
| 게시 전 | 서버 변화 없음. 버전 커밋은 `git revert`. 로컬 `$OUT`은 두어도 된다 |
| 게시 확인 실패 | 스크립트가 이미 개명했다. 원인을 고쳐 다시 만들고 해시를 갱신한다 |
| 게시 성공 뒤 문제 발견 | 게시 폴더를 건드리지 않는다. `docs/hosts.md`·`adapters/README.md`의 안내를 이전 판으로 되돌려 병합하고 알린 뒤, 고친 다음 판을 낸다 |
| 새 판을 공개에서 내려야 함 | **사람 승인 후** `ssh ... "bash /tmp/publish-<판>.sh abort"` (개명만, 삭제 없음). 이전 판 폴더는 어떤 경우에도 쓰지 않는다 |

## 8. 근거

이전 판의 스크립트·보고: [0.1.2](../../tasks/SAR-PLUGIN-RELEASE-012-OPS/qa/report.md), [0.1.3](../../tasks/SAR-PEER-NAME-DEPLOY-001-OPS/qa/report.md), [0.1.4](../../tasks/SAR-RELEASE-014-OPS/qa/report.md). 묶음 생성은 [package_plugin.py](../../../scripts/package_plugin.py), 설치 파일 이름 허용은 `internal/relay/install_files.go`다.
