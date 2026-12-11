---
title: RSI-95 검증 보고
status: draft
updated: 2026-12-11
owner: ops
tasks: [RSI-95]
summary: lint product-test에 제품 경로 paths를 넣어(required는 2회차에 제거) Makefile·의존성·SQL·설치기·대조 문서 변경에서도 시험이 돌게 하기
---

# RSI-95 검증 보고

## 변경
`.fullops/config/lint.json`의 `product-test`에 `required: true`와 `paths`(지시서의 제품 경로) 추가. 커밋 `1f494d72`. 다른 항목은 그대로.

## 검증 (fullops 2.9.20, `lint --from HEAD~1 --json`)
임시 복제본에서 명령만 `python3 --version`으로 바꾼 설정(`paths`·`required`는 동일)으로 건너뜀 여부를 확인했다.

| 단독 변경 파일 | product-test |
|---|---|
| `Makefile` | passed |
| `adapters/package-lock.json` (lint `exclude` 대상) | passed |
| `db/queries/relay.sql` | passed |
| `scripts/autosetup/knowslink-setup.ps1` | passed |
| `.fullops/PLANS.md` | skipped (`paths` 불일치) |

실제 명령 1회(버리는 브랜치 `rsi95-probe`, `Makefile`만 변경, 삭제함):
- product-test는 건너뛰지 않고 실행, `failed`(exit 2, 131초). 실패 지점은 `FAILED: dist/mcp.test.js` / `MCP synthetic boundary check failed`.
- 같은 빌드의 `node dist/mcp.test.js` 단독 실행은 PASS(호스트 환경변수 유무 모두). 원인은 확인하지 못했다. 간헐 실패로 추정하며 전체 시험 통과는 이번에 얻지 못했다.
- 새 경고: `LINT-002` (`명령 product-test이 131초 걸렸다. 범위 없이 코드 변경마다 돈다.`). `paths`가 있어도 `required: true`라서 나온다. 실행 시간을 줄이지 않는 한 제품 경로 변경마다 반복된다.

## 남는 범위
- `paths`가 `required`보다 우선하므로, 목록 밖 코드 파일(예: `videos/`)만 바뀌면 이제 시험을 건너뛴다. 이전에는 돌았다.
- `scripts/test_shell_guard.py`가 읽는 `.codex/hooks.json`은 목록 밖이다. 단독 변경은 이전처럼 건너뛴다. 필요하면 후속에서 `paths`에 더한다.
- 설정은 merge-base 기준이라 병합 뒤부터 적용된다.

## 되돌리기
`1f494d72`를 revert한다.

## 본 브랜치 (`lint --from d38c0058`, HEAD `c78bbba3`)
```
통과: head c78bbba30670 / ERROR 0 / WARNING 1 / 실행 불가 0
[skipped] product-test (건너뜀: 코드 파일 변경 없음)
WARNING LINT-001 .fullops/config/lint.json 이 브랜치의 lint 설정 변경은 적용하지 않았다.
RSI-95 검사: 위반 1건 - 보호 경로 변경: .fullops/config/lint.json(사람 승인 필요)
```

## 보존한 임시 자료
`D:/workspace/KnowsLink/.devtools/rsi-95/`(복제본·결과 JSON). `AGENTS.md`의 worker 삭제 금지에 따라 남겼다.

## Round 1 (D128 조건)
`product-test` `paths`의 `docs/**`를 `docs/hosts.md`로 바꿨다. 커밋 `ebad94ff`. 되돌리기: 이 커밋 revert.

버리는 복제본에서 명령만 `python3 --version`으로 바꾸고 `lint --from <기준>`을 실행했다.

```
docs/hosts.md 단독  -> [passed] product-test
docs/README.md 단독 -> [skipped] product-test (건너뜀: 바뀐 파일이 명령의 paths와 맞지 않음)
본 브랜치 --from c4259ee9, HEAD ebad94ff -> 통과: ERROR 0 / WARNING 1(LINT-001, 병합 뒤 적용) / 실행 불가 0
```

실제 `make test`는 이번에 돌지 않았다(제품 파일 변경 없음). 병합은 SAR-MCP-TEST-FLAKE-001이 main에 들어간 뒤 lead가 한다.
복제본 `D:/workspace/KnowsLink/.devtools/rsi-95/repo-r1`은 남겼다.

## 2회차 — `required` 제거 (fullops 2.9.22)
`product-test`에서 `"required": true` 한 줄만 지웠다. `paths` 15개는 그대로. 커밋 `fd82f8ce`. 되돌리기: 이 커밋 revert.

이유: 2.9.22부터 `paths`가 맞으면 코드 확장자 밖 파일만 바뀌어도 실행된다. `required`는 `LINT-002` 경고만 더했다.

복제본(`D:/workspace/KnowsLink/.devtools/rsi-95/repo-r2`, 스크립트 `probe_r2.py`)에서 명령만 stub으로 바꿔 단독 변경을 `lint --from <기준>`으로 확인했다. 전부 ERROR 0 / WARNING 0.

| 단독 변경 파일 | product-test |
|---|---|
| `Makefile` | passed |
| `adapters/package-lock.json` (lint `exclude` 대상) | passed |
| `db/queries/relay.sql` | passed |
| `scripts/autosetup/knowslink-setup.ps1` | passed |
| `docs/hosts.md` | passed |
| `.fullops/PLANS.md` | skipped (`paths` 불일치) |
| `Makefile`, stub 121초 | passed, `LINT-002` 없음 |

본 브랜치 `lint --from origin/main`(HEAD `fd82f8ce`), product-test는 건너뜀(코드 파일 변경 없음), `LINT-002` 없음. `LINT-001`은 lint 설정이 병합 뒤 적용된다는 알림이다.
```
통과: head fd82f8ce2d5a / ERROR 0 / WARNING 1 / 실행 불가 0
```
실제 `make test`는 돌리지 않았다(제품 파일 변경 없음).
