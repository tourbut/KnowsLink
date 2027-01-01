---
title: SCORE-BOOST-021-DEV 검증 보고
status: draft
updated: 2027-01-01
owner: dev
tasks: [SCORE-BOOST-021-DEV]
summary: "연결 거절 20개 코드(1c)와 파일 끊김 20개 상황(5b)을 고치기 전에 훑어 표로 만들고, 모자란 JSON 글 6곳·화면 글 5곳·파일 단언 7곳을 채웠다. Redis를 정말 비우는 파일 시험을 더했다"
---

# SCORE-BOOST-021-DEV 검증 보고

오류 코드, 상태 코드, 동작은 바꾸지 않았다. 바뀐 것은 거절 답에 붙는 `error_description`과 화면의 글뿐이다.

## 1c 표 (고치기 전 → 뒤)

### 앱이 읽는 JSON

| 자리 | 코드 | 고치기 전 | 뒤 |
|---|---|---|---|
| 입장 실패(저장소 멈춤) `/v1/connect/start·poll·info·prepare·complete` | unavailable 503 | `{"error":"unavailable"}`만 | `connectNext` 두 언어 글 (`admissionBody`) |
| 입장 실패 `/remote/oauth/register`·`/remote/oauth/token`·`/.well-known/oauth-*` | unavailable 503 | `{"error":"unavailable"}`만 (앞 채점이 깎은 자리) | `oauthNext["unavailable"]` ASCII 글 |
| 입장 실패 `/remote/oauth/authorize` (text/html 아님) | unavailable 503 | 글 없음 | D204로 그대로 둠 |
| 연결 transaction 도중 저장소 멈춤(`deviceAPI`, `connectAPI`) | unavailable 503 | `respond`로 글 없음 | `connectionResponse`가 err에도 `connectBody` |
| 입장 429 `/v1/connect/*` (`capacityResponse`) | capacity | `retry_at`만 | 서버가 바쁜 경우도 담은 capacity 글 |
| 입장 429 `/v1/connect/*` (`rateLimited`) | rate_limited (목록 밖) | `retry_at`만 | 글 |
| 입장 본문 읽기 실패, `decodeCommand` 실패 `/v1/connect/*` | invalid_json (목록 밖), invalid_schema | 글 없음 | `connectUnreadable` |
| poll의 거절된 시도, complete의 `agentLimit` | agent_rate 429, service_capacity 409 | 글 없음 (`retry_at`만) | 글 |
| prepare의 kid 꼴이 틀림 | sender_not_allowed | "다른 앱이거나 순서"만 | "요청의 형식이 틀렸을 수 있음"과 "계속되면 앱 업데이트"를 더함 |
| start·complete의 capacity 409 | capacity | 대기 연결·키 한도 | 같은 글에 "서버가 바쁨"을 더함 (429와 한 글) |
| invalid_signature·key_exists·invalid_auth | 그대로 | 글 있음 | 그대로 |
| OAuth 등록·토큰·메타데이터·revoke의 handler 안 거절 | invalid_client_metadata·invalid_redirect_uri·invalid_request·invalid_grant·temporarily_unavailable | 글 있음 | 그대로 |
| authorize의 JSON 거절 | invalid_request (까닭 넷) | `authorizeNext` | D204로 그대로 둠 |
| OAuth 주소의 입장 429 | capacity·rate_limited | HTML 거절 페이지(한국어/영어, 까닭·할 일 있음) | 그대로 둠: JSON으로 바꾸면 본문 형식이 바뀌는 동작 변경 |
| 입장 실패 `/remote/oauth/revoke` | unavailable | 글 없음 | 그대로 둠: 연결이 아니라 끊기 |

- 글이 붙는 코드는 모두 어댑터 `RELAY_CODES`(adapters/src/core.ts:67-95)에 있고, 어댑터는 칸 하나가 는 것을 무시하거나 `[code] 글`로 붙인다. 0.1.11까지 게시된 앱은 `relayDetail`이 없어 코드만 보인다(앞 과제와 같다). OAuth 클라이언트에게 `error_description`은 표준 칸이다.
- `abnormal_clock`(503)은 목록 밖이고 어댑터도 코드를 모르므로 글을 붙이지 않았다(새 시험이 붙지 않음을 확인한다).

### 사람이 보는 화면

영어 번역이 빠진 자리는 없었다(화면 글 약 95개를 `web/src/i18n/dict.json`에 대 봄). 나머지 자리는 모두 까닭과 할 일이 있었다. 모자란 것은 아래다.

| 자리 | 코드 | 고치기 전 | 뒤 |
|---|---|---|---|
| `/home/agents` 등 `humanPage`에서 저장소가 도중에 멈춤 | unavailable | `safeProblem` 기본 글 "처리할 수 없습니다. 대상과 권한을 확인하세요" (까닭·할 일 둘 다 틀림) | `safeProblem`이 `serverUnavailable` |
| 앱 연결에서 키 기록이 찬 기존 에이전트를 고름 (device-confirm) | capacity | "운영 한도, 잠시 뒤 다시, 친구 정리" (기다려도 안 풀림) | `reattachFullDevice`, 시도는 남아 새 에이전트로 승인됨 |
| 원격 동의에서 같은 경우 | capacity | 같은 일반 글 | `reattachFullRemote` |
| device-confirm을 Google 아닌 로그인으로 누름 | invalid_auth | "연결 수단이 만료·취소·사용되었거나…" (까닭 틀림) | `googleOnlyConnect` (401 그대로) |
| 웹에서 시작한 연결의 승인·연결 화면에서 저장소 멈춤 | unavailable | `connectUnavailable` "앱이 보여 준 연결 링크를 다시 여세요" (웹 흐름엔 그런 링크가 없음) | `webConnectUnavailable` |
| `/home/connections/{id}` 403 | (코드 없음) | "연결을 조회할 수 없습니다."만 | `connectionNotFound` (없음·끝남·남의 것 모두 같은 글) |
| 웹 연결 안내 "연결이 막혔을 때" (`web/src/mcp-guide.jsx`) | unavailable | 줄 없음 (`TestOAuthRefusalSaysCauseAndNextStep`은 `temporarily_unavailable` 안의 글자로 통과) | 1차: `temporarily_unavailable`과 한 줄로 합쳐 보임 (아래 "1차 재작업") |
| 웹 흐름 confirm·cancel의 만료 | invalid_auth | 401이라 링크가 로그인 화면, 글은 "웹에서 하던 일이면 다시 로그인" | 그대로 둠: 맞게 하려면 상태 코드를 바꿔야 함 |
| 8 KB를 넘는 폼 POST의 입장 본문 읽기 실패 | invalid_json | 브라우저에 JSON | 그대로 둠: 화면으로 바꾸면 본문 형식 변경. 정상 폼은 닿지 않는 크기 |
| 입장 429·503 화면의 언어 | — | 회원 언어가 아닌 브라우저 언어(U3 설계) | 그대로 둠 |

## 새 글의 전문

`/v1/connect/*` (`internal/relay/device.go` `connectNext`, 모두 UTF-16 400자 이하, 따옴표·제어 문자 없음, 시험이 확인):

- `sender_not_allowed`: This request does not fit the connection attempt, so nothing was saved: it may come from a different app, be out of order or be malformed. If this repeats, update the app. Start the KnowsLink connection again from the app that will use it. 이 요청이 연결 시도와 맞지 않아 아무것도 저장하지 않았습니다. 다른 앱에서 왔거나 순서가 맞지 않거나 요청의 형식이 틀렸을 수 있습니다. 계속되면 앱을 업데이트하세요. 이 연결을 쓸 앱에서 KnowsLink 연결을 다시 시작하세요.
- `capacity`: A limit was reached, so nothing was saved: the server is busy or has too many connections waiting, or this agent holds as many keys as it can. Try again in a few minutes; if it repeats, start the KnowsLink connection again as a new agent. 한도에 도달해 아무것도 저장하지 않았습니다. 서버가 바쁘거나 기다리는 연결이 너무 많거나, 이 에이전트가 가질 수 있는 키가 다 찼습니다. 몇 분 뒤 다시 시도하고, 계속되면 새 에이전트로 KnowsLink 연결을 다시 시작하세요.
- `agent_rate`: This account has made as many new agents as it can in 24 hours, so no new agent was made. Existing agents keep working. After the time shown, start the KnowsLink connection again from the app. 24시간 안에 새 에이전트를 만들 수 있는 만큼 만들어 새 에이전트를 만들지 않았습니다. 기존 에이전트는 그대로 쓸 수 있습니다. 안내된 시각이 지난 뒤 앱에서 KnowsLink 연결을 다시 시작하세요.
- `service_capacity`: The service cannot make new agents right now, so no new agent was made. Existing agents keep working. Later, start the KnowsLink connection again from the app. 지금은 서비스 용량 때문에 새 에이전트를 만들지 않았습니다. 기존 에이전트는 그대로 쓸 수 있습니다. 나중에 앱에서 KnowsLink 연결을 다시 시작하세요.
- `rate_limited`: Too many requests came in, so this one was not handled. Wait until the time shown, then try again from the app; if the link has expired by then, start the KnowsLink connection again. 요청이 너무 많아 이 요청을 처리하지 않았습니다. 안내된 시각이 지난 뒤 앱에서 다시 시도하고, 그때 링크가 만료됐으면 앱에서 KnowsLink 연결을 다시 시작하세요.
- `unavailable`: The KnowsLink server cannot answer right now, so this step was not confirmed. Wait a moment and try again from the app; if it still fails, start the KnowsLink connection again from the app. 지금 KnowsLink 서버가 응답하지 못해 이 단계가 처리됐는지 확인하지 못했습니다. 잠시 뒤 앱에서 다시 시도하고, 그래도 안 되면 앱에서 KnowsLink 연결을 다시 시작하세요.
- `invalid_schema`, `invalid_json` (`connectUnreadable`): This server cannot read the connection request this app sent, so nothing was saved. Update the app or plugin, then start the KnowsLink connection again from it. 이 앱이 보낸 연결 요청을 서버가 읽지 못해 아무것도 저장하지 않았습니다. 앱이나 플러그인을 업데이트한 뒤 그 앱에서 KnowsLink 연결을 다시 시작하세요.


- unavailable은 transaction이 저장한 뒤 멈췄을 수 있어 "바뀐 것 없음"을 말하지 않는다. 그 뒤 같은 complete를 다시 하면 invalid_auth가 되고, 그 글이 새 링크로 다시 시작하라고 한다. 입장 단계(handler 전)도 같은 글을 쓴다.
- capacity 글의 "nothing was saved"는 429(handler가 돌지 않음), start의 대기 연결 한도, complete의 키 한도(`addAgent`·키 저장 전) 모두에 참이다.

OAuth (`remote_auth.go` `oauthNext`, ASCII만, RFC 6749 5.2): `unavailable`: KnowsLink cannot answer right now, so this request was not handled. Wait a few minutes, then try again; if the app still shows this, connect KnowsLink again from the app.
- 입장에서만 쓴다. handler가 돌지 않아 로그인 코드도 쓰이지 않았으므로 같은 코드로 다시 해도 된다(기한 안이면). handler 안의 저장소 실패는 지금처럼 `temporarily_unavailable`이다.

화면 (`member_agents.go`, 영어는 `i18n_en_member.go`와 `web/src/i18n/dict.json`):
- googleOnlyConnect: 앱 연결은 Google 계정으로 로그인해야 승인할 수 있습니다. 아직 승인하지 않았습니다. Google 계정으로 다시 로그인한 뒤 앱이 보여 준 연결 링크를 다시 여세요. / An app connection can be approved only when signed in with a Google account. It was not approved. Sign in again with your Google account, then open the connection link the app showed you again.
- reattachFullDevice: 고른 에이전트에는 새 키를 더 연결할 수 없습니다(키 기록 보호 상한). 기다려도 풀리지 않습니다. 앱이 보여 준 연결 링크를 다시 열고 새 에이전트를 골라 승인하세요. 고른 에이전트와 그 키는 그대로입니다. / The chosen agent cannot take another key (key record limit), and waiting does not change that. Open the connection link the app showed you again, choose a new agent and approve. The chosen agent and its keys stay as they are.
- reattachFullRemote: 같은 글에서 할 일만 "이 화면에서 새 에이전트를 골라 다시 승인하세요." / "Choose a new agent on this screen and approve again."
- webConnectUnavailable: 지금 서버가 응답하지 못해 연결을 이어 가지 못했습니다. 잠시 뒤 내 에이전트에서 이 연결을 다시 여세요. 10분이 지나 만료됐으면 내 에이전트에서 연결을 새로 시작하세요. / The server could not answer right now, so the connection could not go on. In a moment, open this connection again from My agents. If 10 minutes have passed and it expired, start a new connection from My agents.
- connectionNotFound: 이 연결을 찾을 수 없습니다. 없거나 끝났거나 내 연결이 아닙니다. 내 에이전트에서 연결을 새로 시작하세요. / This connection cannot be found: it does not exist, has ended or is not yours. Start a new connection from My agents.
- 더 알려 주는 것: 없다. 각 글은 그 자리의 모든 까닭에 같고, 남의 시도·에이전트가 있는지 가리지 않는다. googleOnly와 reattach는 로그인한 회원 자신의 상태만 말한다.

## 5b 표 (고치기 전 → 뒤)

모든 `integration` 시험은 `httptest.NewServer`의 실제 소켓으로 MCP와 일회용 주소를 부른다(3번은 원시 TCP).

| # | 시험 | 고치기 전 단언 | 빠진 것 | 뒤 |
|---|---|---|---|---|
| 1 크기 다름 | TestFileRoundTrips, TestFileAddressRefusalsAreFree, TestFileLimitsAndExpiry | 422 `file_size_mismatch`, 같은 주소로 온전한 PUT 200 | 주소 PUT 422 뒤 남은 것 | 422 뒤 디스크 0·목록 없음·usage `[]` |
| 2 해시 다름 | TestFileUploadWithOtherBytes | 422와 `noTrace` | 없음 | 그대로 |
| 3 올리기 중 끊김 | TestFileUploadCutOff | 끊은 뒤 `noTrace`, 새 주소로 같은 바이트 | 없음 | 그대로 |
| 4 두 번 쓴 주소 | TestFileRoundTrips, TestFileAddressUsedTwiceAtOnce | 두 번째 PUT·GET 404 (같은 바이트로만) | 다른 바이트의 두 번째 PUT, 쓴 GET 주소 뒤 파일이 남는지 | 한 바이트 다른 PUT이 404 `file_link_invalid`이고 뒤 GET이 첫 바이트, 쓴 GET 뒤 목록 `[id]`와 새 주소로 같은 바이트 |
| 5 기한 지난 주소 | TestFileAccess | GET 404만 | 까닭, 파일 유지 | 404 `file_link_invalid`, 목록 `[id]`, 새 주소로 같은 바이트 |
| 6 받기 전 만료 | TestFileExpiresBeforeReceipt | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 7 저장 뒤 확인 | TestFileRoundTrips, TestFileRoutes | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 8 연결 해제 뒤 받기 | TestFileAccess | 목록 없음, GET·PUT 404, 정리 뒤 디스크 0 | `file_receive` | `file_not_found` 단언을 더함. 해제는 여전히 `BlockB`를 직접 켠다(아래 그대로 둔 것) |
| 9 내려받기 중 끊김 | TestFileDownloadCutOff | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 10 기록 저장 실패 | TestFileRecordSaveFails | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 11 디스크 가득 | TestFileDiskFull | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 12 정리 중 파일 | TestFileCleanupBesideTransfers | Linux에서 충분 | Windows는 열린 파일을 `os.Remove`가 못 지워 앞부분이 늘 통과 | 그대로 (Linux에서 돌려야 의미) |
| 13 바뀐 바이트 | TestFileRoundTrips(없어짐), TestFileDownloadCutOff(가운데 조각) | 없어진 경우만 인라인 | 바뀐 바이트의 인라인 받기 | 마지막 바이트를 바꾼 파일의 인라인 받기가 거절되고 내용이 나오지 않음, 되돌리면 같은 바이트 |
| 14 relay 재시작 | TestFileSurvivesARelayRestart | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 15 Redis 비워짐 | TestFileLimitsAndExpiry(`clear(st.Files)` 흉내, 남은 수만) | 결과를 직접 단언 (앞 채점과 같음) | 흉내, 수만 | **새 `TestFileBytesLeftByAnEmptiedRedis`** (아래) |
| 16 동시 두 번 | TestFileAddressUsedTwiceAtOnce | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 17 알림 없어짐 | TestFileNoticeNotSentKeepsFile(못 감), TestFileRoundTrips(`clear` 흉내) | 결과를 직접 단언 (앞 채점과 같음) | 없어짐은 흉내 | 받는 쪽이 알림을 `knowslink_ack`로 실제 확인하고 다시 받으면 없음, 목록 `[id]`, 뒤 인라인 받기의 바이트가 같음 |
| 18 새 주소 | TestFileAddressRefusalsAreFree | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 19 대기 수 상한 | TestFileWaitingLimitKeepsEarlierFiles | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |
| 20 큰·작은 왕복 | TestFileRoundTrips | 결과를 직접 단언 (앞 채점과 같음) | 없음 | 그대로 |

## Redis를 비운 뒤의 시험 `TestFileBytesLeftByAnEmptiedRedis` (file_redis_flush_integration_test.go)

- 기록의 자리: 파일 기록은 Redis에만 있다(store.go:96 `json:"-"`, ephemeral.go). Postgres 행은 Redis 사본의 이름만 가진다. Redis만 비면 마지막 커밋을 한 relay 프로세스가 `keptEphemeral`로 기록을 Redis에 되살리므로 기록은 사라지지 않는다(`TestReadTextComesOnceAcrossRedisRestart`가 지킨다). 기록이 정말 사라지는 것은 **Redis가 빈 채로 돌아오고 relay도 다시 뜨거나, 마지막 커밋을 하지 않은 다른 relay가 먼저 읽을 때**다. 운영(compose의 `--save ""`, `--appendonly no`)에서 Redis와 relay가 함께 다시 뜬 것과 같은 상태를 시험이 만든다.
- Redis 나눠 쓰기: 패키지의 시험은 `t.Parallel` 없이 차례로 돌고 모두 `TEST_REDIS_URL`의 한 DB를 쓴다(다른 시험도 그 DB를 `FlushDB`한다). 이 시험은 그 DB를 비우지 않고 자기만 쓰는 논리 DB 15(URL이 15면 14)를 만들어 그것만 `FLUSHDB`한다.
- 차례: 실제 HTTP로 주소 PUT 둘과 인라인 하나를 올림 → 우리 것이 아닌 `other.txt`와 `notes/keep.md`를 폴더에 둠 → `FLUSHDB` → 같은 Postgres·폴더로 새 Service와 새 `httptest.NewServer` → 목록이 빈 것을 확인(기록이 정말 사라짐) → 새 파일을 실제 PUT → `cleanup` → 앞 세 파일의 바이트 없음·`file_not_found`, 폴더가 정확히 `[새 파일, notes, other.txt]`, 둘의 내용이 그대로, 새 파일이 목록에 하나이고 이름 `after.bin`, 받은 바이트가 보낸 것과 같음.
- 망가뜨림(끝나고 되돌림):
  - 정리가 지우지 않음(`removeFile` 뺌) → FAIL `bytes without a record stay`
  - 기록이 있는 파일까지 지움 → FAIL `folder after cleanup [notes other.txt]`
  - UUID 이름이 아닌 파일까지 지움 → FAIL `folder after cleanup [… notes]` (other.txt 잃음)
  - 정리가 남길 파일을 망가뜨림 → FAIL `after cleanup the file is 422 30 bytes`
- `TestFileLimitsAndExpiry`의 흉내 부분은 "UUID가 아닌 이름은 정리가 건드리지 않음"을 빠르게 지키는 단언으로 남겼다.

## 맞춘 기존 시험 (글이 붙어 바뀐 기대 값)

- `store_stopped_integration_test.go` `TestStoppedStoreAnswersHTTP`: `/v1/connect/start`, `/.well-known/oauth-authorization-server`, `/remote/oauth/register`, `/remote/oauth/token`의 기대 본문을 글이 붙은 JSON으로 바꿈. poll·info·prepare·complete·oauth-protected-resource(글 붙음)와 `/v1/pull`·revoke(그대로)를 더함.
- `device_test.go` `TestConnectionResponseErrorPriority` transaction error: `{"error":"unavailable"}` → 글이 붙은 본문.
- `connect_refusal_test.go` `TestConnectJSONRefusalSaysCauseAndNextStep`: 코드 목록에 여섯을 더하고 `connectNext`와 수가 같음을 봄, transaction 오류 길도 봄. 끝의 "다른 거절엔 글이 없다"를 invalid_schema(이제 글이 있음)에서 abnormal_clock으로 옮김.
- 그 밖의 기대 값은 바꾸지 않았다.

## 새 시험과 망가뜨림

- `TestAdmissionRefusalsSayNextStepOnlyWhileConnecting`(단위): `/v1/connect/*` 다섯의 입장 503·429 capacity·429 rate_limited에 글, OAuth 등록·토큰·메타데이터 셋의 503에 ASCII 글, `/v1/send`·`/v1/pull`·`/v1/agents`·`/mcp`·`/files/`·`/owner`·`/install/`·authorize·revoke에는 글이 붙지 않음, `respond`로 나가는 같은 코드에도 붙지 않음(앞 리뷰의 low 셋째).
- `TestConnectScreenStopsFitTheirPlace`(단위): 화면 글 다섯의 한국어·영어(영어 화면에 한국어 없음), `safeProblem(unavailable)`.
- `TestGoogleDeviceHTTP`(통합)에 키 기록이 찬 에이전트 고르기(409와 글, 그 뒤 새 에이전트로 303)와 Google 아닌 로그인(401과 글)을 더함.
- 망가뜨림(모두 되돌림): 입장 글을 뺌 → FAIL connect_refusal_test.go:204와 store_stopped:65(`/v1/connect/start`·`poll`); transaction 길을 `respond`로 되돌림 → FAIL :158과 device_test.go:233; 모든 주소에 글 → FAIL :210과 store_stopped:65(`/v1/send`, `/v1/pull`); unavailable 글 없앰 → FAIL :153, :204; reattach 글을 되돌림 → FAIL device_integration_test.go:208; Google 아닌 로그인을 되돌림 → FAIL :215. 5b에 더한 단언(1, 4, 5, 8, 13, 17)은 제품이 이미 맞아 고치기 전 코드에서도 통과한다. 제품을 망가뜨린 확인은 아래 "1차 재작업"에 있다.

## 실행

- 컨테이너 `kl-score-boost-021-pg`(postgres:17-alpine, 127.0.0.1:55571), `kl-score-boost-021-redis`(redis:8.10.2-alpine, 127.0.0.1:55572, 저장 끔). 스키마는 db/migrations의 Up만 적용. 끝나고 이름으로 지움.
- `go test ./internal/relay` ok, `go test -tags integration ./internal/relay` ok(고치는 도중과 끝에 전체 두 번), `web` `npm test` 38 pass, `fullops lint`는 커밋 뒤.
- 임시 폴더: `D:/workspace/KnowsLink/.devtools/score-boost-021-dev/` (up.sql, 로그, 되돌림용 사본).

## 확인하지 못한 것

- `-race`, `browser` 태그 시험, Rust 셸(`KNOWSLINK_MCP_URL`) 경로, 진짜 앱·OAuth 클라이언트로 연결하는 수동 확인.
- 원격 동의의 `reattachFullRemote`는 단위 시험(글과 번역)으로만 봤고 그 화면을 통합 시험으로 그리지 않았다.
- 8번의 해제는 실제 차단 경로가 아니라 `BlockB`를 직접 켠다. 12번은 Windows에서 돌려 앞부분이 의미가 없다.

## 완료 보고

- 산출물: D05(interface-design.md) `/v1/connect/*`와 OAuth 입장 거절의 `error_description`을 적음.
- 산출물: SAR-CONNECT-SIMPLE-001.md 고칠 필요 없음 — 그 표는 앱(adapters/src/reasons.ts)이 보이는 글이고, 이번에는 서버 답에 칸만 더해 앱의 글과 동작이 그대로다.

## 1차 재작업 (round 1)

### 웹 안내의 unavailable 줄

- `web/src/mcp-guide.jsx` `stuck`: 한 줄이 코드 여럿을 가질 수 있게 하고(`<dt>`에 코드를 쉼표로 나란히), `temporarily_unavailable`과 `unavailable`을 한 줄로 합쳤다. 두 코드는 사람에게 같은 뜻이고 할 일도 같아서, 비슷한 두 줄을 따로 두지 않았다.
- 글(둘 다 `oauthNext`의 뜻과 같고 내부 이름 없음): 서버가 지금 답할 수 없습니다. 몇 분 뒤 앱에서 다시 시도하고, 그래도 이 코드가 보이면 앱에서 KnowsLink를 다시 연결하세요. / The server can't answer right now. Try again from the app in a few minutes; if this code still shows, connect KnowsLink again from the app.
  - 앞 글("몇 분 뒤 앱에서 다시 연결하세요")을 바꿨다. `unavailable`의 "다시 시도하고, 그래도 안 되면 다시 연결"을 담으려고, 그리고 `temporarily_unavailable`에도 참이라서다.
  - 영어는 `i18n_en_member.go`에 넣고 `KL_WEB_DICT=write`로 `web/src/i18n/dict.json`을 다시 만들었다.
- 시험: `TestOAuthRefusalSaysCauseAndNextStep`이 `oauthNext`의 각 코드를 따옴표로 감싼 `'code'`로 안내에서 찾는다. 안내에서 `'unavailable'`을 빼면 FAIL `the web guide does not explain unavailable`이다(되돌림).
- 권한 `invalid_request`의 "10분 뒤 다시"는 하지 않았다(D204).
- `web` `npm test` 38 pass, `npm run build` 통과. 이 안내를 그리는 브라우저 시험은 없다. 그래서 화면에서 보는 것은 확인하지 않았다.

### 5b에 더한 단언의 망가뜨림

제품 코드를 한 번에 한 곳씩 망가뜨려 해당 통합 시험을 돌리고 되돌렸다. 모두 더한 단언의 줄에서 실패했다.

| # | 망가뜨린 제품 코드 | 실패 |
|---|---|---|
| 1 | 주소 PUT의 크기 검사(`fileAt`)를 빼고 `storeFile`이 실패한 바이트를 지우지 않게 함. 크기 검사만 빼면 `storeFile`이 흔적을 지우므로, 둘을 함께 망가뜨려야 남는 바이트가 생긴다 | `files_integration_test.go:228` a short upload left something 1 |
| 4 | 쓴 올리기 주소를 다시 받아 줌(`fileAt`이 `f == nil`만 봄) | `:239` second upload 503 (404 `file_link_invalid`가 아님) |
| 4 | 내려받기가 끝나면 기록을 지움 | `:262` list after a used address [] |
| 5 | 기한 지난 주소에 다른 까닭(`file_not_found`)으로 답함 | `:347` expired address 404 file_not_found |
| 5 | 기한 지난 주소로 온 요청이 그 파일의 기록을 지움 | `:350` list after an expired address [] |
| 8 | 관계가 끝나도 `sweepFiles`가 기록을 남김 | `:362` file receive가 주소를 줌 (받기 단언을 목록 단언보다 앞으로 옮겨, 받기가 먼저 걸리게 했다) |
| 13 | `readFile`이 열리지 않는 조각을 건너뛰고 크기 검사를 뺌 | `:196` changed bytes were received |
| 17 | 알림 `knowslink_ack`가 그 에이전트의 파일 기록을 지움 | `:163` list after the notice [] |

- 되돌린 뒤 `go test -tags integration -run 'TestFile|TestOAuth|TestWebDictionary'`와 `go test ./internal/relay` 통과. 컨테이너(`kl-score-boost-021-pg`, `-redis`)는 이름으로 지웠다.
- 뺀 단언은 없다. 바꾼 기존 시험의 기대 값은 안내 코드를 찾는 방식(`'code'`)뿐이다.
