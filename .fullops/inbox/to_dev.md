---
id: handover-dev
title: CLAUDE-ROUTINE-GUARD-001 — 예약 작업의 막기 규칙에서 빠진 도구를 더한다
status: approved
updated: 2026-12-27
owner: dev
summary: 예약 작업의 막기 규칙에서 빠진 도구를 더한다
key: CLAUDE-ROUTINE-GUARD-001
role: dev
goal: 예약 작업의 막기 규칙에서 빠진 도구를 더한다
base: bacc1e916f04643ef228a997e196e44286865af8
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# CLAUDE-ROUTINE-GUARD-001 — 예약 작업의 막기 규칙에서 빠진 도구를 더한다

같은 과제의 후속은 이 본문에 반영한다.

- 작성일: 2026-12-27
- From / To: lead(main 창) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 쿠어 중계 msg_cd5f85434f60(주인 항목 120, e3069). 규칙 수정과 main 병합까지다.
- 추가 승인이 필요한 행위: 운영 배포, 운영 접속, 진짜 토큰 사용, KnowsLink 메시지 전송, 기존 시험(CLAUDE-ROUTINE-WAKE-001 전부터 있던 것)의 기대 값 변경
- 상위 의도: 없음. 앞 과제: `.fullops/tasks/CLAUDE-ROUTINE-WAKE-001/`
- 병합 책임자 / 기본 브랜치: lead / main

## 현재 상황과 확인 근거

쿠어가 주인의 claude.ai 계정에서 Haiku 5.5와 "지금 실행"으로 확인했다.

- 규칙 파일만 든 비공개 저장소 하나를 고른 예약 작업에서 deny 규칙이 먹는다. `knowslink_send`, `knowslink_file_send`, `Bash`, `WebFetch`, `Write`, `PushNotification`이 없었고 `knowslink_receive`와 `knowslink_status`는 되었다.
- 웹이 보여 주는 규칙 그대로일 때 `mcp__claude-code-remote__add_repo`, `mcp__claude-code-remote__subscribe_pr_activity`, `mcp__claude-code-remote__unsubscribe_pr_activity`, `SavePlugin`이 남았다. 저장소가 더해지면 규칙이 적용되지 않으므로 막아야 한다. `mcp__claude-code-remote__*`와 `SavePlugin`을 더하니 넷 다 사라졌다.
- 그 뒤 남은 도구: Glob, Grep, ListAgents, Read, ReadNotifications, ReportFindings, ShowOnboardingRolePicker, Skill, ToolSearch, CronDelete, CronList, EnterWorktree, ExitWorktree, ListConnectors, ListPlugins, ListSkills, McpTaskCheck, McpTaskResumePolling, SearchMcpRegistry, SearchPlugins, SearchSkills, SuggestConnectors, SuggestPluginInstall, SuggestSkills, TaskCreate/Get/List/Stop/Update

## 적용 기준과 예외

공통 기준은 `.fullops/guide/rules/common/README.md`. 예외 없음.

## 먼저 읽을 문서

- `internal/relay/claude_wake.go`의 `claudeBuiltinDeny`·`claudeGuard`, `claude_wake_test.go`의 `TestClaudeGuardDeniesEveryToolButReading`
- https://code.claude.com/docs/en/tools-reference , https://code.claude.com/docs/en/permissions

## 해야 할 일과 파일 소유권

소유: 위 두 Go 파일, 규칙을 적은 문서(`docs/hosts.md`, `adapters/README.md`, D 산출물의 해당 줄).

- [ ] 규칙에 `SavePlugin`과 `mcp__claude-code-remote__*`를 더한다. `SavePlugin`은 공식 표에 없고 실제 실행에서 본 이름이라고 주석에 한 줄 적는다.
- [ ] 남은 도구 가운데 밖으로 보내거나 다음 실행·주인 계정에 영향을 남기는 것을 공식 문서로 확인해 더한다. lead의 추천은 `CronDelete`, `EnterWorktree`, `ExitWorktree`, `SuggestConnectors`, `SuggestPluginInstall`, `SuggestSkills`다. 읽기만 하는 도구는 남긴다.
- [ ] `ToolSearch`, `knowslink_receive`, `knowslink_status`가 규칙에 걸리지 않는다는 것을 시험으로 고정한다. glob 규칙까지 맞춰 보는 비교로 한다.
- [ ] 문서의 "미검증" 가운데 deny 적용은 "2026-12-27 실제 계정에서 확인"으로 고친다. API 주소와 토큰으로 부르는 길은 미검증으로 둔다.

## 완료 기준과 검증

- `go test -count=1 -run 'Claude|Routine' ./internal/relay/` 통과. 화면 코드는 규칙 글을 서버에서 받으므로 바꾸지 않는다.
- `fullops lint --from <기준>` 통과. 결과는 `.fullops/tasks/CLAUDE-ROUTINE-GUARD-001/qa/report.md`에 짧게 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음. 화면 코드를 바꾸지 않는다.

### 운영 배포 작업

해당 없음. lead가 따로 준비한다.

## 갱신할 산출물

규칙을 적은 문서의 해당 줄.

## 기대 산출물

코드, 시험, 문서, `qa/report.md`.

## 제약·협업·후속

작은 수정이라 나누지 않는다. 배포가 이 수정을 기다린다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/<과제 키>/qa/report.md`(역할별로 나눈 키는 `<키>-DEV` 그대로) 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다. 다른 역할의 후속(예: tester 독립 QA)은 `fullops done --followup "<역할>: <글>"`로 넘기면 병합할 때 PLANS.md `## 완료 보고 후속 요청`에 등재된다.
UI 파일을 바꿨으면 `디자인 스킬: <스킬>(<단계>), …`나 `디자인 스킬: 없음(<사유>)` 한 줄을 적는다(R-12).
결함을 고쳤으면 `같은 꼴: <찾은 명령> → <결과>` 한 줄로 같은 결함이 다른 자리에도 있는지 찾은 것을 적는다. 찾지 않았으면 `같은 꼴: 없음(<사유>)`이다.
lint DEP-001이 있으면 파일별 의존성 변경 여부·필요성·표준 라이브러리 대안을 적는다. 의존성 변경이 없으면 그 근거를 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 보고 (dev, 2026-12-27)

- 브랜치 / SHA: `fullops/dev` / aa1ef83b9752 (기준 bacc1e91)
- 변경 이유: 실제 계정 확인에서 `mcp__claude-code-remote__*`(add_repo로 규칙 우회)·`SavePlugin`이 남았고, 공식 표 기준 다음 실행·주인 계정에 흔적을 남기는 `CronDelete`·`EnterWorktree`·`ExitWorktree`·`SuggestConnectors`·`SuggestPluginInstall`·`SuggestSkills`도 열려 있었다.
- 검토 필요: `internal/relay/claude_wake.go`의 `claudeBuiltinDeny`, 시험의 glob 비교(`path.Match`).
- 검증: `go test -count=1 -run 'Claude|Routine' ./internal/relay/`·relay 전체 통과, `fullops lint --from bacc1e91` 통과(SIZE-001 경고: 시험 파일 기존 333줄→342줄). 못 한 것: 새 규칙으로 실제 계정 재실행.
- 스스로 정한 선택: lead 추천 6개를 그대로 더함(공식 tools-reference로 확인). 되돌리기는 목록에서 이름을 빼면 된다. `adapters/README.md`는 해당 줄이 없어 그대로.
- 산출물: [qa/report.md](../tasks/CLAUDE-ROUTINE-GUARD-001/qa/report.md), `docs/hosts.md`, `.fullops/docs/design-docs/architecture.md`.
- 같은 꼴: `grep -rn "미검증" docs .fullops/docs | grep deny` → hosts.md·architecture.md 두 곳 모두 고침.
- 디자인 스킬: 없음(화면 코드 변경 없음). DEP: 의존성 변경 없음(표준 `path`만 사용).
- 남은 일: 배포 뒤 주인이 새 규칙으로 "지금 실행" 재확인.
