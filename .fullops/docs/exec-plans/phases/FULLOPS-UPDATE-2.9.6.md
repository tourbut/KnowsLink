---
title: FULLOPS-UPDATE-2.9.6
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.6]
summary: 레포 적용 2.9.5에서 2.9.6으로 올린 기록(필수 적용·양식 변경 없음)
---

# FULLOPS-UPDATE-2.9.6

- 지시: 쿠어 경유 RSI 세션(eb5565d9) handoff `msg_8c95f7408c85`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.6(설치 완료), 레포 `applied_version` 2.9.5. 대상 2.9.6.
- 필수 적용: 없음. 템플릿: 새 판 없음.
- 릴리스 항목 판정: `rsi tick`의 연 세션 기록·겹침 멈춤(busy), hook T-18의 `sed` 읽기 허용은 실행본 동작이라 레포 변경 없음(해당 없음).
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.6), `fullops lint --from origin/main`.
- 보류: 없음.