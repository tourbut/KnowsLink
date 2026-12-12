---
title: FULLOPS-UPDATE-2.9.25
status: approved
updated: 2026-12-12
owner: coor
tasks: [FULLOPS-UPDATE-2.9.25]
summary: 레포 적용 2.9.24에서 2.9.25로 올린 기록
---

# FULLOPS-UPDATE-2.9.25

- 지시: Orca dispatch `ctx_8c9bcc2fac68`(task_3df398c0e9a8). lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합. 설치(`fullops install`)는 지시자가 이미 했다.
- 갱신 전: 고정 위치 실행본 2.9.25, 레포 `applied_version` 2.9.24. 대상 2.9.25.
- 필수 적용: 없음(`fullops upgrade` 판정). 템플릿: 새 판 없음.
- 릴리스 항목 판정: 사용자 LLM 위키 연결(`[wiki]`)은 선택이다. 지시대로 지금은 넣지 않는다. 주인이 setup에서 정한다(보류 아님, 재개 조건은 주인의 setup 요청). 스킬·status 출력 변경은 실행본 동작이라 레포 변경 없음.
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.25), `fullops lint --from origin/main`.
- 보류: 없음.