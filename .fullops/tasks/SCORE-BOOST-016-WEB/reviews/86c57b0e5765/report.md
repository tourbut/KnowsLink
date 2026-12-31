# SCORE-BOOST-016-WEB 리뷰 보고

- base: c0b57e428e9224a3f4f55e5068814c046a8365b0
- head: 86c57b0e5765a14d2461eb4587e88dadcb1cbcd9
- snapshot: D:/workspace/.fullops-review-1b6448c3

## 요약

ask 규칙 안내 8곳(mcp-guide.jsx, landing_pages.go, i18n_en_member.go 두 줄, dict.json 두 줄, README 둘, docs/hosts.md, docs/operations.md)에 "옛 판은 이 규칙을 몰라 묻지 않고 보낼 수 있으니 가도 괜찮은 글로 한 번 확인한다"는 한 문장(긴 글은 괄호)을 더했다. 문구만 바뀌었고 시험·도구 정의·어댑터는 바뀌지 않았다.
직접 확인: jsx의 `<T k>` 키와 landing 한국어 문단이 dict.json `en`과 i18n_en_member.go에 글자 그대로 있다(node로 대조). `go test ./internal/relay -run 'TestWebDictionary|TestTranslationCovers|TestEnglishScreensHaveNoKorean|TestLandingConfiguredLoginAndPublicContent' -count=1` → ok. 전체 시험·도커·화면 촬영은 lead 지시대로 돌리지 않았다.

## 발견 사항

1. low — 확인 글을 누구에게 보낼지 적지 않았다. 규칙이 듣지 않으면 친구에게 바로 간다. "내 다른 에이전트에게"를 더하면 더 안전하지만 막을 일은 아니다.
2. low — 화면 영어가 규칙 둘을 "this rule … adding it"으로 단수로 받는다(README.en은 these/them). 뜻은 통한다.

high·medium 없음.

## 결론

accept. 요청한 뜻이 8곳 모두 같은 뜻으로 들어갔고 번역 표와 web 사전이 맞는다.

## lead가 꼭 보라고 한 것

1. 8곳 모두 같은 뜻이고 한·영이 같다. 013(49def6e9)이 고친 파일 8개를 모두 덮었다. README의 013 변경 중 다른 한 줄은 `knowslink_file_receive` 표 칸이라 이 과제와 무관하다. `routine_integration_test.go:192`는 `mcp__*__knowslink_send` 부분 문자열만 보므로 그대로 통한다.
2. "그러면 auto 모드에서도 보내기 전마다 묻습니다."는 남았지만 바로 뒤 문장이 옛 판 예외를 단다. 언제나 묻는다고만 읽히는 자리는 없다(grep으로 '보내기 전마다 묻습니다'·'asks before every send' 6곳 모두 새 문장이 뒤따름).
3. 안전하다. "묻지 않고 보낼 수 있으니 … 가도 괜찮은 글"이라 규칙이 듣지 않으면 글이 바로 간다는 것이 읽힌다. 받는 상대를 적지 않은 점만 발견 1. 판 번호는 적지 않았다.
4. 그대로다. 규칙 꼴 `mcp__*__knowslink_send`/`_file_send` 유지, 바뀐 파일에 FIRST_ASK·도구 정의·어댑터·`*_test.go` 없음, 시험 기대 값과 제한 시간 변경 없음.
