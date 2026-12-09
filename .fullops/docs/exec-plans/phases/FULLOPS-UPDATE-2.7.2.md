---
title: FULLOPS-UPDATE-2.7.2
status: approved
updated: 2026-12-09
owner: coor
tasks: [FULLOPS-UPDATE-2.7.2]
summary: "레포 적용 2.7.1에서 2.7.2로 올린 기록(사용량 사유 코드, 레포 파일 변경 없음)"
---

# FULLOPS-UPDATE-2.7.2

- 지시: 쿠어 경유 RSI 세션(eb5565d9) handoff `msg_2d3db1f36c9a`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.7.2(설치 완료), 레포 `applied_version` 2.7.1. 대상 2.7.2.

## 릴리스별 판정

| 릴리스 | 내용 | 판정 | 근거·변경 |
|---|---|---|---|
| 2.7.2 | CLI 사용량 줄의 `reason` 사유 코드 | 해당 없음 | 실행본 동작. 업그레이드 뒤 호출부터 붙음 |
| 2.7.2 | RSI 신호 `refuse:<명령>:<사유>` 분리 | 해당 없음 | 실행본 동작. KnowsLink RSI-2 업스트림 제안 반영(PR #103) |
| 2.7.2 | 지시서 양식 사본 | 해당 없음 | `.fullops/templates/handover.md` 본문이 2.7.2 자산과 같음 |

## 검증

- `fullops upgrade --verify` 필수 적용 0, `applied_version` 2.7.2.
- `fullops lint` 통과.