---
id: handover-tester
title: SAR-INTEG-TEST-FIX-001-DEV — DB 통합 테스트 실패 2건의 원인을 확인하고 테스트를 고친다(제품 버그면 보고)
status: draft
updated: 2026-12-01
owner: tester
summary: DB 통합 테스트 실패 2건의 원인을 확인하고 테스트를 고친다(제품 버그면 보고)
key: SAR-INTEG-TEST-FIX-001-DEV
role: tester
goal: DB 통합 테스트 실패 2건의 원인을 확인하고 테스트를 고친다(제품 버그면 보고)
base: 9f459dcfddc4075b3073d4cd539515820ca70416
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-INTEG-TEST-FIX-001-DEV — DB 통합 테스트 실패 2건의 원인을 확인하고 테스트를 고친다(제품 버그면 보고)


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-01
- From / To: lead(coor) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 테스트 코드(`*_integration_test.go`) 수정, 로컬 Docker로 Postgres·Redis 띄워 실행, 역할 브랜치 커밋. 끝나면 Docker 자원을 지운다.
- 추가 승인이 필요한 행위: 제품 코드 수정(제품 버그면 고치지 않고 보고), 운영 접근.
- 상위 의도: 없음(ops 질문 msg_1d86e29b809b에서 나온 후속)

## 현재 상황과 확인 근거

- ops가 a3778848에서 `go test -tags=integration ./internal/relay`(새 Postgres·Redis, migration 적용)를 돌려 2건 실패:
  1. `TestConnectionResumeAndCodeTail/choices_follow_host_table_and_reading_creates_nothing` — `connect_guide_integration_test.go:99`가 `/home/agents?use=claude&start=continue`에 `<code>/knowslink-session on</code>`을 단언. e2dc040c(웹 문구 MCP 중심)가 문구를 바꾸며 단위 테스트 `autosetup_guide_test.go`만 고쳤다. 실제 그 화면이 지금 무엇을 보이는지 확인하고, 화면이 맞으면 단언을 맞춘다.
  2. `TestSharedMessageCapacityHTTP` — `public_messages_integration_test.go:307` seed 99건 ingest가 `capacity`. ce50dd4c에서도 실패(이번 묶음 전부터). 원인 미조사.
- `TestPublicNodeProcesses`는 `adapters/dist`가 있어야 통과(워크트리에서 빌드 산출물 확인).
- 보고: `.fullops/tasks/SAR-GRANT-UX-DEPLOY-001-OPS/qa/report.md`.
- 같은 시각 web이 Dots 문구를 지우며 일부 통합 테스트 단언을 고칠 수 있다(`Guide|Landing|Connect`). 겹치면 보고에 적는다(병합은 lead).

## 적용 기준과 예외

- `.fullops/guide/rules/common/testing.md`. 테스트를 약하게 해서 통과시키지 않는다(단언 삭제·한도 무시 금지). 2번은 원인이 테스트 seed/설정인지, 용량 계산 제품 버그인지 근거로 가른다.

## 먼저 읽을 문서

- `.fullops/guide/roles/tester.md`
- 위 두 테스트와 `capacity.go`, `connect_guide.go`

## 해야 할 일과 파일 소유권

- [ ] 1번 원인 확인 → 단언을 현재 화면에 맞춤.
- [ ] 2번 원인 확인(언제부터·왜 capacity인지, git bisect 가능하면). 테스트 문제면 고치고, 제품 버그면 재현 절차·의심 위치와 함께 보고(수정은 dev).
- [ ] 전체 integration 다시 실행해 결과 발췌.

## 완료 기준과 검증

- `go test -tags=integration ./internal/relay` 결과: 두 테스트 PASS(또는 2번이 제품 버그로 판정되면 그 근거). 발췌 최대 5줄.
- `fullops lint --from <base>` 통과. 증거 `tasks/SAR-INTEG-TEST-FIX-001-DEV/qa/report.md`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(테스트만) | - |

## 갱신할 산출물

없음.

## 기대 산출물

- 테스트 수정, qa 보고.

## 제약·협업·후속

- 제품 버그면 `fullops done --followup "dev: <글>"`로 넘긴다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
