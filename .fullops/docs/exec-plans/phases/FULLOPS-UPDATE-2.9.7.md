---
title: FULLOPS-UPDATE-2.9.7
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.7]
summary: 레포 적용 2.9.6에서 2.9.7로 올린 기록(필수 적용·양식 변경 없음)
---

# FULLOPS-UPDATE-2.9.7

- 지시: 쿠어 경유 RSI 세션(eb5565d9) handoff `msg_c5502c8b0783`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.7(설치 완료), 레포 `applied_version` 2.9.6. 대상 2.9.7.
- 필수 적용: 없음. 템플릿: 새 판 없음.
- 릴리스 항목 판정: 사용량 CLI 줄의 `flags`, 빈 호출 사용법 오류의 `usage_bare` 사유, `plan set --role`은 실행본 동작이라 레포 변경 없음(해당 없음).
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.7), `fullops lint --from origin/main`.
- 보류: 없음.