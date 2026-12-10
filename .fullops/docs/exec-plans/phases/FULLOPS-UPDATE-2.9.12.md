---
title: FULLOPS-UPDATE-2.9.12
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.12]
summary: 레포 적용 2.9.11에서 2.9.12로 올린 기록(필수 적용·양식 변경 없음)
---

# FULLOPS-UPDATE-2.9.12

- 지시: 쿠어 경유 handoff `msg_3fd5914de874`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.12(설치 완료), 레포 `applied_version` 2.9.11. 대상 2.9.12.
- 필수 적용: 없음. 템플릿: 새 판 없음.
- 릴리스 항목 판정: PLANS 배정 기록의 목적 칸과 RSI 진행 판정(`git cherry`)은 실행본 동작이라 레포 변경 없음(해당 없음). 이미 적힌 배정 기록 줄은 고치지 않는다.
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.12), `fullops lint --from origin/main`.
- 보류: 없음.