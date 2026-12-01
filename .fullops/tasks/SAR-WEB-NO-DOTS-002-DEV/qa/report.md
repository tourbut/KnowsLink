---
title: SAR-WEB-NO-DOTS-002-DEV 검증 보고
status: draft
updated: 2026-12-02
owner: dev
summary: Go 화면 PowerShell 설치 명령 블록과 Dots 기본 이름 제거 검증
---

# SAR-WEB-NO-DOTS-002-DEV 검증 보고

## 변경
- `human_pages.go`: `human-setup-command` 템플릿(PowerShell 설치 명령 블록)과 Claude Code·Codex의 '다음 행동'(명령 재실행 문구) 제거. 로컬 설치는 기존 `이전 방식 문서` 링크(`docs/hosts.md#이전-방식`) 하나만 남음(ko·en 동일 템플릿).
- `i18n_en_human.go`: 고아 키 6개 삭제(설치 명령 제목·PowerShell 라벨·Windows 11 안내·설치 뒤 안내 2개·같은 명령 안내).
- 'Dots (원격)' 선택지는 `useChoices`에서 이미 빠져 있었다(9d1a92cc 이후 dev). 남은 곳은 원격 동의 화면의 기본 에이전트 이름 제안 `host := "dots"`(`remote_auth.go`)와 `hostNames["dots"]`뿐이라 둘 다 제거: 새 원격 연결의 기본 이름은 Grok이면 `Grok Bot`, 그 외 `내 에이전트 N`. 기존 Dots 이름 에이전트는 저장된 이름으로 표시되므로 영향 없음. Events 기능·`remote_events.go` 변경 없음.
- 되돌리기: 이 커밋 revert. 기본 이름만 되돌리려면 `remote_auth.go:374`의 host를 "dots"로, `hostNames`에 "dots" 추가.

## 테스트
- `go test ./internal/relay/` 통과.
- 통합(임시 Postgres16·Redis7 컨테이너, 끝나고 삭제): `go test -tags=integration ./internal/relay -run 'Guide|Landing|Connect|Agents|Remote|Human'` → `ok ... 6.894s`.
- 단언: `autosetup_guide_test.go`(모든 use·start·언어에서 `knowslink-setup.ps1`·`PowerShell` 없음, 이전 방식 링크 있음), `connect_guide_integration_test.go`(claude first·continue), `connect_simple_test.go`(dots → `내 에이전트 1`).
