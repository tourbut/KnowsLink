---
title: FULLOPS-UPDATE-2.9.26
status: approved
updated: 2026-12-12
owner: coor
tasks: [FULLOPS-UPDATE-2.9.26]
summary: 레포 적용 2.9.25에서 2.9.26으로 올린 기록
---

# FULLOPS-UPDATE-2.9.26

- 지시: Orca dispatch `ctx_b6c835295f7f`(task_310903b2c09f, 쿠어 중계). lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합. 설치는 지시자가 했다(고정 위치 실행본 2.9.26 확인).
- 갱신 전: 레포 `applied_version` 2.9.25. 대상 2.9.26.
- 필수 적용: 없음(`fullops upgrade` 판정).
- 템플릿 3개(손댄 사본)에 새 판 변경을 옮겼다.
  - `.fullops/config/lint.json`: `SLOP-005`(`\[DEBUG-[0-9a-f]{4}\]`, ERROR, 코드 확장자) 규칙을 SLOP-004 뒤에 더했다. 적용 전 `git grep`으로 코드의 남은 태그 0건 확인.
  - `.fullops/guide/rules/common/testing.md`: `## 진단` 절, 수직 조각 한 줄, 성능 수치 확인 문단.
  - `.fullops/templates/handover.md`: 운영 배포 절에 `human-steps.md` 양식 안내 한 줄.
  - 나머지 템플릿 차이(front matter, 옛 1.x 문구, 배열 줄바꿈)는 이번 릴리스 범위 밖이라 그대로 둔다.
- 적용 4: guide·templates·AGENTS.md·CLAUDE.md에 worker의 강제 push·`reset --hard`·`branch -D` 절차 없음.
- T-20·RSI 자율 모드·`rsi dream premises`·사람 단계 양식 스킬은 실행본 동작이라 레포 변경 없음.
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.26), `fullops lint --from origin/main`.
- 보류: 없음.