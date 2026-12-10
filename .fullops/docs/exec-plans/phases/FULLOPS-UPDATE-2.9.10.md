---
title: FULLOPS-UPDATE-2.9.10
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.10]
summary: 레포 적용 2.9.9에서 2.9.10으로 올린 기록(필수 적용·양식 변경 없음)
---

# FULLOPS-UPDATE-2.9.10

- 지시: 쿠어 경유 handoff `msg_a285183b0709`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.10(설치 완료), 레포 `applied_version` 2.9.9. 대상 2.9.10.
- 필수 적용: 없음. 템플릿: 새 판 없음.
- 릴리스 항목 판정: 옛 실행본 정리, `wait`의 `unstarted`, 리셋 대기 과제 표시, `rsi check`의 시험 추가 판정, T-18 `$(…)` 오판 수정, 실행 파일 경로 첫 인자 건너뛰기는 실행본 동작이라 레포 변경 없음(해당 없음). 설계 초안 `docs/proposals/mcp-server.md`는 fullops 레포 문서라 해당 없음.
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.10), `fullops lint --from origin/main`.
- 보류: 없음.