---
id: handover-dev
title: SAR-MCP-EVENT-RECV-002-DEV — Events 리뷰 low 2건 수정(배포 전)
status: draft
updated: 2026-12-03
owner: dev
summary: Events 리뷰 low 2건 수정(배포 전)
key: SAR-MCP-EVENT-RECV-002-DEV
role: dev
goal: Events 리뷰 low 2건 수정(배포 전)
base: a240423a3995ecc1c15c23b8cc1aa46d746b64b2
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-EVENT-RECV-002-DEV — Events 리뷰 low 2건 수정(배포 전)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 아래 두 low 수정과 시험만. 운영 배포 전에 끝낸다.
- 추가 승인이 필요한 행위: 인가·토큰·DB 변경, 운영 배포.

## 현재 상황과 확인 근거

- 리뷰 보고: `.fullops/tasks/SAR-MCP-EVENT-RECV-001-DEV/reviews/7538edeb8910/report.md`(accept, high·medium 0, low 2). 리뷰가 "운영 배포 전 짧은 후속 수정"을 권했다.

## 해야 할 일과 파일 소유권

- [ ] low 1 `internal/relay/remote_stream.go:63`: 입장 클로저가 성공한 뒤 commit이 실패해도 agent가 남아, 오류를 쓴 뒤에도 LISTEN 스트림이 이어진다. `textEvents`처럼 commit이 성공한 뒤에만 agent를 채운다. 시험: commit 실패 경로에서 스트림이 열리지 않는다.
- [ ] low 2 `internal/relay/text_events.go:67`: 원격 push와 로컬 `/v1/text/events`가 전체 상한 16을 함께 쓴다. 원격 상한을 따로 두어(예: 원격 전용 Streams), 원격 스트림이 가득 차도 로컬 자동 수신이 막히지 않게 한다. agent당 상한은 유지한다. 시험: 원격이 가득 찬 상태에서 로컬 스트림이 열린다.
- [ ] go 시험(관련 통합 포함) 통과 발췌, qa 보고 몇 줄 추가, lint 통과.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
