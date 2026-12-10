---
title: SAR-PLUGIN-RELEASE-019-OPS 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-019-OPS]
summary: "플러그인 0.1.9 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
---

# SAR-PLUGIN-RELEASE-019-OPS 검증 보고

## 결과

[plugin-release.md](../../../docs/operations/plugin-release.md) 1~4절, 5.1 커밋까지 통과(`OLD=0.1.8`, `NEW=0.1.9`). 태그·릴리스·push·서버 접속·배포 없음.

| 항목 | 값 |
|---|---|
| `BUILT`(버전 올림 커밋) | `37a77b5419af5ed058f84ebf59d7bb84ff4622dc` |
| 해시 기록 커밋 | `3fafad4010b9ce202493b57039e574c7986a2d17` |
| `$OUT` | `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.9-r1` |
| 환경 | node v22.22.2, Windows Git Bash |

묶음은 커밋 직전 작업 트리에서 만들었고, 그 트리를 그대로 `37a77b54`로 커밋했다(커밋 뒤 다시 만들지 않음).

## 확인

- 1절: 작업 트리 깨끗. `plugin-v0.1.8`(f2da7aa2) 대비 묶음 대상 diff 7개 파일, 서버 diff(`install_files.go`·`public-ingress.yml`, 기준 `5e146356`) 출력 없음.
- 2절: 태그 `plugin-v0.1.9` 없음, `gh release view` `release not found`, 공개 `install/0.1.9/knowslink-setup.ps1` 404. 8개 파일 16줄 변경, `0.1.8`은 `docs/hosts.md`의 "운영에는 0.1.8" 한 곳(의도).
- 3절: `npm ci`·`check`·`test` exit 0, `all 24 test files passed`. `test_get_registered.py` exit 0, `OK (Core 7.7.0)`.
- 설치기 인코딩 시험 `test_console_encoding.py` exit 0, `PASS` 5줄(powershell 3, pwsh 2)·`OK`.
- 4절: `--verify` exit 0, 아래 줄. 두 번 생성 `REPRODUCIBLE`. 설치기 두 개 CR 0개, `Version`/`VERSION`·`Base`/`BASE`가 0.1.9.
- 5.1: 커밋된 `adapters/releases/0.1.9.sha256`과 `$OUT/SHA256SUMS` 일치.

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
50468f6cc6f8701027cbf67f288f2ae581339f1f5ae4aadaf3d43f91709ae157  knowslink-claude-plugin.zip   332438
28fce2e348e4a560afb4d34ceef631ad80df949c2d142b9cc8d0986bee04e452  knowslink-codex-plugin.zip    323171
91226db15e7f67db982549b4c90588ac8f89396257c5071ebea4a37eeac8235d  knowslink-orca-linux.tar.gz   285203
391542dd736a3acbacc6ba1124e84bf44c24037a69a9b4858716d083baa11f54  knowslink-setup.ps1           35608
7fa21774f30095c742ef007566061e7548b70391d287f88e5fd1376dedb7b381  knowslink-setup.sh            5270
```

`claude plugin validate` 두 결과:

- `x/knowslink`: exit 0, `✔ Validation passed with warnings`. 경고는 `hooks/register.ts`(20)·`register.test.ts`(35)의 TS 타입 경고(이 판에서 두 파일 변경 없음), 디렉터리 제출 전용 `LICENSE_MISSING`·`ICON_MISSING`.
- `x`(marketplace): exit 0, `✔ Validation passed with warnings`. 마켓 `description` 없음 1건.

로그: `$OUT/npm.log`, `verify.log`, `get_registered.log`, `console_encoding.log`, `validate-plugin.log`, `validate-market.log`.

못 한 것: 게시·공개 확인(범위 밖), 실제 설치(사용자 설정 변경이라 절차에 없음).

선택: `docs/hosts.md`의 판 뒤 조사를 `0.1.9가`·`0.1.9는`으로 맞췄다(되돌리기: 해당 두 곳 수정).

## 남은 일(lead)

병합·push 뒤 5.2(태그·`gh release create`, 자산은 `$OUT/a/0.1.9/knowslink-*`와 `$OUT/SHA256SUMS`), 5.3(`PUBLIC-OK`), 6절 기록(RSI-66·RSI-72 `fullops rsi release`). `$OUT`은 지우지 않는다.

## r2 — RSI-74를 담아 다시 만듦

위 r1 결과(`BUILT` `37a77b54`, `0.1.9-r1`)는 **게시에 쓰지 않는다.** RSI-74가 `main`에 먼저 들어가 3~5.1을 다시 했다. 2절 일괄 변경은 다시 하지 않았다. 0.1.9는 RSI-66·RSI-72·RSI-74를 담는다.

| 항목 | 값 |
|---|---|
| `BUILT` | `605c20e1a8b4532e111e036caa43654d625c711a` (묶음 경로는 `origin/main` `e8a00c51`과 diff 없음) |
| 해시 기록 커밋 | `93026fee1f8098207ba40f4694d96168c6ddee9b` |
| `$OUT` | `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.9-r2` |
| 환경 | node v22.22.2, Windows Git Bash |

- 1절: 작업 트리 깨끗, 서버 diff 출력 없음. 태그 `plugin-v0.1.9` 없음, `gh release view` `release not found`, 공개 경로 404.
- 3절: `npm ci`·`check`·`test` exit 0, `all 25 test files passed`. `test_get_registered.py` exit 0 `OK (Core 7.7.0)`. `test_console_encoding.py` exit 0, `PASS` 5줄·`OK`.
- 4절: `--verify` exit 0, 두 번 생성 `REPRODUCIBLE`, 설치기 두 개 CR 0개, `Version`·`Base`가 0.1.9.
- 5.1: 커밋된 `adapters/releases/0.1.9.sha256`과 `$OUT/SHA256SUMS` 일치(`RECORD-MATCH`).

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
d5c6c7c453fa92c0f40849bb240d655459513ff71329993986a96c22274fd0e6  knowslink-claude-plugin.zip   332473
f135d8746aa063a646f8e7a0d0f9bd539c844f77474b6f45f909566985d7759b  knowslink-codex-plugin.zip    323206
149021fb167508c21a8e4dd6e9b8061fa8781de17320e883d05090e116fc3dc7  knowslink-orca-linux.tar.gz   285234
daf2f0c54d2eb720271f53475cfe75f3a5c15c05bc13f01dcfcefc0a5469752f  knowslink-setup.ps1           35608
6af338ab25adf6dff343bcfc440337463e95c32a661d1b7d4d8491b046b64416  knowslink-setup.sh            5270
```

`claude plugin validate`: `x/knowslink` exit 0 `✔ Validation passed with warnings`(`register.ts` 20·`register.test.ts` 35 타입 경고, `LICENSE_MISSING`·`ICON_MISSING`, r1과 같은 종류), `x` exit 0 `✔ Validation passed with warnings`(마켓 `description` 없음 1건). 로그는 `$OUT`의 `*.log`.

남은 일(lead): 병합·push 뒤 5.2(`$OUT`은 **r2**, 노트에 RSI-74 포함), 5.3, 6절.

## 게시 결과 (lead, 5.2~5.3)

- 태그 `plugin-v0.1.9` → `02885ddf34e1a924be0e8e2306c33af3d3f73826`(main). 게시 전 `RECORD-OK`, `BUILT`(r2 `605c20e1`)..SHA 묶음 대상 diff 없음, 게시 파일 5개 해시가 `SHA256SUMS`와 같음(`BYTES-OK`), 태그 비어 있음.
- 노트(5.2 새 형식, `--notes-file`): RSI-66·RSI-72·RSI-74의 사용자 영향 세 줄과 `설치 안내: docs/hosts.md`.
- GitHub 릴리스 https://github.com/tourbut/KnowsLink/releases/tag/plugin-v0.1.9 : `isDraft=false`, 자산 6개.
- 서버 가져오기: 공개 `install/0.1.9/knowslink-setup.sh` 200까지 5회(1분 간격) 대기, 공개 5파일 sha256 일치 → `PUBLIC-OK`. 서버 접속 없음.
- 해시·크기: claude-plugin.zip `d5c6c7c4…` 332473, codex-plugin.zip `f135d874…` 323206, orca-linux.tar.gz `149021fb…` 285234, setup.ps1 `daf2f0c5…` 35608, setup.sh `6af338ab…` 5270.