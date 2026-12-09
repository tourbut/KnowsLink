---
title: report
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-24]
summary: "RSI-24 adapters 시험 병렬 실행과 make test 묶음 병렬화의 공유 자원 표, 전후 시간, 3회 결과, 실패 전파 확인"
---

# report

## 변경
- `adapters/run-tests.mjs`(신규, 약 35줄): 빌드 뒤 `dist/*.test.js` 14개를 `child_process`로 4개씩 병렬 실행(긴 파일 먼저). 파일별 출력을 모아 찍고 실패 파일 이름을 `FAILED:`로 보이며 종료 코드 1. `package.json` `test`는 `npm run build && node run-tests.mjs`.
- `Makefile` `test`: `$(MAKE) -j4 --output-sync=target test-go test-adapters test-shell-guard test-autosetup`. Linux `make`와 Windows `scripts/make.py`(같은 Makefile)가 같은 의미다. 시험 파일·lint·CI·의존성 변경 없음.
- 실행 목록: mcp, trial-boundaries, connect, login, inbox, inbox-files, events, grok-wake, owner-text, session-lock, codex-session, setup-connect, connect-simple, orca (이전 직렬 목록과 같은 14개).

## 공유 자원 확인
| 자원 | 시험 14개 | 판정 |
|---|---|---|
| 포트 | 모두 `listen(0, 127.0.0.1)` 임시 포트, 고정 포트 없음 | 충돌 없음 |
| 임시 경로 | 모두 `mkdtemp(tmpdir()/kl-*)`로 파일별 고유 접두어 | 충돌 없음 |
| 홈·전역 | `connect-simple`은 `LOCALAPPDATA`를 자기 root로 덮어씀. `orca.test`의 `homedir()`는 경로 문자열 비교만 | 충돌 없음 |
| 환경 변수 | `process.env` 변경은 파일별 별도 프로세스 안에서만 | 충돌 없음 |
| 시간 민감 | `inbox.test`는 백오프 20초 중 잔여 10초 초과를 단언(`inbox.test.ts:264`). 첫 시도에서 동시 부하(6개 병렬 + go race)에 한 번 실패 | 동시성 4로 낮춤 |
| go↔adapters | `dist` 참조는 `integration` 태그 시험뿐(기본 `go test`는 안 읽음) | 동시 실행 가능 |

## 전후 시간 (`python3 scripts/make.py test`, Windows)
| 시점 | 시간 |
|---|---|
| 전(직렬, 인박스 측정) | adapters 약 370초 + shell guard 36초 + autosetup 5초 + go. lint product-test 중앙 236초(LINT-002) |
| 후, 동시성 6, 1회차 | 149초 통과 |
| 후, 동시성 6, 2회차 | 105초 만에 `inbox.test.js` 시간 단언 실패 → 종료 2, 실패 파일 이름 출력 |
| 후, 동시성 6, 3회차 | 149초 통과 |
| 후, 동시성 4(최종), 3회 연속 | 151초, 151초, 153초 모두 종료 0 |

하한은 `inbox.test` 단독 133초(대기 위주)다.

## 실패 전파
- `dist/session-lock.test.js`를 임시로 `throw`로 바꾼 실행(커밋 안 함, 원복): `--- FAIL dist/session-lock.test.js`, `FAILED: dist/session-lock.test.js`, 종료 1.
- make 수준: 위 2회차에서 `make[1]: *** [Makefile:36: test-adapters] Error 1` → `make: *** [Makefile:30: test] Error 2`.

## 남은 위험
`inbox.test` 백오프 단언은 호스트가 10초 넘게 멈추면 병렬 여부와 무관하게 흔들릴 수 있다. 동시성 6에서 6회 중 1회 실패했고 4에서 3회 연속 통과했다. 다시 보이면 `run-tests.mjs`에서 inbox만 마지막 단독 실행으로 옮긴다.
