---
id: handover-dev
title: SAR-WEB-NO-DOTS-002-DEV — Go 화면에서 Dots(원격) 선택지와 이전 방식 PowerShell 블록을 뺀다
status: draft
updated: 2026-12-02
owner: dev
summary: Go 화면에서 Dots(원격) 선택지와 이전 방식 PowerShell 블록을 뺀다
key: SAR-WEB-NO-DOTS-002-DEV
role: dev
goal: Go 화면에서 Dots(원격) 선택지와 이전 방식 PowerShell 블록을 뺀다
base: 7c9d40a93c2de64c76b35b4558adb605342ff822
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-NO-DOTS-002-DEV — Go 화면에서 Dots(원격) 선택지와 이전 방식 PowerShell 블록을 뺀다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 쿠어 msg_3614fe0e5ea6(주인 방향: 원격 MCP 중심, 로컬 설치는 이전 방식 링크 하나, Dots 사용 중단). Go 화면·사전·테스트 수정, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 기존 Dots 에이전트 데이터·Events·원격 인증 동작 변경, 배포.
- 상위 의도: 없음

## 현재 상황과 확인 근거

- 운영 a3778848에서 쿠어가 확인: 내 에이전트 '사용할 곳' 목록에 "Dots (원격)"이 있음, Claude Code를 고르면 "이전 방식 설치 명령" PowerShell 블록이 그대로 보임.
- 지난 과제 SAR-WEB-NO-DOTS-001-DEV(`72c5ade`)는 `member_agents.go:153-154` `hostNames`의 `"dots"`를 기능 코드로 보고 남겼다. 이 맵이 기본 이름(A-04)과 목록에 함께 쓰이는지 확인하고, 목록에서만 빼든 맵에서 빼든 기존 Dots 이름의 에이전트 표시가 깨지지 않게 한다.
- PowerShell 블록: `connect_guide.go`/`human_pages.go` 근처(Claude Code·Codex 등 로컬 설치 안내). 링크 대상 `docs/hosts.md#이전-방식`은 이미 있다.
- web이 같은 수정을 React UI(`web/`)에 이미 했다(리뷰 중). `web/`는 건드리지 않는다.

## 적용 기준과 예외

- 공통 규칙. 문구는 지금 사전 문구를 재사용하고 새 긴 문구를 만들지 않는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, `.fullops/tasks/SAR-WEB-NO-DOTS-001-DEV/qa/report.md`

## 해야 할 일과 파일 소유권

- [ ] '사용할 곳' 선택지에서 Dots(원격) 제거(ko·en). 기존 에이전트의 Dots 이름 표시·Events 기능 유지.
- [ ] 로컬 설치 선택 시 PowerShell 명령 블록 대신 `docs/hosts.md#이전-방식` 링크 하나(ko·en). 고아 사전 키 정리.
- [ ] 단위·통합 테스트 단언 맞춤(통합 단언도 함께, 지난번 교훈).
- 예상 규모: 50~200줄.

## 완료 기준과 검증

- `go test ./internal/relay/` 통과. Docker 되면 `go test -tags=integration ./internal/relay -run 'Guide|Landing|Connect|Agents'` 통과 발췌.
- `fullops lint --from <base>` 통과. 증거 `tasks/SAR-WEB-NO-DOTS-002-DEV/qa/report.md`.

### UI 작업의 디자인 기준과 검증

문구·선택지 정리만. 배치·스타일 변경 없음.

### 운영 배포 작업

해당 없음(다음 묶음).

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

없음.

## 기대 산출물

- 코드·테스트, qa 보고.

## 제약·협업·후속

- 같은 시각 ops가 Rust 배포 준비로 `deploy/`를 고친다. 겹치지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
