---
title: SCORE-BOOST-020-DEV 검증 보고
status: draft
updated: 2027-01-01
owner: dev
tasks: [SCORE-BOOST-020-DEV]
summary: 연결 길의 invalid_auth·sender_not_allowed·409 capacity에 두 언어 글을 붙이고 앱의 unconfirmed에도 보인다. 알림이 못 간 파일 시험을 더했다
---
# SCORE-BOOST-020-DEV 검증 보고

## 드러나는 것 (연결 길 `/v1/connect/*`만, `connectionResponse`)
| 코드·자리 | 누가 부르나 | 지금 코드가 말하는 것 | 새 글이 말하는 것 | 판단 |
|---|---|---|---|---|
| invalid_auth 401: start(토큰 재사용), poll(없음·증명 틀림·닫힘), info/prepare/complete(`connection`: 없음·만료·사용·취소·에이전트 철회·계정 꺼짐) | 누구나(서명한 익명 포함) | 이 시도로는 안 됨 | 까닭 다섯을 "일 수 있다"로 모두 나열, 어느 것인지 없음 | 더하지 않음. 붙임 |
| sender_not_allowed 403: info(다른 앱), prepare(다른 앱·순서·kid), complete(다른 앱·승인 전) | 유효한 토큰을 가진 쪽만 | 이 앱·이 단계는 안 됨 | 다른 앱이거나 순서가 틀렸을 수 있음 | 더하지 않음. 붙임 |
| capacity 409: start(대기 연결 2000), complete(활성 키 3·키 기록 20) | start 누구나, complete 토큰 가진 쪽 | 한도 | 서버 대기 연결이나 이 에이전트의 키 한도 둘 다 나열 | start에서는 코드로 이미 서버 한도임을 앎. 더하지 않음. 붙임 |
| capacity 429(입장, `capacityResponse`) | 누구나 | 1초 동시 처리 한도 | 바꾸지 않음 | `/files/`와 함께 쓰는 앞단이고 상태가 다르며 앱은 이미 rate_limited 글과 폴링 유지(`transient`)로 답한다 |

## 세 글 전문 (`internal/relay/device.go` `connectNext`, 모두 400 UTF-16 이하, 시험이 확인)
- invalid_auth: This request was not done: the attempt may have expired, been used or cancelled, or its agent or account was turned off. Check My agents on the KnowsLink site, then start the KnowsLink connection again from the app with a new link. 이 연결 시도는 만료·사용·취소됐거나 에이전트나 계정이 꺼졌을 수 있어 이 요청을 처리하지 못했습니다. KnowsLink 사이트의 내 에이전트를 확인한 뒤 이 시도가 아닌 새 링크로 앱에서 KnowsLink 연결을 다시 시작하세요.
  - 저장 여부를 말하지 않는다: complete가 성공한 뒤 답을 잃고 같은 토큰으로 다시 complete하면 invalid_auth이고 키는 이미 있다(리뷰 msg_0ed6ef06fee3). sender_not_allowed·capacity는 complete에서 모두 `addAgent`·키 저장 전에 나와 "저장하지 않았습니다"가 참이다(capacity는 새 에이전트엔 키가 0이라 나오지 않는다).
- sender_not_allowed: This request does not fit the connection attempt, so nothing was saved: it may come from a different app or be out of order. Start the KnowsLink connection again from the app that will use it. 이 요청이 연결 시도와 맞지 않아 아무것도 저장하지 않았습니다. 다른 앱에서 왔거나 순서가 맞지 않았을 수 있습니다. 이 연결을 쓸 앱에서 KnowsLink 연결을 다시 시작하세요.
- capacity: A limit was reached, so nothing was saved: too many connections are waiting on the server, or this agent holds as many keys as it can. Try again in a few minutes; if it repeats, start the KnowsLink connection again as a new agent. 한도에 도달해 아무것도 저장하지 않았습니다. 서버에 기다리는 연결이 너무 많거나 이 에이전트가 가질 수 있는 키가 다 찼습니다. 몇 분 뒤 다시 시도하고, 계속되면 새 에이전트로 KnowsLink 연결을 다시 시작하세요.

## 앱이 보이는 글 (`adapters/src/reasons.ts`)
- 앞: unconfirmed는 "브라우저 동의는 끝났지만 키 저장을 확인하지 못했습니다. 다시 연결하면 먼저 이 시도를 확인합니다."만 보였다.
- 뒤: 같은 글 뒤에 `[invalid_auth] <서버 글>`을 붙인다. state·reason·agent·name은 그대로다. unexpected도 같은 함수로 붙인다. poll의 401은 지금처럼 expired·cancelled로 바뀌고 서버 글을 보이지 않는다(그 글이 이미 새 링크를 말한다).
- 어긋남(알림): 동의가 끝난 시도에서 그냥 다시 연결하면 `finishLogin`이 같은 시도를 다시 complete하므로 같은 거절이 되풀이된다. 시도를 치우고 새 링크를 내는 것은 `knowslink_connect`의 `fresh:true`(설치 도구는 fresh)뿐이다. 도구 답의 next가 이를 안내한다(`mcp-connect.ts:43`: Calling knowslink_connect again checks this attempt first; pass fresh:true only if the user, after checking My agents on the web, chooses a new agent.). invalid_auth 글도 내 에이전트 확인 뒤 새 링크로 시작하라고 해 맞는다. 동작은 바꾸지 않았다.
- 옛 설치본: 게시된 마지막 판 0.1.11(2026-12-10)에는 `relayDetail`이 없다(2026-12-31 9bfbafc8에 생김). 0.1.11 이하는 코드만 보이고, 0.1.11 다음 게시판부터 unexpected와 unconfirmed에 글이 보인다. 게시하지 않았다.

## 맞춘 기존 시험
- `device_test.go` `TestDeviceGoogleConnection` completion replay에 invalid_auth·키 남음·글 단언을 더함(이전 글로 FAIL `replay text`). `TestConnectionResponseErrorPriority` command error: 본문 전체 비교에 invalid_auth 글을 더함. `connect_refusal_test.go` `TestConnectJSONRefusalSaysCauseAndNextStep`: 코드 목록에 셋을 더하고, 끝의 "다른 거절엔 글이 없다" 검사를 invalid_auth에서 invalid_schema(연결 길의 글 없는 코드)로 옮김. 그 밖의 기대 값은 그대로다.

## 파일 시험 `TestFileNoticeNotSentKeepsFile` (files_integration_test.go)
- 한도는 받는 쪽이 아니라 보내는 소유자의 대기 몫 `ownerQueueLimit=20`(capacity.go:93)이다. 실제 `knowslink_send` 20번으로 채우고 21번째가 capacity인지 먼저 본다. 실제 소켓 PUT 업로드 답이 200, `state:sent`, `notice:not_sent`, `notice_reason:capacity`, receipt 없음. 받는 쪽 file_list에 그 파일 하나, file_receive 바이트가 같음. 보낸 쪽이 아는 곳은 업로드 답뿐이고 시험이 그것을 본다.
- 망가뜨림: 알림 실패에 `return nil, err` → FAIL `upload 409 {"error":"capacity"}`; `delete(st.Files, id)` 추가 → FAIL `list without the notice []`. files.go는 되돌렸다.

## 고치기 전 실패 확인과 실행
- base의 device.go로 두 Go 시험 FAIL, base의 reasons.ts로 failure-reasons.test FAIL(`ko unconfirmed invalid_auth`). 새 코드로 PASS. `go test ./internal/relay` ok, Postgres·Redis 컨테이너(kl-score-boost-020-*, 끝나고 이름으로 지움)로 `go test -tags=integration ./internal/relay` ok 308s, adapters `npm run check`·`npm test` 30개 파일 PASS.
- 확인하지 못한 것: `-race`, Rust 셸(`KNOWSLINK_MCP_URL`) 경로, 진짜 앱으로 연결하는 수동 확인(글은 단위·통합 시험으로만 봤다).
