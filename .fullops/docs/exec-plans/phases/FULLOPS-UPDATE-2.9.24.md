---
title: FULLOPS-UPDATE-2.9.24
status: approved
updated: 2026-12-12
owner: coor
tasks: [FULLOPS-UPDATE-2.9.24]
summary: 레포 적용 2.9.23에서 2.9.24로 올린 기록
---

# FULLOPS-UPDATE-2.9.24

- 지시: Orca dispatch `ctx_1f5ad4785697`(task_af2082bcb6d0). lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합. 설치(`fullops install`)는 지시자가 이미 했다(claude·codex·grok·agy 성공).
- 갱신 전: 고정 위치 실행본 2.9.24, 레포 `applied_version` 2.9.23. 대상 2.9.24.
- 필수 적용: 없음(`fullops upgrade` 판정).
- 적용 2 — `.fullops/guide/agents/`의 `issue-tracker.md`, `triage-labels.md`, `domain.md`를 지웠다. `domain.md`의 용어집·ADR 경로는 새 템플릿과 같아 그대로 옮겼다. 나머지 둘은 init 기본 글이라 옮길 내용이 없다.
- 적용 3 — `.fullops/guide/FULLOPS.md`의 `| 외부 스킬 설정 | …` 행을 지웠다. 이 파일의 나머지 템플릿 차이(옛 1.x 절)는 이번 릴리스 범위 밖이라 그대로 둔다.
- 적용 4 — `.fullops/guide/project.md`에 "외부 스킬의 `docs/agents/`" 줄이 없어 바꿀 줄은 없었다. 새 템플릿의 용어집·ADR 줄을 정본 표 아래에 더했다.
- 적용 1·5 — 설치와 mattpocock-skills·pstack 제거는 PC 단위라 이 레포 기록 범위 밖이다. 제거는 선택이라 하지 않았다.
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.24), `fullops lint --from origin/main`.
- 보류: 없음.