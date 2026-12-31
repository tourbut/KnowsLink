---
title: SCORE-BOOST-011-WEB 검증 보고
status: draft
updated: 2026-12-31
owner: web
tasks: [SCORE-BOOST-011-WEB]
summary: "보내기 전마다 묻게 하려면 Claude Code에서 두 도구를 ask 규칙으로 넣으라고 한·영 10자리에 적었다. auto 모드 실측에서 ask 규칙은 항상 허용이 있어도 물었고, 규칙이 없으면 묻지 않고 보냈다"
---

# SCORE-BOOST-011-WEB 검증 보고
증거는 `D:/workspace/KnowsLink/.devtools/score-boost-011-web/`에 있다(`ask/` 실측, `view/` 화면, `lint.txt`).
## 1. 공식 문서(Context7 `/websites/code_claude`)
- https://code.claude.com/docs/en/settings-reference `permissions.ask`: 맞는 도구 사용은 승인하는 모드(acceptEdits, bypassPermissions)에서도 묻고, dontAsk 모드는 묻지 않고 거부한다. PermissionRequest hook이나 mod가 allow하면 묻지 않을 수 있다. 규칙은 deny → ask → allow 순서로 먼저 맞는 것이 정한다. https://code.claude.com/docs/en/permission-modes "Actions no mode auto-approves": 첫 항목이 "Tools matched by an explicit ask rule". https://code.claude.com/docs/en/auto-mode-config "Add a human checkpoint": ask 규칙은 분류기보다 먼저 평가되고 분류기가 승인하지 못한다.
- https://code.claude.com/docs/en/permissions: ask가 맞으면 더 좁은 allow가 있어도 묻는다. MCP 규칙 이름은 `mcp__<서버>__<도구>`. https://code.claude.com/docs/en/commands `/permissions`: allow·ask·deny 규칙을 범위별로 보고 넣고 빼는 대화 창. 이 창 자체는 문서로만 확인했다(실화면 안 봄).
## 2. 실측 — Claude Code 2.1.358 `-p`, 009의 가짜 서버(`server.mjs`)와 사람 역할 host(`host.mjs`, 오는 허락 요청을 적고 허락)
`--setting-sources project`, ask 규칙은 `--settings ask.json`(`{"permissions":{"ask":["mcp__knowslink__knowslink_send"]}}`)으로만 넣었다. 진짜 settings.json은 읽거나 바꾸지 않았다(수정 시각 2026-12-26 그대로). 부탁: status 확인 뒤 Minji에게 보내기.

| 경우 | 모드 | ask 규칙 | send 항상 허용 | 허락 요청 | 보냄 |
|---|---|---|---|---|---|
| auto-noask | auto | 없음 | 없음 | 없음 | 보냄(묻지 않음) |
| auto-noask-allow | auto | 없음 | 있음 | 없음 | 보냄 |
| auto-ask | auto | 있음 | 없음 | send 1회 | 허락 뒤 보냄 |
| auto-ask-allow | auto | 있음 | 있음 | send 1회 | 허락 뒤 보냄 |
| dontask-ask | dontAsk | 있음 | 있음 | 없음 | 거부(`permission_denials`) |
전 문장("항상 허용으로 두지 마세요")대로 해도 auto 모드는 묻지 않았다(auto-noask). ask 규칙은 항상 허용이 있어도 물었다. 대화형 화면에서 묻는 창은 이번에 보지 않았다(-p의 prompt tool로 셌다).
## 3. 바꾼 글(한·영)
- 보내기 전 확인 문장 10자리: `mcp-guide.jsx`, `landing_pages.go`, `i18n_en_member.go` 두 줄, `dict.json` 두 줄(`KL_WEB_DICT=write`로 다시 만듦), README 둘, `docs/hosts.md:296`, `docs/operations.md:46`. 전 문장은 다른 클라이언트용으로 두고 "Claude Code는 auto 모드에서 그래도 묻지 않을 수 있으니 `/permissions`에서 두 도구를 ask 규칙으로 넣으라"를 붙였다. README·docs는 설정 파일 `permissions.ask`, dontAsk 거부, 다른 이름으로 추가한 경우를 더 적었다.
- 009 리뷰 low: README 둘의 "기본(default) 모드/기본으로 시작하는 auto 모드"를 "보통 auto 모드로 시작하고 … (default 모드에서는 저마다 묻는다)"로 바꿨다. 신뢰 창 문장(화면·`i18n_en_connect.go`·README 둘)에 "폴더에 따라 창의 글이 조금 다를 수 있다"를 붙였다.
- 첫 메시지 단계의 "기본 auto 모드는 두 도구를 묻지 않고 쓸 수 있으니 선택지를 보라"는 새 문장과 맞아 그대로 두었다. FIRST_ASK, 도구 정의, 건드리지 않는 파일은 바꾸지 않았다.
## 4. 시험
- `npm test`(web) 35 통과, `go test ./internal/relay` 통과, `python3 scripts/make.py lint` 통과(`lint.txt`). 기존 시험의 기대 값은 바꾸지 않았다(바뀐 문장을 그대로 적은 시험 없음, dict.json은 생성물).
- 빌드한 앱을 009의 가짜 시작 화면으로 헤드리스 Chrome 390px 한·영(`view/guide-*-390.png`, `view/shot.txt`): 7단계, 새 문장 보임, 가로 넘침 없음, 영어 화면에 한글 없음. 009 `shot.mjs`의 기대 단계 수 8은 틀린 값이라 7로 고쳐 썼다.
- `git grep`으로 "항상 허용"·"always allow"가 있는 줄 10개 모두 ask 규칙 안내를 담음을 확인했다(남은 틀린 자리 0).
## 확인하지 못한 것과 남은 위험
- `/permissions` 창의 실화면과 대화형 auto 모드의 묻는 창. hook이나 mod가 allow하면 ask 규칙도 묻지 않는다(문서). 다른 클라이언트의 동작은 확인하지 않았다.
