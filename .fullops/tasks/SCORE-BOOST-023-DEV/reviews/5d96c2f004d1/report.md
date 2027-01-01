# SCORE-BOOST-023-DEV 리뷰 보고

- base: e9dec3a44853a30c9660b1ce7ec8c19da51809c4
- head: 5d96c2f004d10017eb996fcc146adfd2c09b2eab
- snapshot: D:/workspace/.fullops-review-3e31b751

## 요약

코드 6개와 설계 문서 1줄을 읽었다. 증거 2개(dev.r0.md, qa/report.md)는 정책대로 건너뛰었다. 단위 시험만 돌렸고 도커는 쓰지 않았다. 리뷰 사본 `D:/workspace/KnowsLink/.devtools/review-score-boost-023-dev/src`(git archive로 만든 go.mod·internal·cmd)에서 Go 시험을 돌렸다. 연결 자리의 동작과 바이트 보존은 맞다. 다만 고친 호출 자리를 고정하는 시험이 없다.

## 발견 사항

1. medium `internal/relay/capacity.go:326`: 326행만 `respond`로 되돌려도 relay 단위 시험이 모두 통과한다. 새 시험은 `bodyUnread`를 직접 부를 뿐이다. `s.Handler()`로 8 KB를 넘는 `/v1/connect/start` 요청을 보내는 줄 하나가 필요하다.
2. low `adapters/src/core.ts:125`: `utcTime`이 분 아래를 버려 "Wait until the time shown"의 시각이 실제보다 최대 59초 이르다. 입장 429 `capacity`에는 "a few minutes" 글 옆에 1초 뒤 시각이 붙는다.
3. low `adapters/src/core.ts:132`: 문자 종류만 맞으면 `retry_at=1`도 `(1 UTC)`로 보인다. 주입 위험은 없다.
4. low `module-design.md:153`: "붙인다 `retry_at`" 사이에 마침표가 빠졌다.

## 결론

accept(high 0). 1번은 병합 전이나 곧 이어질 후속에서 시험 한 줄로 메울 수 있다. 2·3번은 후속에서 정한다.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다. 작은 변경이라 짧게 본다. 같은 PC에서 전체 시험이 돌고 있으니 도커는 쓰지 말고 단위 시험만 돌린다. 산출물은 `D:/workspace/KnowsLink/.devtools/review-score-boost-023-dev/`에만 두고, 지울 것은 경로만 적는다.

1. `bodyUnread`가 `/v1/connect/*`가 아닌 모든 주소에서 앞의 `respond(w, nil, readErr)`와 상태 코드, 헤더, 본문이 같은가. 웹 앱(`apiOf`)과 폼 POST도 본다.
2. `relayDetail`을 부르는 모든 자리에서 시각이 한 번만 보이고, 확인하지 않은 서버 값이 화면에 나가지 않는가. 시각이 없거나 꼴이 틀리면 앞과 같은 글인가.
3. 서버 글("After the time shown" 등)과 붙은 시각이 함께 읽어 뜻이 통하는가. 시각이 글과 상관없는 코드(`capacity` 등 `retry_at`이 있는 답)에도 붙는다면 혼란스럽지 않은가.
4. 새 시험이 고치기 전 코드에서 정말 실패하는가. 바뀐 기존 기대 값이 없는가.

### 답

1. 같다. `bodyUnread`와 `respond` 둘 다 `writeJSON(w, statusFor(err), …)`라 상태와 헤더가 같다. 본문은 `admissionBody`만 다르다. `readErr`는 `invalid_json`이나 `invalid_schema`뿐이다(capacity.go:223, web_api.go:54·66, protocol.go:65). `/v1/connect/`가 아니면 `oauthNext` 길만 남는데 `oauthNext`에는 이 두 코드가 없다. 그러니 OAuth register·token·well-known에서도 바이트가 같다. 웹 앱(`apiOf`)은 `writeJSON`이 `api.fail(status, error)`로 넘겨 `error_description`을 버리고, 그 주소(webAPIPath, 거절되면 접두사가 남은 주소)는 `/v1/connect/`가 아니다. 폼 POST도 전과 같은 JSON이다. 시험(connect_refusal_test.go:227)은 10개 주소에서 바이트를 비교한다.
2. 부르는 자리는 `reasons.ts:99`(unconfirmed, unexpected)와 `connect.ts:172`(CLI) 둘이다. unconfirmed·unexpected 글에는 `<time>`이 없다. `<time>`을 쓰는 rate_limited·agent_rate 길은 `relayDetail`을 붙이지 않는다. 그래서 시각은 한 번만 보인다. 시각은 `relayHttpError`의 `/^[0-9TZ:.-]+$/`를 지난 값뿐이다. 시각이 없거나 그 검사에 걸리면 전과 같은 `[code] 글`이다(node로 옛/새 비교). 다만 꼴이 틀려도 문자 종류가 맞으면 보인다(발견 3).
3. `rate_limited`·`agent_rate`는 "the time shown"과 맞는다. 단, 분 버림으로 시각이 이르다(발견 2). `capacity`(입장 429, retry_at 1초 뒤)에서는 "몇 분 뒤 다시" 옆에 곧 올 시각이 붙는다. 틀린 말은 아니지만 어색하다. CLI만 그렇고, reasons.ts에서는 lost일 때(unconfirmed)만 그렇다.
4. Go: `bodyUnread` 본문을 `respond`로 바꾸면 `connect_refusal_test.go:205`가 실패한다. 그러나 호출 자리(326행)만 되돌리면 통과한다(발견 1). TS: 옛 `relayDetail`은 시각 없이 `[rate_limited] 글`을 돌려주므로 `endsWith(tail)`이 실패한다. 바뀐 기존 기대 값은 없다. 시험에서 지워진 줄은 루프 목록을 늘린 한 줄뿐이다.

지울 것: `D:/workspace/KnowsLink/.devtools/review-score-boost-023-dev/` (리뷰 사본, 326행이 되돌려진 상태)
