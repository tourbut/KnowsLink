---
title: FULLOPS-UPDATE-2.8.0
status: approved
updated: 2026-12-09
owner: coor
tasks: [FULLOPS-UPDATE-2.8.0]
summary: 레포 적용 2.7.2에서 2.8.0으로 올리고 RSI 과제 선택 권한 키를 커밋한 기록
---

# FULLOPS-UPDATE-2.8.0

- 지시: 쿠어 경유 RSI 세션(eb5565d9) handoff `msg_f2f566cfbcb3`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.8.0(설치 완료), 레포 `applied_version` 2.7.2. 대상 2.8.0.

## 릴리스별 판정

| 릴리스 | 내용 | 판정 | 근거·변경 |
|---|---|---|---|
| 2.7.3 | T-18 hook `fullops/rsi` 경로 오탐 수정 | 해당 없음 | 실행본 동작 |
| 2.8.0 | RSI 과제 선택 권한 `[rsi] autonomy` | 적용 | 주인 결정(쿠어 경유). `autonomy = "agent"` 커밋. 켜기는 쿠어가 터미널에서 `fullops rsi resume --autonomy agent` |
| 2.8.0 | handoff `--why`·set `--note` 필수, prune 삭제 | 해당 없음 | 실행본 동작 |
| 2.7.3·2.8.0 | 지시서 양식 사본 | 해당 없음 | `.fullops/templates/handover.md` 본문이 2.8.0 자산과 같음 |

## 검증

- `fullops upgrade --verify` 필수 적용 0, `applied_version` 2.8.0.
- `fullops lint` 통과.

## 남은 것

- 권한 승인(`fullops rsi resume --autonomy agent`)은 쿠어가 터미널에서 직접. 커밋만으로는 켜지지 않는다.