# SCORE-BOOST-011-WEB 리뷰 보고

- base: 18e9b6562fc67b7fe38b7d43bb21e962d91dd3b5
- head: bb02f41dea93bcdd7b8318360e80afec9d249a5a
- snapshot: D:/workspace/.fullops-review-de586552

## 요약

보내기 전마다 묻게 하는 안내를 한·영 10자리(화면 `mcp-guide.jsx`, `landing_pages.go`, `i18n_en_member.go` 두 줄, `dict.json`, README 둘, `docs/hosts.md`, `docs/operations.md`)에서 "Claude Code에서는 두 도구를 ask 규칙으로 넣는다"로 바로잡았고, 009 리뷰의 low 둘(README의 "기본" 두 뜻, 신뢰 창 글이 폴더마다 다름)도 고쳤다. 바뀐 파일 9개를 모두 읽었다(증거 2개는 규칙대로 건너뜀).

## lead가 꼭 보라고 한 것

1. 사실 확인: Context7 `/websites/code_claude`로 다시 봤다. settings-reference `permissions.ask`는 acceptEdits·bypassPermissions에서도 묻고 dontAsk는 거부한다고, auto-mode-config는 ask 규칙이 분류기보다 먼저라고, commands `/permissions`는 allow·ask·deny 규칙을 넣고 빼는 창이라고 적는다. `.devtools/score-boost-011-web/ask/` 로그 5개도 보고서 표와 같다(auto+ask는 항상 허용이 있어도 host에 허락 요청 1회, ask 없으면 바로 보냄, dontAsk+ask는 거부). "그러면 auto 모드에서도 보내기 전마다 묻습니다"는 auto 모드에 한정한 말이라 지나치지 않다. 문서의 예외(PermissionRequest hook이나 mod가 allow)는 보고서에 남은 위험으로 적혀 있다.
2. 도구 이름: 안내 명령이 `claude mcp add --scope user --transport http knowslink …`라 `mcp__knowslink__knowslink_send`·`mcp__knowslink__knowslink_file_send`가 맞고, 실측 설정도 같은 이름으로 걸렸다. 다만 Claude 웹 커넥터로도 넣은 사람은 다른 이름이 함께 뜬다(발견 1, low).
3. 남은 자리: `git grep`으로 "항상 허용"·"always allow"·"보내기 전"·"auto mode"·"permissions.ask"를 `.fullops` 밖 전체에서 찾았다. 걸린 줄은 모두 새 안내를 담았고, adapters(도구 설명·플러그인 글)는 이 범위에서 바뀌지 않았으며 틀린 문장도 없다.
4. 한·영 뜻은 자리마다 같다. 앞 문장(항상 허용으로 두지 않기)은 다른 클라이언트용으로 남았고 새 문장은 "Claude Code에서는"으로 한정했다. 첫 메시지까지의 단계에는 할 일이 늘지 않았다(설정은 보조 글에만 있다).
5. FIRST_ASK와 adapters, 건드리지 않을 화면 파일은 바뀌지 않았다. `i18n_en_member.go`는 `git diff -w`로 보면 바뀐 줄이 두 줄뿐이고 나머지 네 줄은 줄 맞춤만 바뀌었다. 기존 시험 기대 값도 바뀌지 않았다.

## 발견 사항

1. low `web/src/mcp-guide.jsx:99`(같은 글의 서버 화면·member 글·README 포함): ask 규칙 이름을 `mcp__knowslink__…` 하나로만 적는다. Claude 웹·데스크톱에 KnowsLink 커넥터도 넣은 사람은 Claude Code에 `mcp__claude_ai_<이름>__knowslink_send` 같은 다른 이름의 도구가 함께 뜨고, 그 이름은 규칙에 걸리지 않아 auto 모드에서 묻지 않고 보낼 수 있다. 안내대로 추가한 서버에 대한 문장은 맞다. 후속으로 한 마디 더할지 본다.

high 0, medium 0.

## 결론

accept. 시험은 다시 돌리지 않았다(lite, 읽기 전용). `lint.json`의 product-lint·product-test 통과(코드 head 077c2467, 그 뒤 커밋은 `.fullops` 기록만)를 근거로 삼았다. 390px 화면 사진은 열어 보지 않았다.
