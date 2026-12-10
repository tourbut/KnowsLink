---
title: SAR-PLUGIN-RELEASE-0110-OPS 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-0110-OPS]
summary: "플러그인 0.1.10 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
---

# SAR-PLUGIN-RELEASE-0110-OPS 검증 보고

## 결과

[plugin-release.md](../../../docs/operations/plugin-release.md) 1~4절, 5.1 커밋까지 통과(`OLD=0.1.9`, `NEW=0.1.10`). 태그·릴리스·push·서버 접속·배포 없음.

| 항목 | 값 |
|---|---|
| `BUILT`(버전 올림 커밋) | `53d8acf4315e0790c0979481e82bf90849f1d6d5` |
| 해시 기록 커밋 | `e98aa075972a1a378006b07c2ffb813f1f854387` |
| `$OUT` | `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.10-r1` |
| 환경 | node v22.22.2, Windows Git Bash |

`$OUT/a`·`b`는 커밋 직전 작업 트리에서 만들었다. `53d8acf4`를 커밋한 뒤 깨끗한 트리에서 `$OUT/built`로 다시 만들어 5개 해시가 같음을 확인했다.

## 확인

- 1절: 작업 트리 깨끗. `plugin-v0.1.9`(02885ddf) 대비 묶음 대상 diff 10개 파일, 서버 diff(`install_files.go`·`public-ingress.yml`, 기준 `5e146356`) 출력 없음.
- 2절: 태그 `plugin-v0.1.10` 없음, `gh release view` `release not found`, 공개 `install/0.1.10/knowslink-setup.ps1` 404. 8개 파일 16줄 변경, `0.1.9`는 `docs/hosts.md`의 "운영에는 0.1.9" 한 곳(의도).
- 3절: `npm ci`·`check`·`test` exit 0, `all 26 test files passed`(`inbox.test.js` 재실행 없음). `test_get_registered.py` exit 0 `OK (Core 7.7.0)`, `test_console_encoding.py` exit 0 `OK`, `test_linux_fresh.py` exit 0 `OK`.
- 4절: `--verify` exit 0(아래 줄), 두 번 생성 `REPRODUCIBLE`. 설치기 두 개 CR 0개, `Version`/`VERSION`·`Base`/`BASE`가 0.1.10.
- 새 모듈: `dist/plugin.js`에 `src/orca-watch.ts`·`src/text-events.ts`가 들어갔다.
- 5.1: 커밋된 `adapters/releases/0.1.10.sha256`은 `$OUT/SHA256SUMS`의 사본이다.

```text
grok extracted standalone MCP test exit=0
claude extracted standalone MCP test exit=0
codex extracted standalone MCP test exit=0
claude-desktop extracted standalone MCP test exit=0
orca-linux extracted standalone MCP test exit=0
grok preparation/private-folder boundaries PASS
claude preparation/private-folder boundaries PASS
codex preparation/private-folder boundaries PASS
```

`sha256.txt` 5줄과 크기(byte):

```text
86264ae40272430e40b8510bc616c81a81c2ef97593cd3828147413cfce6aedd  knowslink-claude-plugin.zip   332936
228506c40cb9e615b85ef04baf6c1cdb2e71f28ad10db98f1166604f662d8f68  knowslink-codex-plugin.zip    323668
71fc69425bc33c14f2538a24f254736ae299430a5679676674048c52b875cec5  knowslink-orca-linux.tar.gz   285386
cf1a772ca58eb61f848284d24b89d7c5697c8bf505823acecbd1276fe55d0236  knowslink-setup.ps1           35610
bb3747af0b272cd80275d15cbfc0d80ad5ecb86e54d29e00d816d07a6fcecca6  knowslink-setup.sh            5645
```

`claude plugin validate`(2.1.341) 두 결과:

- `x/knowslink`: exit 0, `✔ Validation passed with warnings`. 경고는 `hooks/register.ts`(20)·`register.test.ts`(35)의 TS 타입 경고(이 판에서 두 파일 변경 없음), 디렉터리 제출 전용 `LICENSE_MISSING`(`✘` 1건, 결과에 영향 없음)·`ICON_MISSING`. 0.1.9와 같은 종류.
- `x`(marketplace): exit 0, `✔ Validation passed with warnings`. 마켓 `description` 없음 1건.

로그: `$OUT/npm.log`, `verify.log`, `test_get_registered.log`, `test_console_encoding.log`, `test_linux_fresh.log`, `built.log`, `validate-plugin.log`, `validate-market.log`.

## README 한계 문장(`adapters/README.md` `orca install` 절 끝)

- 전: `한계: macOS 자동 시작은 없다. 생존 판정은 명령줄의 폴더 인자까지는 맞추지 않는다(한 PC에서 폴더 여러 개의 watch를 돌릴 때만 문제다). `watch.log`는 순환하지 않는다.`
- 후: `한계: macOS 자동 시작은 없다. `watch.log`는 순환하지 않는다. 생존 판정은 잠금의 pid가 다른 폴더의 watch면 살아 있다고 보지 않는다(명령줄의 폴더가 상대 경로이거나 읽히지 않으면 같은 폴더로 본다).`

못 한 것: 게시·공개 확인(범위 밖), 실제 설치(사용자 설정 변경이라 절차에 없음).

선택: `docs/hosts.md`의 판 뒤 조사를 `0.1.10이`·`0.1.10은`·`0.1.9가`로 맞췄다. README 문장에는 `orca-watch.ts` `watchesOther`의 예외(상대 경로·읽기 실패)를 괄호로 적었다(되돌리기: 해당 문장 수정).

## 남은 일(lead)

병합·push 뒤 5.2(담긴 항목·노트·태그·`gh release create`, 자산은 `$OUT/a/0.1.10/knowslink-*`와 `$OUT/SHA256SUMS`), 5.3(`PUBLIC-OK`), 6절 기록. `$OUT`은 지우지 않는다.

## 게시 결과 (lead, 5.2~5.3)

- 태그 `plugin-v0.1.10` → `338a1633f0f6a95f6ca3f59a670e647edbf3ac53`(main). 게시 전 `RECORD-OK`, `BUILT`(`53d8acf4`)..SHA 묶음 대상 diff 없음, 게시 파일 5개 해시가 `SHA256SUMS`와 같음(`BYTES-OK`), 태그 비어 있음.
- 노트(`--notes-file`): RSI-73(`--fresh`), RSI-69(안내 글을 동작과 맞춤), RSI-70·RSI-71(내부 구조 정리, 동작 변화 없음)과 `설치 안내: docs/hosts.md`.
- GitHub 릴리스 https://github.com/tourbut/KnowsLink/releases/tag/plugin-v0.1.10 : `isDraft=false`, 자산 6개.
- 서버 가져오기: 공개 `install/0.1.10/knowslink-setup.sh` 200까지 7회(1분 간격) 대기, 공개 5파일 sha256 일치 → `PUBLIC-OK`. 서버 접속 없음.
- 해시·크기: claude-plugin.zip `86264ae4…` 332936, codex-plugin.zip `228506c4…` 323668, orca-linux.tar.gz `71fc6942…` 285386, setup.ps1 `cf1a772c…` 35610, setup.sh `bb3747af…` 5645.