---
title: SCORE-BOOST-007-DEV 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [SCORE-BOOST-007-DEV]
summary: "흔들리는 어댑터 연결 시험의 까닭을 고치고, 저장소가 멈췄을 때 앱 승인 주소도 사람에게 까닭을 보인다"
---

# SCORE-BOOST-007-DEV 검증 보고

## 1. 흔들리는 `connect-simple` 시험의 까닭

실패 자리는 두 번 다 같다(`dist/connect-simple.test.js:294`, SCORE-BOOST-004 `adapters-mut.log`와 006 `merge-fail-1/product-test.log`): 재시작한 MCP 프로세스에서 연결을 마친 직후 `knowslink_text_receive`가 `state: "failed"`를 돌려준다. 시험이 `error` 칸을 버리고 있어 까닭이 기록에 없었다.

**까닭(코드):** 연결이 끝나면 `connected()`(mcp-connect.ts)가 `void startAuto()`로 자동 수신을 기다리지 않고 시작한다. `startAuto`는 Windows에서 ACL 검사(PowerShell)를 세 번 돌리므로 1~2초, 바쁠 때는 더 걸린다. 그 사이에 온 수동 receive는 `state.auto`가 아직 없으니 `serial` 없이 relay를 pull한다(mcp-text.ts). 곧 `startAuto`가 끝나 자동 루프의 첫 tick이 같은 메시지를 또 lease한다. 두 저장(`Inbox.store`)이 같은 프로세스라 같은 tmp 이름 `<id>.json.<pid>.tmp`를 `open(wx)`하고, 늦은 쪽이 `EEXIST`로 실패한다. 수동 쪽이 지면 `publicFailure`가 `failed`로 답한다.

- 임시 기록으로 확인(지금은 지움): 평소 실행 두 번 모두 receive 시작 때 `auto=false`였고 relay에서 같은 메시지의 pull 두 개가 겹쳤다(held=2). 평소에는 두 답이 300~400ms 떨어져 와서 저장이 겹치지 않는다. 바빠서 `fsync`가 느려지면 저장이 겹쳐 실패한다.
- 다시 일으킨 방법: 가짜 relay가 같은 메시지의 lease 답을 첫 pull 뒤 2초에 함께 돌려준다(`leaseAt`, ack에서 풀림). 바쁜 디스크가 두 저장을 겹치게 하는 것을 흉내 낸 것이다. 제한 시간과 기대 값은 그대로다. 단언에 `error` 칸을 더해 다음 실패에서는 까닭이 보이게 했다(`error: undefined` 기대).
- 고치기 전 임시 기록으로 잡은 예외: `Error: EEXIST: file already exists, open '…\inbox\01a2caca-….json.25108.tmp'`(3건)

**고침:** `startAuto`는 시작을 한 번에 하나씩 하고(`starting` 사슬), 수동 receive는 `await autoStarted()` 뒤에 receiver를 고른다(mcp-receive.ts, mcp-text.ts). 시작이 끝나면 `state.auto.serial`을 거치므로 lease가 나란히 돌지 않는다. `startAuto`를 부르는 곳(연결 완료, 서버 시작)은 그대로 `void`로 부른다.

| 조건 | 고치기 전 | 고친 뒤 |
|---|---|---|
| 가짜 relay 함께 답하기, 4개 동시 실행 | 8번 중 6번 실패, 4번 중 3번 실패(같은 `state: 'failed'`) | 20번(4×5) 중 실패 0 |
| 함께 답하기 없음, 8개 동시 1회 · 12개 동시 2회 | 32번 중 실패 0(평소에는 드묾) | — |

기록: `D:/workspace/KnowsLink/.devtools/score-boost-007-dev/`(`before-fix.log`, `after-fix.log`, `stress-12x2.log`, `receive-errors.log`, `acl.log`, 되풀이 도구 `stress.mjs`).

먼저 의심한 ACL 검사 시간 초과(`windowsACL`의 `timeout: 10000`이 `PrivateFolderError`→`failed`)는 기록상 receive 단계에서 PowerShell이 뜨지 않아(캐시) 까닭이 아니었다. 다만 바쁠 때 10초를 넘기면 같은 `failed`가 될 수 있는 길로 남는다.

## 2. 저장소가 멈췄을 때 `/remote/oauth/authorize`

`admissionFailed`(capacity.go)가 이 주소를 Accept에 `text/html`이 있을 때만 사람 화면으로 본다. 같은 주소의 다른 거절(`authorizeRefused`)과 같은 가르기다. 화면은 다른 사람 주소와 같은 `refused` "요청 대기"와 `storeStopped` 글(이미 번역됨)이고 상태는 `statusFor(err)` 503이다. 주석도 맞췄다.

| 요청 | 앞 | 뒤 |
|---|---|---|
| `GET /remote/oauth/authorize`, Accept `text/html,…` | 503 `{"error":"unavailable"}` | 503 화면 "지금 서버가 응답하지 못해 요청을 처리하지 못했습니다…"(en "…so the request was not processed. Nothing changed. Try again in a moment.") |
| 같은 주소, Accept 없음 · `application/json` | 503 `{"error":"unavailable"}` | 같음(바이트 비교) |

`TestStoppedStoreAnswersHTTP`의 기계 주소 목록에 있던 authorize+`text/html` 한 줄은 과제 3번이 바꾸라는 답이라 화면 단언(ko·en)으로 옮기고, Accept 없음·`application/json`의 JSON 바이트 비교를 더했다(결정 기록 `fullops decision`).

## 시험

- `node run-tests.mjs`(Node 22.22.2, 어댑터 30개 파일): PASS, connect-simple 48s.
- `python3 scripts/make.py lint`: PASS.
- `go test ./internal/relay/`, `go vet -tags=integration ./internal/relay/`: PASS.
- 바꾼 통합 시험: 격리 컨테이너 `kl-score7dev-pg`(postgres:17-alpine, migrate 적용)·`kl-score7dev-redis`로 `TestStoppedStoreAnswersHTTP`, `TestGoogleStartConnectionRefusalsMatch` PASS. 검출력: `browser` 조건의 Accept 검사를 `false`로 바꾸면 `store_stopped_integration_test.go:32: missing "지금 서버가 응답하지 못해…" in {"error":"unavailable"}`로 실패함을 보고 되돌렸다.
- 전체 통합 `go test -tags=integration -count=1 ./internal/relay/`: PASS(237.9s), 끝에 한 번. 컨테이너는 끝난 뒤 이름으로 지웠다.
- `fullops lint --from 7f158fe`(head b16aad0b): product-lint PASS, product-test(`make test`) PASS 103.7s, ERROR 0, WARNING 2(SIZE-001: connect-simple.test.ts 447줄, capacity.go 324줄, 둘 다 전부터 상한 300 초과).

## 확인하지 못한 것

- 원래 두 실패(004·006)의 `error` 값은 기록에 없다. 같은 자리·같은 모양과 코드로 이번 까닭이라고 판단했다.
- Linux에서는 ACL 검사가 없어 `startAuto`가 곧 끝나므로 이 시험이 경쟁을 거의 만들지 못한다. 새 함께 답하기 relay는 Windows에서 검출력을 보였다.
- ACL 검사 시간 초과(10초)가 `failed`가 되는 길은 이번 까닭이 아니어서 그대로 두었다.
- `-race`는 Windows에 cgo가 없어 돌리지 않았다.
