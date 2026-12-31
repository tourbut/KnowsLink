# SCORE-BOOST-009-DEV 리뷰 보고

- base: 87f6d1d41f223001a2c8268440ea8457d2e363f4
- head: ced873f2e57254484d87de0efc11daab860cbf95
- snapshot: D:/workspace/.fullops-review-0030591f
- 리뷰어 세션: 5dd592f2-2655-4a07-aa62-7e7804a9609f (구현자 af1b209c…와 다름)

## 요약

`merge_base`(87f6d1d4)와 head 사이 커밋 4개를 버그·보안·준수 세 관점으로 읽었다. 적용 기준: 지시서 `dev.r0.md`, 결정 `.fullops/local/to-dev-d204.md`(D204), 의도 문서 S2·S5, `.fullops/guide/rules/common/`, `targets.json`의 문서 규칙. 코드 파일 4개와 문서 2개는 직접 읽었고, `dev.r0.md`(이름만 바뀜)와 `qa/report.md`는 preset대로 skipped로 두되 검증 기록 대조를 위해 내용은 읽었다.

lint 증거: `lint.json`은 head `cdeee975`에서 product-lint·product-test 모두 passed다. 그 뒤 커밋 `ced873f2`는 인박스를 `tasks/.../dev.r0.md`로 옮긴 이름 바꿈뿐(내용 변경 0줄)이라 증거가 head를 덮는다. lint와 시험은 다시 돌리지 않았다.

## lead가 짚은 다섯 점

1. D204 조건: 바뀐 기존 단언은 `connect_refusal_test.go:58`(옛 51)과 `connect_refusal_integration_test.go:31` 두 줄뿐이다. 단위 시험은 `TrimSpace(body) !=` 전체 비교, 통합 시험의 `expect`는 포함 비교지만 기대 값이 `{`부터 `}`까지 답 전체다. 두 곳 모두 400과 `invalid_request`를 계속 본다. 나머지 추가는 새 단언(ASCII 검사, 까닭별 헤더 동일)뿐이다.
2. 까닭이 새는 길: `authorizeRefused`의 JSON 갈래는 까닭과 무관하게 같은 `writeJSON(400, …)` 한 줄이라 글·상태가 같고, 새 단언이 네 까닭의 헤더가 같음을 고정한다. `apiOf`는 `apiWriter`일 때만 바꾸므로 authorize 주소에서는 본문이 그대로 나가고, 통합 시험이 실제 mux로 이를 확인한다. `capacity.go`의 앞단(요청 제한 429, 동시 처리 429+`Retry-After: 1`, `admissionFailed`의 503)은 이 diff가 건드리지 않았고 답도 그대로다. 이 앞단은 네 까닭과 다른 층이며 원래부터 상태로 구별된다(이번 변경과 무관, finding 아님).
3. 글의 참·안전: 네 까닭 모두에 "10분 뒤 다시, 안 되면 앱을 올리고 지운 뒤 다시 추가"가 참이다. capacity 까닭은 시도가 `codeTTL`(10분) 뒤 쓸려 나가므로 10분이 맞고, 브라우저 화면의 capacity 안내와도 같다. 저장소·내부 주소·원래 오류 글·계정 존재는 없다. 글자는 모두 %x20-7E이고 `"`·`\`가 없어 RFC 6749 error_description 규칙을 지킨다. 시험의 검사식(`r < ' ' || r > '~' || '"' || '\\'`)이 그 규칙과 같다.
4. S5: `wire`가 exp를 초 단위로 버리고 서버가 `exp.After(now+envelopeTTL)`로 보므로 여유가 `1-frac(t0)`초라는 설명이 코드와 맞다. `peerEnvelopeTTL+time.Minute`로 바꿔 422 기대는 그대로다. "한도를 1초 넘은 것도 거절한다"는 경계는 `test_messages_test.go:52`가 고정 `now`로 `st.ingest`에 `now+peerEnvelopeTTL+1s`를 넣어 거절을 보므로 계속 고정되어 있다.
5. 의도 문서: `title`과 `summary` 두 값에 따옴표만 더했다. 글은 같다.

## 발견 사항

없음. 모듈 설계 표의 새 행은 실제 함수명(`authorizeRefused`, `authorizeNext`)과 시험명(`TestAuthorizeRefusalByClient`, `TestConnectRefusalRecoveryHTTP`)이 코드와 맞는다. QA 보고의 줄 번호(51→58)와 서술도 diff와 맞는다. 다른 시험의 authorize JSON 단언(`remote_integration_test.go:108`은 상태·Location만, `remote_scope_integration_test.go`는 303)은 이 변경에 깨지지 않는다.

## 결론

accept. critical·high·medium·low 모두 0건. 예외 없음.
