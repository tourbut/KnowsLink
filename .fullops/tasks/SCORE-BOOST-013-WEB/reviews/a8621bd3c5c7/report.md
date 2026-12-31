# SCORE-BOOST-013-WEB 리뷰 보고

- base: 16cb5068a7505cc0fd0277cfdd97f58209e05aa9
- head: a8621bd3c5c762956d8e3a116239605249ba7f89
- snapshot: D:/workspace/.fullops-review-d6e380f1

## 요약

ask 규칙 안내를 `mcp__knowslink__…`에서 `mcp__*__…`로 바꾼 글 변경 8파일을 문서(Context7 `/websites/code_claude`)와 실측 기록(`D:/workspace/KnowsLink/.devtools/score-boost-013-web/ask/`)으로 견줬다. 문법은 문서가 ask에 허용하고, 실측 네 경우도 보고서 표와 같다. 옛 꼴은 남지 않았다. `go test ./internal/relay -run 'Dictionary|I18n|Landing'` 통과, `dict.json` 구문 정상.

## 발견 사항

1. low, README.md:50(README.en.md:48 같음): ask 규칙 glob이 들어온 최소 판을 문서에서 찾지 못했다(changelog 2.1.166은 deny glob만). 옛 판이 이 꼴을 무시하면 조용히 묻지 않는다. 실측은 2.1.358만. 막지 않고 후속으로 최소 판 실측 뒤 README에 판 한 마디를 더할지 본다.

## 결론

accept. high 0.

## lead가 꼭 보라고 한 것

1. 된다. permissions 문서 "Tool name wildcards": "Deny and ask rules also accept glob patterns in the tool-name position. The pattern must match the full tool name". 서버 자리 glob 금지는 allow 문단("Allow rules accept tool-name globs only after a literal `mcp__<server>__` prefix … unanchored allow glob … is skipped")에만 있다. 잘못 읽지 않았다. 실측 로그도 맞다: glob-connector는 `mcp__claude_ai_KnowsLink_Work__knowslink_send`, glob-cli는 `mcp__knowslink__knowslink_send`가 host(허락 도구)에 닿은 뒤 보냈고, literal-connector·none-connector는 host 없이 바로 보냈다(2.1.358, `--allowedTools`로 send 항상 허용인 상태).
2. 발견 1. 최소 판은 문서로 확정하지 못했다. 시작 경고는 deny의 모르는 이름에만 적혀 있어 ask의 잘못된 꼴은 조용할 수 있다. 화면에는 넣지 말고 README에만 판을 더하는 것이 맞다고 본다.
3. 문서상 된다. `/permissions`는 "add or remove rules" 대화 창이고 allow·ask·deny가 한 규칙 문법을 쓴다(settings-reference). 실화면은 보지 않았다(보고서도 못 봤다고 적음).
4. 해 없다. 다른 서버의 `knowslink_send`·`knowslink_file_send` 이름 도구도 묻게 될 뿐이고, ask glob은 deny와 달리 도구를 맥락에서 빼지 않는다(prompt-caching 문서 "all allow and ask rules, don't change which tools Claude sees").
5. 같다. 10자리(mcp-guide.jsx, landing_pages.go, i18n_en_member.go 2, dict.json 2, README 2, hosts.md, operations.md) 모두 `mcp__*__knowslink_send`·`mcp__*__knowslink_file_send`. `mcp__knowslink__` 잔여 0(.fullops 제외). 기존 `routine_integration_test.go:192`가 이미 같은 glob을 기대하고 있어 안내가 하나로 맞춰졌다. 한·영 뜻 같음(README "서버 이름 자리라 … `mcp__claude_ai_<이름>__…`까지" ↔ "The `*` stands for the server name …"). README 표 `knowslink_file_receive`: "파일과 파일 이름은" ↔ "the file and its name" 맞음.
6. 그대로다. `*_test.*`, `mcp/`, `remote_tools.go` 변경 없음. FIRST_ASK·도구 정의 손대지 않음.
