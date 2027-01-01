# SCORE-BOOST-021-DEV 리뷰 보고

- base: 9427691af6650f9687daf34e637d20f878d28875
- head: 65b36300fb131bac98ec1d42ee1ccc1b0031703c
- snapshot: D:/workspace/.fullops-review-b344aa93

## 요약

연결 거절 JSON(`connectNext`, `admissionBody`, `connectionResponse`), OAuth 입장 503의 ASCII 글, 화면 글 다섯 개, 웹 안내 줄, 새 Redis 시험, 바뀐 기존 시험을 읽었다. 상태 코드, 오류 코드, 헤더, 연결이 아닌 자리의 본문은 그대로다. 확인한 명령:

- `go test ./internal/relay -run 'Connect|OAuth|Admission|ConnectionResponse|Refusal' -count=1`: ok
- 컨테이너 `kl-review-021-pg`(postgres:17-alpine)와 `kl-review-021-redis`(redis:8.10.2-alpine)를 띄우고 db/migrations의 Up만 적용한 뒤 실행:
  - `go test -tags integration -run TestFileBytesLeftByAnEmptiedRedis -count=3`: 세 번 모두 통과(1.02–1.07s)
  - `go test -tags integration -run 'TestFile|TestStoppedStore|TestGoogleDeviceHTTP|TestRemoteConsent' -count=1`: ok(27s)
- 화면: 리뷰 사본에서 `ClientSteps`만 그리는 하네스를 빌드해 그렸다(아래 8번).

high와 medium은 없다. low 둘과 nit 하나가 있다.

## 발견 사항

1. **low, internal/relay/capacity.go:325-326.** `/v1/connect/*`에 8 KB를 넘는 본문이 오면 입장이 `respond(w, nil, readErr)`로 답해 `{"error":"invalid_json"}`만 나간다. 그런데 qa/report.md:26의 1c 표와 device.go:141의 주석은 이 자리에도 `connectUnreadable` 글이 붙는다고 한다. 새 시험도 이 길은 보지 않는다. 정상 앱은 이 크기에 닿지 않는다. 고치는 법은 둘 중 하나다. 한 줄로 `admissionBody`를 지나게 하고 시험을 더하거나, 표와 주석을 사실대로 고친다.
2. **low, adapters/src/reasons.ts:103-110, connect.ts:172.** `rate_limited`와 `agent_rate`의 글은 "안내된 시각"을 말한다. 어댑터의 `unconfirmed` 길(동의를 마친 complete가 429를 받은 경우)과 `connect.js` CLI는 이 글을 보이지만 시각은 보이지 않는다. 서버 JSON에는 `retry_at`이 늘 있어 서버 쪽은 참이다. 후속으로 둔다.
3. **nit, internal/relay/remote_auth.go:712.** `r`이 바깥의 `*http.Request`를 가린다. 동작에는 문제가 없다.

## 결론

accept. 막는 문제가 없다. 1번은 병합 전에 한 줄로 고치거나 보고서 표를 고치는 것을 권한다.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다. 지시서 둘(`dev.r0.md`, 그 뒤 차수)과 `qa/report.md`의 표를 함께 본다. 검토 사본에는 파일을 만들지 않는다. 시험용 사본과 산출물은 `D:/workspace/KnowsLink/.devtools/review-score-boost-021-dev/`에 두고, 도커는 `kl-review-021-` 접두어로 만들고 이름을 지정해 지운다. `mabu` 컨테이너는 건드리지 않는다. 지울 폴더는 지우지 말고 경로를 적는다.

1. **사실인가.**
   - "아무것도 저장하지 않았습니다":
     - capacity: 입장 429(`capacityResponse`)는 핸들러가 돌기 전이다. 409는 `completeConnection`, `startDevice`, `reattach`의 거절이다. opErr가 나면 transaction이 상태를 다시 읽고 budget만 남긴다(store.go:220-227). 그래서 참이다.
     - sender_not_allowed, invalid_schema, invalid_json: 같은 이유로 참이다.
   - "이 요청을 처리하지 않았습니다":
     - rate_limited: 입장에서만 나간다(`fault("rate_limited")`를 만드는 핸들러가 없다). 참이다.
     - OAuth `unavailable`: 핸들러 안의 저장소 실패는 모두 `temporarily_unavailable`로 답한다(remote_auth.go:490, 503, 543, 1002, 1036). 그래서 `unavailable`은 `admissionFailed`에서만 나간다. 입장 Commit이 애매하게 실패해도 핸들러는 돌지 않았으므로 참이다.
   - "안내된 시각":
     - rate_limited의 `retry_at`은 `rateLimited`가 늘 넣는다.
     - agent_rate의 `retry_at`은 `agentLimit`이 늘 0이 아닌 시각을 준다(connections.go:84).
     - 어댑터가 시각을 보이지 않는 길은 발견 2다.
   - "기다려도 풀리지 않습니다": `reattachDevice`(device.go:82)와 `approveRemote`(remote_auth.go:810)의 reattach `capacity`는 키 기록 상한에서만 나간다. 참이다.
   - 연결 도중의 `unavailable` 글은 "확인하지 못했습니다"라고만 해서 저장됐을 수 있는 경우와 어긋나지 않는다.
2. **드러나는 것.**
   - `connectionNotFound`는 없음, 끝남, 남의 것에 같은 글이다.
   - `googleOnlyConnect`는 로그인한 본인의 발급자만 말한다.
   - reattach 글은 본인이 고른 본인 에이전트만 말한다.
   - 저장소, DB, Redis 같은 내부 이름은 없다.
   - 새로 드러나는 것은 없다.
3. **번지지 않았는가.**
   - `admissionFailed`를 둘로 나눈 것은 갈래가 같다. `respond(w, nil, err)`는 `writeJSON(statusFor(err), errorBody(err))`와 같다(http.go:248). `admissionBody`는 `/v1/connect/`와 OAuth 등록·토큰·`/.well-known/oauth-*`에서만 칸을 더한다.
   - authorize(D204)와 revoke는 목록 밖이라 그대로다.
   - `/v1/send`, `/v1/pull`, `/v1/agents`, `/mcp`, `/files/`, `/owner`, `/install/`은 단위 시험과 `TestStoppedStoreAnswersHTTP`가 바이트까지 본다.
   - 웹 앱은 `apiOf`가 있어 `api` 갈래로 간다. `writeJSON`도 `api.fail`로 description을 버린다.
   - 상태 코드와 헤더는 바뀐 자리가 없다. 화면 거절 둘(401, 409)도 `fail`이 주던 값 그대로다.
4. **표준과 호환.**
   - `oauthNext["unavailable"]`은 ASCII이고 `"`와 `\`가 없다. 시험이 `%x20-7E`에서 `"`와 `\`를 뺀 범위를 본다. RFC 6749 5.2 안이다.
   - `adapters/src/core.ts`의 `relayHttpError`는 모르는 칸을 무시하고, 알려진 코드의 글만 제어·서식 문자를 걸러 붙인다. 0.1.11 이하 앱은 코드만 본다.
   - `agent_rate`와 `service_capacity`는 `failureOf`가 먼저 돌려줘 글이 붙지 않는다. 429 `rate_limited`와 `capacity`도 `failure("rate_limited")`로 가서 붙지 않는다. 그래서 겹치지 않는다. 예외는 발견 2의 unconfirmed 길이다.
5. **Redis 시험.**
   - 논리 DB 15(시험 URL이 15면 14)를 `FLUSHDB`로 정말 비운다. 새 `Service`와 `httptest` 서버를 같은 Postgres와 폴더 위에 띄운다.
   - 다른 시험은 `TEST_REDIS_URL`의 DB 0만 쓴다(cmd/relay 포함). DB 15를 쓰는 시험은 이것 하나다.
   - 결과를 통째로 단언한다. 지워진 ID 셋은 파일 없음과 `file_not_found`로 본다. 폴더 이름 목록 전체도 비교한다. 남의 파일 둘은 내용까지 비교한다. 새 파일은 이름, 목록, 바이트를 본다.
   - 폴더 순서 비교는 파일 ID가 UUIDv7 16진수(remote_mcp.go:239)라 늘 "notes"보다 앞이다. 흔들리지 않는다.
   - 세 번 돌려 모두 통과했다. CI(verify_mvp.py)의 redis 이미지는 기본 16 DB라 15를 쓸 수 있다.
6. **표가 맞는가.**
   - 1c에서 다섯 줄을 코드와 시험으로 다시 읽었다: 입장 503 connect, OAuth 입장 503, 입장 429 capacity, rate_limited, 도중 unavailable. 모두 맞다.
   - "입장 본문 읽기 실패 → connectUnreadable" 줄은 틀렸다(발견 1).
   - 5b에서는 15번(Redis), 파일 바이트 변조, 짧은 업로드 뒤 남은 것 0, 쓴 주소 재사용, 만료 주소 뒤 새 주소를 읽었다. 단언은 결과를 통째로 본다.
7. **바꾼 기존 시험.**
   - `device_test.go`와 `store_stopped_integration_test.go`는 거절 글이 붙어 바뀐 기대 값뿐이다. 허락된 범위다.
   - `files_integration_test.go`에서 지운 `clear(st.Messages)`와 install inbox 비우기는 진짜 `knowslink_receive`와 `knowslink_ack`로 바뀌었다. 알림이 사라진 뒤에도 파일이 남는다는 지키던 것은 그대로다. 실제 ack 길과 알림이 다시 오지 않는지도 더 본다.
   - `second upload`은 같은 크기의 다른 바이트와 `file_link_invalid`까지 보게 조여졌다. 느슨해진 곳은 없다.
8. **화면.**
   - 빌드한 하네스를 iframe 폭 390과 1440으로, 한국어와 영어로 그렸다.
   - 네 경우 모두 문서 폭이 창 폭과 같아 가로로 넘치지 않는다.
   - `temporarily_unavailable, unavailable` 줄에서 두 코드는 같은 높이에 있다. 앞 코드 오른쪽 끝(201)이 뒤 코드 왼쪽(208)보다 왼쪽이라 겹치지 않는다. 줄 끝(301)은 목록 폭(390일 때 374, 1440일 때 620) 안이다.
   - 영어는 "If the connection is blocked" 아래 번역된 글로 나온다.
   - 스크린숏:
     - `D:/workspace/KnowsLink/.devtools/review-score-boost-021-dev/guide-ko-390.png`
     - `D:/workspace/KnowsLink/.devtools/review-score-boost-021-dev/guide-ko-1440.png`
     - `D:/workspace/KnowsLink/.devtools/review-score-boost-021-dev/guide-en-390.png`
     - `D:/workspace/KnowsLink/.devtools/review-score-boost-021-dev/guide-en-1440.png`

## 정리할 것

- 만든 폴더: `D:/workspace/KnowsLink/.devtools/review-score-boost-021-dev/`. 웹 사본, dist, chrome 프로필 셋, up.sql이 있다. `web/node_modules`는 메인 체크아웃 `web/node_modules`로 가는 junction이니, 폴더를 지우기 전에 junction부터 지운다. 지우지 않았다.
- 컨테이너 `kl-review-021-pg`와 `kl-review-021-redis`는 이름으로 지웠다. `-v` 없이 지워서 postgres 익명 볼륨이 남았을 수 있다. 시각으로 본 후보는 `7598dbaf6a3e…`(04:45:27Z)와 `d5bd3b1a7cda…`(04:55:21Z)다. 다른 세션의 것과 가려지지 않아 지우지 않았다.
- 확인하지 않은 것: 전체 `go test -tags integration ./internal/relay`, `web` `npm test`, 구현자가 한 망가뜨림의 재현.
