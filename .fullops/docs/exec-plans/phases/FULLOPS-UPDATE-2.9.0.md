---
title: FULLOPS-UPDATE-2.9.0
status: approved
updated: 2026-12-09
owner: coor
tasks: [FULLOPS-UPDATE-2.9.0]
summary: "레포 적용 2.8.0에서 2.9.0으로 올린 기록(RSI 회차 기록, dev 직접 작업 범위 검사)"
---

# FULLOPS-UPDATE-2.9.0

- 지시: 쿠어 경유 RSI 세션(eb5565d9) handoff `msg_710087f962ea`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.0(설치 완료), 레포 `applied_version` 2.8.0. 대상 2.9.0.

## 릴리스별 판정

| 릴리스 | 내용 | 판정 | 근거·변경 |
|---|---|---|---|
| 2.9.0 | RSI 회차 기록(`rsi record`·`rsi land`, `.fullops/rsi/cycles/`) | 적용 | lead가 RSI handoff를 받으면 등록 전에 `fullops rsi land` |
| 2.9.0 | dev 직접 작업 범위 검사 기준 변경 | 해당 없음 | 재검사 대상 없음: RSI-1·RSI-2는 dropped(구현 없음), RSI-3·RSI-4는 업스트림 제안 |
| 2.9.0 | 뒤처진 로컬 기본 브랜치에서 원격 ref 읽기 | 해당 없음 | 실행본 동작 |
| 2.9.0 | 지시서 양식 사본 | 해당 없음 | `.fullops/templates/handover.md` 본문이 2.9.0 자산과 같음 |

## 검증

- `fullops upgrade --verify` 필수 적용 0, `applied_version` 2.9.0.
- `fullops lint` 통과.