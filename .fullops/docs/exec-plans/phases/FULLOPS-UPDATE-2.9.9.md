---
title: FULLOPS-UPDATE-2.9.9
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.9]
summary: 레포 적용 2.9.8에서 2.9.9로 올린 기록(필수 적용·양식 변경 없음)
---

# FULLOPS-UPDATE-2.9.9

- 지시: 쿠어 경유 handoff `msg_0d3565faacf1`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.9(설치 완료), 레포 `applied_version` 2.9.8. 대상 2.9.9.
- 필수 적용: 없음. 템플릿: 새 판 없음.
- 릴리스 항목 판정: `rsi tick`·`observe`의 `then` 필드, `fullops-rsi` 스킬 3번 흐름, 실행 파일 경로 중복 인자 건너뛰기는 실행본·내장 스킬 동작이라 레포 변경 없음(해당 없음).
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.9), `fullops lint --from origin/main`.
- 보류: 없음.