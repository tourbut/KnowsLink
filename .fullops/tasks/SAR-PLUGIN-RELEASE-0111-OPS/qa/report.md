---
title: SAR-PLUGIN-RELEASE-0111-OPS 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-0111-OPS]
summary: 플러그인 0.1.11 릴리스 준비 — 버전 올림·묶음 5파일·해시 기록(게시 전)
---

# SAR-PLUGIN-RELEASE-0111-OPS 검증 보고

[plugin-release](../../../docs/operations/plugin-release.md) 1~4절과 5.1만 했다. 태그·GitHub 릴리스·서버 접속·배포는 하지 않았다. 0절의 멈출 조건에는 걸리지 않았다.

## 커밋과 경로

- `OLD=0.1.10`, `NEW=0.1.11`, `BASE=338a1633f0f6a95f6ca3f59a670e647edbf3ac53`(`plugin-v0.1.10`).
- `BUILT=f7d7957426030dc858a00f5cbd0135d76c0290b3`(버전 올림, 묶음을 만든 커밋).
- 해시 기록 커밋 `99bf93bfdc8b753ceb90faaf78c3c68e04ebfc26`(`adapters/releases/0.1.11.sha256`). lint를 통과한 head다.
- `$OUT=C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.11-r1`(로그·묶음, 커밋 안 함, 지우지 않음).

## 묶음 해시·크기 (`sha256.txt`)

| sha256 | 크기(바이트) | 파일 |
|---|---|---|
| `4db89d96ab22ec955dd8fa76757cd4b6f1584421428b56ff048c319ec2a812ea` | 333319 | `knowslink-claude-plugin.zip` |
| `de7bf847154dabe6719dbb3aa094df0ecaa1c2a8052ca4c533f56594b415ca3e` | 324051 | `knowslink-codex-plugin.zip` |
| `0574770d8893ff961961bf1832361088017805047b40444c6dc3050f84eaa68e` | 285745 | `knowslink-orca-linux.tar.gz` |
| `f3db67cb10196fa4003530d79b2a591c6d4d8ef714cd75082a9e331c956ba43c` | 35610 | `knowslink-setup.ps1` |
| `c0be9b1e90c6fd1f06488edd10b8779e445c8815c13772ab798c18edad444e34` | 5645 | `knowslink-setup.sh` |

## 검증

- 준비: `node --version` = `v22.22.2`, 트리 깨끗함, 서버 파일 diff 없음. 태그 `plugin-v0.1.11` 없음, 릴리스 `release not found`, 공개 설치기 `404`.
- `npm ci` + `npm run build`: 0. `package_plugin.py --verify`: 0.
- `extracted standalone MCP test exit=0` 5줄(grok, claude, codex, claude-desktop, orca-linux). `preparation/private-folder boundaries PASS` 3줄(grok, claude, codex).
- `--release` 두 번: `REPRODUCIBLE`.
- 설치기 고정값: CR 수 두 파일 모두 0. `.ps1`의 `$Version`·`$Base`, `.sh`의 `VERSION`·`BASE`가 모두 `0.1.11`. Node는 두 파일 모두 `22.24.0`.
- `claude plugin validate` 2건: `✔ Validation passed with warnings`(종료 0). 경고는 `register.ts`·`register.test.ts` 타입 오류, 아이콘·설명 없음, 디렉터리 제출용 `LICENSE_MISSING`이다.
- `fullops lint --from 5694057aef44a67de007ea0f1680ee50b8b0d45a`: ERROR 0, WARNING 1(`product-test` 122초). `product-lint`·`product-test` 모두 passed.
- 못 한 것: 5.2 이후(태그·게시·공개 확인), 설치기 실제 실행, linux·arm64 실행.

## Node 판 표기 전후

| 위치 | 전 | 후 |
|---|---|---|
| `adapters/README.md:58` | Node `22.22.2` win-x64/arm64 zip | Node `22.24.0` |
| `adapters/README.md:198` | Node `v22.22.2` `.tar.gz` | Node `v22.24.0` |
| `adapters/README.md:205` | `# v22.22.2` | `# v22.24.0` |
| `adapters/README.md:513` | Node `22.22.2` tar.gz | Node `22.24.0` |
| `docs/hosts.md:200` | Node `22.22.2`를 내려받아 | Node `22.24.0` |
| `docs/hosts.md:230` | 아니면 Node `22.22.2` 공식 빌드 | 아니면 Node `22.24.0` |

engines 하한·빌드 호스트 줄은 그대로다. `docs/hosts.md:192`의 "게시 전까지 운영에는 …"는 `0.1.9` → `0.1.10`으로 고쳤다.

### 지시와 다르게 둔 2줄

`docs/hosts.md:89`·`:117`은 `22.22.2`로 두었다. 같은 절의 98행이 `c6dfc39ac4f6dabddc5864ad611437b84ded383e`를 checkout하게 하고, 그 커밋의 `scripts/install_bot_mcp.sh`는 `VERSION=v22.22.2`다. 이 절을 따르는 사람은 `v22.22.2`를 받으므로 `22.24.0`으로 쓰면 117행의 확인이 실패한다.

바꾸려면 고정 SHA를 22.24.0을 받는 커밋으로 올리고 그 절을 다시 확인한 뒤 두 줄을 함께 고친다.

## 단계별 시간

| 단계 | 시각 | 분 |
|---|---|---|
| 1절 준비·2절 충돌 확인 | 22:28:27–22:28:41 | 0.2 |
| 2절 버전 올림·문서·커밋 | 22:28:47–22:29:18 | 0.5 |
| 3절 설치·빌드 | 22:29:25–22:30:15 | 0.8 |
| 4절 `--verify` | 22:30:15–22:30:52 | 0.6 |
| 4절 `--release` 2회·고정값·validate | 22:30:57–22:31:05 | 0.1 |
| 5.1 해시 커밋·`fullops lint` | 22:31:13–22:34:26 | 3.2 |
| 합계(단계 사이 포함) | 22:28:27–22:34:26 | 6.0 |

## 새 절차 첫 사용 소견

막힌 단계는 없었다. 시험은 `fullops lint`에서 한 번만 돌았다.

## 게시 결과 (lead, 5.2~5.3)

- 태그 `plugin-v0.1.11` → `bf72a6fdaf980f7e9b08f8e869676737cc863da8`(main). 게시 전 `RECORD-OK`, `BUILT`(`f7d79574`)..SHA 묶음 대상 diff 없음, 게시 파일 5개 해시가 `SHA256SUMS`와 같음(`BYTES-OK`), 태그 비어 있음(`TAG-FREE`).
- 노트(`--notes-file`): RSI-78(Windows 사설 파일 권한 검사 묶음·캐시), RSI-88(설치기 Node 22.24.0), RSI-83·RSI-86(개발 의존성 경고 정리, 묶음 동작 무변경)과 `설치 안내: docs/hosts.md`.
- GitHub 릴리스 https://github.com/tourbut/KnowsLink/releases/tag/plugin-v0.1.11 : `isDraft=false`, 자산 6개, 13:43:06Z.
- 서버 가져오기: puller 확인 주기 120초(같은 날 61cc2185로 600초에서 줄임) 뒤 공개 `install/0.1.11/knowslink-setup.sh` 200이 13:44:28Z, 게시부터 공개까지 1.4분. 공개 5파일 sha256 일치 → `PUBLIC-OK`. 서버 접속 없음.
- 해시: claude-plugin.zip `4db89d96…`, codex-plugin.zip `de7bf847…`, orca-linux.tar.gz `0574770d…`, setup.ps1 `f3db67cb…`, setup.sh `c0be9b1e…`.
- 크기: claude-plugin.zip 333319, codex-plugin.zip 324051, orca-linux.tar.gz 285745, setup.ps1 35610, setup.sh 5645.