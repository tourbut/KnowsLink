---
title: CLAUDE-ROUTINE-GUARD-001 QA
status: draft
updated: 2026-12-27
owner: dev
summary: CLAUDE-ROUTINE-GUARD-001 QA
---

# CLAUDE-ROUTINE-GUARD-001 QA

- 변경: `claudeBuiltinDeny`에 `SavePlugin`(공식 표 밖, 실제 실행에서 본 이름), `mcp__claude-code-remote__*`, `CronDelete`, `EnterWorktree`, `ExitWorktree`, `SuggestConnectors`, `SuggestPluginInstall`, `SuggestSkills`를 더했다. 근거: code.claude.com/docs/en/tools-reference(2026-12-27 조회) — 세션 예약 취소, worktree 생성·삭제, 주인 계정에 커넥터·플러그인·스킬 추가 카드.
- 남긴 도구: 읽기·목록·검색(Read, Glob, Grep, ToolSearch, List*, Search*, CronList, Task*, McpTask*, ReadNotifications, ReportFindings, Skill, ListAgents, ShowOnboardingRolePicker).
- 시험: `TestClaudeGuardDeniesEveryToolButReading`가 규칙을 `path.Match` glob으로 맞춰 본다(공식 문서: 도구 이름 자리의 glob은 전체 이름과 맞아야 한다). 막혀야 할 이름과 남아야 할 이름(`ToolSearch`, `mcp__KnowsLink__knowslink_receive`, `mcp__claude_ai_KnowsLink__knowslink_status`, Read/Glob/Grep)을 고정.
- `go test -count=1 -run 'Claude|Routine' ./internal/relay/` 통과, `go test -count=1 ./internal/relay/` 통과.
- 문서: `docs/hosts.md`, `architecture.md`의 deny 적용 "미검증" → "2026-12-27 실제 계정에서 확인". API 주소·토큰 호출 경로는 미검증으로 남김. `adapters/README.md`에는 해당 줄이 없어 바꾸지 않았다.
- 못 한 것: 새 규칙으로 실제 계정 재실행(배포 뒤 주인 확인).
