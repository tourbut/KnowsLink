# SCORE-BOOST-006-DEV 리뷰 보고

- base: 809855dca4adb09728baf82a2511bf14b85aa1e7
- head: 653073f458955110a546cf11fa355f75fea0f91d
- snapshot: D:/workspace/.fullops-review-39fb8846
- reviewer: term_3711ff37-8067-462f-b259-745725d10034(구현 세션과 다름)

## 요약

`boundedHTTP`의 입장 transaction이 실패하면 전에는 언제나 `respond(w, nil, err)` JSON을 썼다. 이제 `admissionFailed`가 웹 앱(`apiOf`)과 사람 화면이 아닌 주소는 전과 같은 `respond`, `POST /auth/google`은 `googleStartFailed`, 그 밖의 사람 화면은 `refused(statusFor(err), storeStopped)`로 답한다. 코드·라우트 표·어댑터 호출을 직접 보았고 `go vet -tags integration ./internal/relay/`, `go test ./internal/relay/`를 snapshot에서 돌려 통과했다. 통합 시험은 DB가 필요해 다시 돌리지 않고 qa/report.md의 PASS(전체 191s)를 근거로 삼았다.

## 발견 사항

- low `capacity.go:349-352`: `GET /remote/oauth/authorize`는 브라우저가 여는 사람 화면인데 JSON으로 남았다. 과제 기준(애매하면 그대로)에 맞고 보고서에 적혀 있다. 후속 과제로 정한다.
- low `store_stopped_integration_test.go:24-30`: `/terms`, `/lang/{code}`, connection·remote 없는 `POST /auth/google` 갈래는 시험에 없다. 같은 조건식을 지나 동작은 맞다.

high·medium은 없다.

## 결론

accept. 기계 주소의 답은 그대로고, 사람 화면은 같은 상태 값으로 까닭과 다음 할 일을 보인다.

## lead가 꼭 보라고 한 것

1. **기계 답 변화 없음.** 라우트 표 전체를 뽑아 견줬다. 새 화면이 되는 주소는 `webAPIPath`(`/`, `/lang/`, `/auth/*`(callback 제외), `/home*`, `/connect/`, `/remote/consent/`)에 `/auth/google/callback`, `/privacy`, `/terms`를 더한 것뿐이고 모두 사람이 브라우저로 여는 화면이다. `/v1/*`, `/files/*`(root mux에서 bounded 밖), `/mcp`, `/.well-known/*`, `/remote/oauth/*`, `/owner*`, `/install/*`, 없는 주소는 첫 갈래로 `respond`를 그대로 부른다. `/web/api/*`는 `webAPI`가 bounded 앞에서 접두를 떼므로 경로가 `/home`이어도 `api=true`로 첫 갈래에 들어가 전과 같은 본문이다(시험이 바이트로 단언). `adapters/src`, `mcp`, `claude-channel`, `orca-plugin`에서 사람 화면 주소를 부르는 곳은 없다(grep).
2. **드러냄 없음.** `refused`는 고정 글 `storeStopped`만 그리고 `err` 내용은 쓰지 않는다. 입장 전이라 세션을 읽지 않으므로 로그인 여부·계정·연결 존재가 화면에 드러나지 않는다. `googleStartFailed`의 원격 갈래는 폼의 `remote` 값을 그대로 링크에 넣지만 존재 확인 없이 되돌려 줄 뿐이고, 같은 값이 전부터 `googleStart`의 503 갈래에서도 그렇게 그려졌다(새 노출 아님, html/template 이스케이프).
3. **"바뀐 것은 없습니다".** 입장 transaction은 요청 예산과 `enterHTTP` 기록만 바꾸고, 실패하면 handler(`next`)가 아예 돌지 않는다. `store.go`의 commit이 애매하게 끝난 경우(`abandon`)에도 남을 수 있는 것은 입장 기록·예산뿐이고 사람이 한 요청 자체는 실행되지 않았으므로 글은 맞다. 입장 기록은 30초 만료와 `orphans`로 회수된다.
4. **상태 값.** `refused`와 `googleStartFailed` 모두 `statusFor(err)`를 그대로 쓴다. 입장 오류는 대부분 `unavailable`/`abnormal_clock`(503)이다. Redis 오류 등 다른 값이 나와도 화면 글 "서버가 응답하지 못해 … 처리하지 못했습니다"는 여전히 맞고, `googleStartFailed`는 503이 아니면 일반 글("로그인을 시작하지 못했습니다. 바뀐 것은 없습니다")로 간다.
5. **googleStartFailed 안전성.** 폼이 아닌 본문이나 깨진 폼이면 boundedHTTP가 `r.Form=nil`, 본문을 메모리 바이트로 되돌려 두므로 `FormValue`는 한도 안의 바이트를 다시 읽고 실패를 무시해 ""를 돌려준다. `s.Google`을 쓰지 않으므로 Google 미설정이어도 nil 참조가 없다. `signedOut=false`이고 오류는 `invalid_auth`·`remote_*`가 아니므로 그 갈래로 가지 않는다.
6. **기존 시험.** 기대 값이 바뀐 곳은 없다. `connect_refusal_integration_test.go`는 주석 한 줄만 고쳤고 앞 리뷰의 low와 맞다. 새 시험은 `pool.Close()`로 `Pool.Begin`이 실패하게 해 저장소를 정말 멈추고 실제 `s.Handler()`를 쓴다. 기계 주소 기대 본문은 `respond(fault("unavailable"))`로 만들어 비교하므로 바뀌면 실패한다.
7. **글 일치.** KO `storeStopped`, `enMember`의 EN, `dict.json`의 줄이 글자 그대로 같다. D10 module-design.md의 W-05(SCORE-BOOST-006) 줄도 코드와 맞다.
