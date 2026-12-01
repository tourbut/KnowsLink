---
id: handover-web
title: SAR-WEB-NO-DOTS-001-DEV — 웹 화면·README·docs에서 Dots 연결 안내를 뺀다
status: draft
updated: 2026-12-01
owner: web
summary: 웹 화면·README·docs에서 Dots 연결 안내를 뺀다
key: SAR-WEB-NO-DOTS-001-DEV
role: web
goal: 웹 화면·README·docs에서 Dots 연결 안내를 뺀다
base: 9f459dcfddc4075b3073d4cd539515820ca70416
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-NO-DOTS-001-DEV — 웹 화면·README·docs에서 Dots 연결 안내를 뺀다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-01
- From / To: lead(coor) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 쿠어 msg_2301f90c7e1e(주인 Dots 사용 중단 2026-11-29). 사용자에게 보이는 안내 문구 삭제, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 기능 코드 변경(Events·원격 인증·Dots 클라이언트 처리), 배포.
- 상위 의도: 없음

## 현재 상황과 확인 근거

- 운영 첫 화면 `/`의 MCP 연결 절에 "Dots에 연결하기" 안내가 남아 있다(쿠어가 운영 a3778848에서 확인).
- `Dots`가 나오는 곳(main 기준): `landing_pages.go`, `human_pages.go`, `member_agents.go`, `connect_guide.go`, `i18n_en_human.go`, `i18n_en_member.go`, `README.md`, `docs/architecture.md` 등과 테스트들. `remote_auth.go`·`remote_events.go`·`ephemeral.go`는 기능 코드이고 dev 몫이라 건드리지 않는다.

## 적용 기준과 예외

- 공통 규칙. 문구 삭제만. 다른 호스트(Grok Bot·Claude·Orca) 안내는 그대로.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`

## 해야 할 일과 파일 소유권

- [ ] 웹 화면(첫 화면·연결 안내·내 에이전트 등)과 ko·en 사전에서 Dots 연결 안내·선택지를 뺀다. 빈 절·고아 사전 키가 남지 않게.
- [ ] README·`docs/`의 Dots 연결 안내를 뺀다(설계 기록·과거 결정 문서는 그대로, 사용자용 안내만).
- [ ] 바뀐 문구를 단언하는 단위 테스트를 맞춘다. 통합 테스트(`*_integration_test.go`)에 같은 단언이 있으면 함께 맞춘다(지난번에 단위만 고쳐 통합이 깨진 일이 있었다).
- 예상 규모: 문구 위주 100~200줄.

## 완료 기준과 검증

- `go test ./internal/relay/` 통과. 통합 테스트는 Docker가 되면 `go test -tags=integration ./internal/relay -run 'Guide|Landing|Connect'`, 안 되면 grep으로 단언 갱신을 확인하고 보고에 적는다.
- 사용자용 화면·문서에 `Dots` 안내 0건(grep 결과를 보고에).
- `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

문구 삭제만, 배치·스타일 변경 없음. 절이 비면 절째로 뺀다.

### 운영 배포 작업

해당 없음(다음 묶음).

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

없음.

## 기대 산출물

- 코드·문서·테스트, `tasks/SAR-WEB-NO-DOTS-001-DEV/qa/report.md`.

## 제약·협업·후속

- dev가 Rust MCP 과제로 `remote_*.go`를 다룬다. 겹치지 않게 한다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
