# SAR-WEB-ASTRYX-API-001-DEV 리뷰 보고

- base: 268917b95b92e06b43d17585983f9d8cec86b15f
- head: e8773d9a51ea8d19fe1fde4882f70a63bd92a485
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-fcf7c09b

## 요약

`/web/api`는 접두어를 떼고 기존 `bounded` 스택(admission, CSP, stdlib `CrossOriginProtection`, 세션, 5분 재확인, 폼 핸들러)을 그대로 돌린다. 응답 writer만 JSON으로 바꾼다. 로직 복사는 없고 기존 HTML 경로는 `apiOf(w) == nil`이라 그대로다.

확인한 것:
- 열린 경로 허용 목록(`webAPIPath`)은 `/v1`, `/owner`, `/install`, `/mcp`, OAuth token·metadata, Google callback을 막는다. `..`·`%2F` 경로는 바깥 ServeMux가 먼저 정리·리다이렉트해 허용 목록을 우회하지 못한다.
- CSRF: 쓰기는 기존 `CrossOriginProtection`을 그대로 거친다. `application/json`만 받아 다른 출처 폼(urlencoded·multipart·text/plain)은 400이고 fetch는 preflight에 막힌다. 원격 동의·gate의 HMAC `csrf`도 그대로다.
- 세션 없음·만료는 `expired()`에서 401 `invalid_auth`다. 재확인은 `Reauth` view(422)와 `Reason`(403)으로 폼과 같은 상태 코드를 돌려준다. `Reason = e.Error()`의 출처(`createGrant`, `revokeGrant`, `setRoutine`, `removeRoutine`)는 모두 `fault` 코드라 내부 오류 문구가 새지 않는다.
- `data`로 나가는 view 값은 표시용 구조체(`humanAgent`, `humanGrant`, `routineView`, `ownAttempt`, `usage`, `agentResume`)다. 키·봉인 값·다른 회원 이메일 같은 비표시 비밀은 없다. 일회용 연결 토큰은 HTML과 같은 응답(키 교체 직후)에만 나간다.
- 응답은 `Cache-Control: no-store`, `nosniff`, JSON 객체 최상위라 XSSI 위험이 없다. 429의 `Retry-After` 헤더는 남는다.
- `go test ./internal/relay/ -run WebAPI` 통과(이 사본). `TestWebAPIPostgres`는 qa 보고의 격리 DB 실행 증거로 확인했고 다시 돌리지 않았다.

## 발견 사항

- low `internal/relay/web_api.go:48-53`: POST 본문 읽기·JSON 검사와 404를 `boundedHTTP` 바깥에서 한다. 그래서 이 거절들은 admission·요청 예산에 세지 않고 공통 보안 헤더도 붙지 않는다. 설계서 `예산` 행에 이 예외가 없다. 위험은 낮다(16 KiB 상한, JSON·nosniff). WIRE 과제에서 처리하기를 권한다.

high 0, medium 0.

## 결론

accept. 보안 규칙(세션·CSRF·재확인·동의 CSRF)은 새로 만들지 않고 재사용했고 지시서 완료 기준과 설계서 계약이 코드와 맞다. 지시서가 정한 Astryx 묶음 전체 보안 리뷰는 UI·WIRE 뒤에 남는다.
