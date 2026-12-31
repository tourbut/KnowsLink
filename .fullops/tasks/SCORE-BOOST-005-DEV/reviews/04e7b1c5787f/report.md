# SCORE-BOOST-005-DEV 리뷰 보고

- base: d79a190f55c465a9ba075bb4359a58ac3c91e0d2
- head: 04e7b1c5787f97990ef86e6402a8cbd7c588f265
- snapshot: D:/workspace/.fullops-review-d9b79c99

## 요약

`googleStart`의 실패를 `googleStartFailed`로 모아 까닭별로 나눴다. 원격 거절(`remote_expired`/`remote_account`)은 전처럼 `consentRefused`, 재확인 세션이 끝남(`signedOut`), 쓸 수 없는 기기 연결(`invalid_auth` 한 글), 503(기기 연결이면 `connectUnavailable`, 원격이면 동의 화면 링크), 그 밖으로 나뉜다. 상태 값은 모두 `statusFor`(원격은 401) 그대로다. 86·90·190줄 글도 까닭과 다음 할 일을 갖췄다. `TestNonConnectRefusalHasNoConnectAdvice`는 실제 `/v1/send`·`/v1/agents` 핸들러를 지나는 통합 시험으로 옮겨 상태 값 단언까지 더했다. 스냅숏에서 `go test ./internal/relay/ -run 'TestGoogle|TestConnect'` 통과, `go vet -tags integration ./internal/relay/` 통과를 직접 확인했다. 통합 시험 전체는 다시 돌리지 않았다(qa 보고의 통과 기록을 썼다).

## 발견 사항

- medium (범위 밖, 기존 동작): 저장소가 정말 멈추면 `boundedHTTP` 입장 transaction이 먼저 실패해 `respond`가 JSON `{"error":"unavailable"}`(503)를 쓴다. 새 503 글은 입장은 지나고 `googleStart`의 transaction만 실패할 때만 나온다. 퇴행은 아니고 과제의 완료 기준은 채운다. 후속으로 `capacity.go` err 갈래에서 브라우저 폼 요청에 `refused` 화면을 그리는 과제를 권한다.
- low: `connect_refusal_integration_test.go:49` 주석이 '스윕 전에 시작이 판단한다'고 하지만, 같은 transaction의 `sweepConnections`가 먼저 `expired`로 바꾼다. 결과는 같아 단언은 맞다.

## 결론

accept (high 0, medium 1 후속, low 1).

## lead가 꼭 보라고 한 것

1. 새로 드러내는 것 없음. 기한 지남·이미 씀(`State`가 requested/prepared 아님)·없음·남의 연결(`c.Owner` 불일치)은 모두 같은 `fault("invalid_auth")`로 같은 갈래, 같은 글, 401이다. 통합 시험이 본문 글자까지 같음을 단언한다. 원격과 함께 온 연결: 연결이 무효면 앞의 같은 글, 내 유효 연결+원격이면 `remote_expired`(consentRefused) 또는 `invalid_auth`. 내 유효 연결만 다르게 답하는데 이는 전에도 같았고 남의 정보가 아니다. `signedOut`은 `/auth/reauth` 경로에서 자기 쿠키의 세션이 없거나 Google 로그인이 아닐 때만 켜지고, 연결 검사보다 앞이라 연결에 관해 아무것도 알려 주지 않는다. 상태 값도 401 그대로다.
2. 같다. 전: 원격 둘은 401 `consentRefused`, 나머지 `statusFor(err)`. 후: 원격 둘 401, 나머지 모두 `statusFor(err)`(signedOut·invalid_auth 401, 503, 기본 422 등). 파싱 실패 422, 설정 없음 503도 그대로다.
3. 틀린 까닭 없음. 재확인이 아닌 `invalid_auth`는 `connection` 값이 있을 때만 나온다(연결 검사, 또는 연결과 원격을 함께 보냄). `transaction`은 operation을 한 번만 부르므로 `signedOut`이 이전 시도에서 남지 않는다. `googleStopped(&googleAttempt{Remote: remote})`는 `Back`이 비어 재확인 갈래를 타지 않고, remote가 비면 `googleFailure`, 있으면 `/remote/consent/<remote>` 링크다. 이상한 값도 html/template가 속성을 이스케이프하고 같은 출처 경로일 뿐이며 `consentRefused`가 전부터 같은 방식을 쓴다.
4. 맞다. `POST /auth/google`은 `boundedHTTP` 안의 mux에 있고, 입장 transaction의 `st.hit`이 실패하면 `/v1/`가 아닌 요청은 `refused(w, "요청 제한", refusal{429, limited(retry)})` HTML 화면("요청이 많습니다. HH:MM 이후 다시 시도하세요.", EN "Too many requests. Try again after %v.")을 받는다. `googleStart`의 `memberHit`은 세션만 읽고 한도를 쓰지 않는다. 웹 앱 JSON 요청(`apiOf`)은 같은 `refused`를 JSON 모드로 받는다. 작은 흠: 이 화면의 돌아가기는 `/home`이라 로그인 전 사람에게는 맞지 않을 수 있다(기존 동작).
5. 대부분 오지 않는다. 위 medium 발견 사항. 저장소가 멈추면 입장 transaction이 먼저 `unavailable`로 끝나 JSON만 나온다. 슬롯 대기 시간 초과처럼 입장 뒤에만 실패할 때 새 글이 나온다.
6. 느슨해진 곳 없음. 지운 단위 시험은 통합으로 옮겨 단언(`len(v)==1`, `error`==code)을 지키고 `w.Code == statusFor` 단언을 더했다. 다만 이제 `-tags integration`에서만 돈다(ANTI-005 경고의 까닭). 새 단위 시험은 갈래마다 상태·KO·EN 문구를 단언하므로 갈래를 지우거나 합치면 실패하고, '요청 한도' 문구가 다시 들어와도 실패한다. 통합 시험은 세 경우의 글을 가르면 실패한다.
7. 맞다. 새 KO 다섯 줄은 `i18n_en_member.go`와 `dict.json`에 같은 EN으로 있고, 지운 세 키(옛 시작 실패 둘, 마침표로 끝나던 설정 없음 글)는 코드·시험·웹 어디에도 남지 않았다(grep 확인). 단위 시험의 EN 단언이 번역 누락을 잡는다.
