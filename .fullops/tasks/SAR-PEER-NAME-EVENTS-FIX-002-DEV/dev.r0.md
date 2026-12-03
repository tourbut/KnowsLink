---
id: handover-dev
title: SAR-PEER-NAME-EVENTS-FIX-002-DEV — 이름 해석 리뷰 후속(생성 ID 형식 이름 거절 등)
status: draft
updated: 2026-12-03
owner: dev
summary: 이름 해석 리뷰 후속(생성 ID 형식 이름 거절 등)
key: SAR-PEER-NAME-EVENTS-FIX-002-DEV
role: dev
goal: 이름 해석 리뷰 후속(생성 ID 형식 이름 거절 등)
base: 30a38a88cbd2e8aafd191055a9fda02444567588
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PEER-NAME-EVENTS-FIX-002-DEV — 이름 해석 리뷰 후속(생성 ID 형식 이름 거절 등)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 아래 3건 수정과 시험. 운영 배포 전에 끝낸다.
- 추가 승인이 필요한 행위: DB 마이그레이션, 기존 이름 데이터 일괄 변경·삭제, 인가·토큰 변경, 운영 배포.

## 현재 상황과 확인 근거

- 리뷰: `.fullops/tasks/SAR-PEER-NAME-EVENTS-FIX-001-DEV/reviews/*/report.md`(accept, medium 1, low 2)

## 해야 할 일

- [ ] medium(security), 위치 `text.ts:257`, `remote_tools.go:48`. 승인된 짝이 자기 이름을 다른 agent의 생성 ID 형식(`agent_`+22hex)으로 바꾸면 그 ID로 보낸 글을 가로챌 수 있다.
  - 이름을 정하는 곳(relay 이름 설정 검증)에서 생성 ID 형식 이름을 거절한다.
  - 해석에서도 생성 ID 형식 입력은 이름으로 풀지 않는다(이중 방어).
  - 이미 그런 이름이 저장돼 있을 수 있다. 데이터를 바꾸지 말고 해석 쪽 규칙으로 막는다. 운영에 그런 이름이 있는지는 읽기 전용으로 셀 방법만 보고한다.
- [ ] low, 위치 `text.ts:258`: contacts 조회가 실패하면 ID 모양 입력은 그대로 ID로 보낸다. 이름 입력은 지금처럼 실패를 알린다.
- [ ] low, 위치 `mcp.ts:192`: 재연결할 때마다 abort 리스너가 쌓인다. 타이머가 끝나거나 재연결할 때 리스너를 뗀다.
- [ ] 시험:
  - 생성 ID 형식 이름 설정이 거절된다.
  - 그런 이름을 가진 짝이 있어도 그 ID로 보낸 글이 그 짝에게 가지 않는다.
  - contacts 조회 실패 시 ID 발송은 되고 이름 발송은 실패를 알린다.
  - 리스너 수가 늘지 않는다.
- [ ] D05, qa 보고(몇 줄 추가), lint 통과.

## 완료 기준과 검증

- adapters·관련 Go 시험 통과. 수정 범위가 작으므로 lead가 같은 리뷰어 관점으로 diff를 확인하고 병합한다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
