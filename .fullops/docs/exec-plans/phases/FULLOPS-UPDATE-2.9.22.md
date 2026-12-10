---
title: FULLOPS-UPDATE-2.9.22
status: approved
updated: 2026-12-11
owner: coor
tasks: [FULLOPS-UPDATE-2.9.22]
summary: 레포 적용 2.9.21에서 2.9.22로 올리고 lint.md paths 안내를 옮긴 기록
---

# FULLOPS-UPDATE-2.9.22

- 지시: 쿠어 경유 handoff `msg_f2263cac6721`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합. npx·`fullops install`은 부르지 않았다(쿠어가 설치).
- 갱신 전: 고정 위치 실행본 2.9.22, 레포 `applied_version` 2.9.21. 대상 2.9.22.
- 필수 적용: 없음.
- 템플릿: `.fullops/guide/lint.md`의 `paths` 항목 한 줄을 새 판으로 옮겼다(paths가 맞으면 코드 확장자 밖 파일도 실행, 빌드·의존성·`.sql`·`.ps1`은 paths에 넣는다). 나머지 양식 차이(문서 표 문구, QA-001·QA-002·LINT-ENV 설명, hook 확인 절)는 이번 판의 변경이 아니라 레포 사본이 오래 어긋난 것이라 보류한다. 담당 coor, 재개 조건: 다음 양식 정리 과제.
- 릴리스 항목 판정: UP-LINTPATHS는 이 레포 RSI-96. 이 판부터 `paths`만으로 코드 확장자 밖 변경에 시험이 돌므로, RSI-95(ops, 병합 대기)의 `required: true`는 필요 없고 LINT-002 경고만 낳는다. RSI-95를 병합할 때 `required: true`를 빼도록 수정 배정한다.
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.22), `fullops lint --from origin/main`.