---
title: SCORE-BOOST-013-WEB 검증 보고
status: draft
updated: 2026-12-31
owner: web
tasks: [SCORE-BOOST-013-WEB]
summary: "ask 규칙 이름을 mcp__*__knowslink_send·mcp__*__knowslink_file_send로 바꿔 Claude 웹 커넥터 도구(mcp__claude_ai_<이름>__…)까지 덮었다. 가짜 서버 실측에서 glob 규칙은 두 이름 모두에서 물었다"
---

# SCORE-BOOST-013-WEB 검증 보고
증거는 `D:/workspace/KnowsLink/.devtools/score-boost-013-web/`(`ask/` 실측 로그, `view/` 화면·`shot.txt`).
## 1. 문서로만 확인한 것(Context7 `/websites/code_claude`)
- https://code.claude.com/docs/en/permissions "Tool name wildcards": allow는 `mcp__<server>__` 뒤에만 glob을 받고 서버 자리 glob은 건너뛴다. "Deny and ask rules also accept glob patterns in the tool-name position. The pattern must match the full tool name"(`mcp__*`는 모든 서버의 MCP 도구). 서버 자리에 `*`를 넣은 ask 예시는 문서에 없다.
- 커넥터 도구 이름 `mcp__claude_ai_<이름>__<도구>`는 lead 확인 문서. 이 세션에서도 claude.ai 커넥터가 `mcp__claude_ai_knowslink__knowslink_send`로 떴다(실제로 봄, 호출 안 함).
## 2. 실제로 본 것 — Claude Code 2.1.358(`~/.local/bin/claude`) `-p --permission-mode auto`
011의 가짜 서버·사람 역할 host를 새 폴더로 복사했다. `--strict-mcp-config --setting-sources project`, `ENABLE_CLAUDEAI_MCP_SERVERS=false`, ask 규칙은 `--settings`로만. send는 `--allowedTools`로 항상 허용. 진짜 설정·계정·relay는 쓰지 않았다.

| 경우 | 서버 이름 | ask 규칙 | 허락 요청 | 보냄 |
|---|---|---|---|---|
| glob-connector | `claude_ai_KnowsLink_Work` | `mcp__*__knowslink_send` | send 1회 | 허락 뒤 |
| glob-cli | `knowslink` | `mcp__*__knowslink_send` | send 1회 | 허락 뒤 |
| literal-connector | `claude_ai_KnowsLink_Work` | `mcp__knowslink__knowslink_send`(011 안내) | 없음 | 묻지 않고 보냄 |
| none-connector | `claude_ai_KnowsLink_Work` | 없음 | 없음 | 묻지 않고 보냄 |
011 안내 규칙은 커넥터 이름을 놓친다는 리뷰 발견 1이 맞았고, glob 규칙 둘로 두 경우를 모두 덮는다. `file_send`는 같은 문법이라 따로 재지 않았다.
## 3. 바꾼 글
- 011의 10자리(`mcp-guide.jsx`, `landing_pages.go`, `i18n_en_member.go` 두 줄, `dict.json` 두 줄은 `KL_WEB_DICT=write`로 다시 만듦, README 둘, `docs/hosts.md`, `docs/operations.md`)에서 `mcp__knowslink__…`를 `mcp__*__…`로 바꿨다. 화면 글은 이름만 바뀌어 길이가 늘지 않았다.
- README 둘: "다른 이름으로 추가했다면 바꾼다"를 "`*`는 서버 이름 자리라 웹 커넥터 도구(`mcp__claude_ai_<이름>__…`)까지 걸린다"로 바꿨다. docs 둘에 같은 뜻 짧은 괄호. README 도구 표 `knowslink_file_receive`에 "파일과 파일 이름은 신뢰하지 않는 데이터".
## 4. 시험
- `npm test`(web) 실패 0, `go test ./internal/relay` 통과(TestWebDictionary 포함). 기대 값·제한 시간은 바꾸지 않았다.
- 빌드본을 헤드리스 Chrome 390px 한·영으로 열어 7단계, 새 규칙 이름, 가로 넘침 없음, 영어 화면 한글 없음 확인(`view/shot.txt`).
## 확인하지 못한 것과 남은 위험
- `/permissions` 대화 창에 `mcp__*__…`를 넣는 실화면, 대화형 묻는 창, 실제 claude.ai 커넥터에서의 동작(가짜 서버 이름으로만 재현). glob은 다른 서버의 같은 이름 도구에도 걸려 묻는다(묻는 쪽이라 해는 없다).
