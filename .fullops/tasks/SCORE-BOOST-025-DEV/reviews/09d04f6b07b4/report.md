# SCORE-BOOST-025-DEV 리뷰 보고

- base: 7f646d61919681785b0503c1cf49cb94055303ca
- head: 09d04f6b07b4ccabe97bce7fe4c28726fb3434df
- snapshot: D:/workspace/.fullops-review-5cdad612

## 요약

- 기준 커밋: merge_base 7f646d61..head 09d04f6b(제품 변경은 c8e0b58b·22ae6569·9aa07efd·55816940, 나머지는 문서·완료 기록).
- 적용 규칙: `.fullops/guide/rules/common/`(security 포함), `targets.json` 경로별 규칙(문서·`dict.json`), 지시서 `dev.r0.md`의 승인 범위·D204·D217·RFC 6749 5.2 ASCII 조건.
- 예외: `dev.r0.md`, `qa/report.md`는 preset skipped. 다만 lead 요청 6번 때문에 `qa/report.md`의 1c 표는 읽고 대조했다.
- 검증 근거: snapshot의 코드를 직접 읽었다(`capacity.go` 입장 경로 200–410행, `remote_auth.go` `oauthNext`·`oauthRefused`·`remoteAuthorize`·`authorizeRefused`, register·token의 거절 자리 전부). lint 증거는 `lint.json`(head c77cd9dd, product-lint passed). c77cd9dd..09d04f6b는 인박스 파일 이동뿐이라 lint 증거가 head를 덮는다. 시험은 다시 돌리지 않았다.

## 발견 사항

- low [준수] `internal/relay/capacity.go:329-330` `bodyUnread` 주석이 낡았다(이제 OAuth 로그인 주소도 설명을 얻는다). 동작 영향 없음.
- low [nit] `qa/report.md` "커밋은 둘이다"가 gofmt 커밋(9aa07efd)을 빼먹었다.
- critical·high·medium 없음.

## 결론

accept. low 둘은 병합을 막지 않는다. 처분: `PLANS.md` 후속(다음 relay 변경 때 주석 한 줄 수정)으로 둔다.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다. 코드와 시험을 읽어 판단한다. lead가 같은 SHA에서 전체 시험(verify-mvp)을 돌리므로 도커나 전체 시험은 돌리지 않는다. 꼭 돌려 봐야 아는 것은 `go test ./internal/relay -run <이름>` 하나씩만 리뷰 사본 밖 복사본에서 돌린다. 산출물은 `D:/workspace/KnowsLink/.devtools/review-score-boost-025-dev/`에만 둔다. 비밀값과 `.env`는 읽지 않고, `mabu-*`는 건드리지 않는다.

주인과 쿠어가 정한 것(발견으로 세지 않는다): 앱용 로그인 주소의 503과 422에 `error_description`을 더하고 그에 맞춰 기존 시험 세 곳을 바꾸기(D217, 주인). 429를 JSON으로 주기와 `rate_limited`에 `Retry-After`가 새로 붙기(쿠어).

답:

1. 같다. `authorizeRefused`는 Accept에 text/html이 없으면 까닭과 상관없이 `400`, `{"error":"invalid_request","error_description":authorizeNext}` 한 줄을 쓰고 헤더를 더하지 않는다(`remote_auth.go` 595–598). `TestAuthorizeRefusalByClient`가 넷 모두 글자 그대로 견준다. 새 까닭 문장은 넷을 "may"로 나란히 말한다: invalid_schema(형식·resource·scope·S256, origin 미설정 포함)는 "request this server cannot accept", invalid_auth(등록 없음·만료·redirect_uri 불일치)는 "registration may be missing or expired"와 앞 구절, capacity(대기 시도 1000 초과)는 "busy", 처리기 transaction 실패(unavailable)는 "unable to answer". 넷 모두에 참이다.
2. 없다. 상태 429·503·422·400과 `error` 값은 그대로다. 바뀐 것은 허락된 것뿐이다: 로그인 앱의 429가 HTML 화면에서 JSON(`capacity`/`rate_limited`)으로, rate_limited에 HTTP 날짜 `Retry-After`가 붙음(쿠어), authorize 503과 OAuth 422에 `error_description`(D217). 새 글은 모두 고정 문자열이고 저장소 상태나 내부 이름(Postgres, transaction, 한도 숫자)을 드러내지 않는다. ASCII이고 따옴표·역빗금이 없다.
3. 그렇다. 글만 맞춘 두 줄(`connect_refusal_test.go` 61행, `connect_refusal_integration_test.go` 36행)과 D217 세 자리(214행 목록에서 authorize를 빼고 503 답 전체를 따로 견줌, 229행 목록에서 OAuth 주소의 기대값을 설명 붙은 전체 답으로, `store_stopped_integration_test.go` 끝 authorize 두 번)뿐이다. 모두 상태와 본문 전체를 글자 그대로 견주며 느슨해진 견줌은 없다.
4. 같다. `oauthApp`은 authorize를 Accept에 text/html이 있으면 빼고, revoke·`/v1/`·`/mcp`·`/files`는 넣지 않는다. 따라서 `rateRefused`·`capacityResponse`·`admissionBody`·`admissionFailed`의 갈래가 전과 같다(`/v1/` rate는 전처럼 `rateLimited`, 그 밖은 같은 `refused` 화면). `TestSignInAppReadsBusyAsJSON`이 text/html authorize·revoke·`/home`의 화면을, `TestSignInAppReadsStoppedAndUnreadAsJSON`이 브라우저 authorize 503 화면과 revoke 422 맨 JSON을 견준다.
5. 맞다. `invalid_json`은 입장의 `io.ReadAll(MaxBytesReader)` 실패(한도 초과, 또는 10초 읽기 기한·끊김)에서만 `fault("invalid_json")`이 되고(`capacity.go` 219–223), `bodyUnread`는 `next.ServeHTTP` 전에 끝나므로 토큰 주소에서도 처리기는 돌지 않는다. "too large or arrived incomplete, so it was not handled"가 참이다. capacity 답은 입장 안(큐 가득·cleaning 중복·clean 슬롯 반환)에서만, rate_limited는 `hit` 실패에서만 나가 모두 처리기 전이라 "was not handled"가 참이다. OAuth 처리기 자신은 `capacity`·`rate_limited`·`invalid_json`을 쓰지 않아(`oauthRefused` 호출은 invalid_client_metadata·invalid_redirect_uri·invalid_request·invalid_grant·temporarily_unavailable뿐) 새 `oauthNext` 항목이 처리기 답을 바꾸지 않는다. 웹 안내의 한국어·영어(`mcp-guide.jsx`, `dict.json`, `i18n_en_member.go`)도 같은 내용이다. `invalid_request` 줄은 토큰의 invalid_request(읽을 수 없는 요청)에도 "요청을 읽을 수 없었거나"로 참이다.
6. 근거가 틀린 칸은 찾지 못했다. register·token의 처리기 거절은 모두 `oauthRefused`를 지나 설명이 있다. 남긴 두 칸(브라우저 GET authorize 422, 8 KB 폼 422)의 까닭도 코드와 맞다. 더 남은 자리로는 OAuth 주소에 틀린 메서드로 온 요청의 ServeMux 405 평문이 있으나 실제 로그인 흐름의 앱이 닿지 않는 자리라 발견으로 세지 않았다. 표 밖 지적은 보고서의 커밋 수 nit 하나다.

원래 질문:

1. D204: authorize의 JSON 거절이 안쪽 까닭 넷(invalid_schema, invalid_auth, capacity, unavailable) 모두에 글, 상태, 헤더까지 같은가. 새 까닭 문장은 넷 모두에 참인가.
2. 상태 값과 `error` 값이 바뀐 자리가 하나라도 있는가. 새 글 가운데 저장소의 상태나 내부 이름을 드러내는 것이 있는가.
3. 바뀐 기존 시험이 허락된 세 곳과 글만 맞춘 두 줄뿐인가. 느슨해진 견줌이 있는가.
4. 브라우저(`text/html`)로 연 authorize, revoke, `/v1/`, `/mcp`, `/files`의 답이 전과 같은가.
5. 새 글(`oauthNext`, `authorizeNext`, 웹 안내의 한국어와 영어)이 실제 동작과 맞는가. 특히 `invalid_json`의 까닭과 "처리하지 않았다"는 말이 토큰 주소에서도 참인가.
6. 보고서의 1c 표에 근거가 틀리거나 빠진 칸이 있는가. 등록, 토큰, authorize, 기기 연결에 까닭이나 할 일이 없는 자리가 더 남았는가.
