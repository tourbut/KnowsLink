---
title: FULLOPS-UPDATE-2.9.8
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.8]
summary: 레포 적용 2.9.7에서 2.9.8로 올린 기록(필수 적용·양식 변경 없음)
---

# FULLOPS-UPDATE-2.9.8

- 지시: 쿠어 경유 handoff `msg_77d3af11fa11`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.8(설치 완료), 레포 `applied_version` 2.9.7. 대상 2.9.8.
- 필수 적용: 없음. 템플릿: 새 판 없음.
- 릴리스 항목 판정: RSI 직접 완료 보고의 병합 판단(원격 기본 브랜치 포함 시 보고 시각 병합), `fullops install` 스킬 단계 생략·제한 180초는 실행본 동작이라 레포 변경 없음(해당 없음).
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.8), `fullops lint --from origin/main`.
- 보류: 없음.