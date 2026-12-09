---
title: FULLOPS-UPDATE-2.9.1
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.1]
summary: 레포 적용 2.9.0에서 2.9.1로 올리고 지시서 양식 사본에 파괴적 정리 금지 줄을 맞춘 기록
---

# FULLOPS-UPDATE-2.9.1

- 지시: 쿠어 경유 handoff `msg_08ebaa3a99f1`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.1(설치 완료), 레포 `applied_version` 2.9.0. 대상 2.9.1.

## 릴리스별 판정

| 릴리스 | 내용 | 판정 | 근거·변경 |
|---|---|---|---|
| 2.9.1 | lead 대기(X-05) 안내 문구 | 해당 없음 | 실행본·스킬 문구. KnowsLink RSI-3 업스트림 제안 반영 |
| 2.9.1 | worker 질문 대기 중 X-03 미차단 | 해당 없음 | 실행본 동작. KnowsLink RSI-4 업스트림 제안 반영 |
| 2.9.1 | 대체된 리뷰의 RSI 후보 제외 | 해당 없음 | 실행본 동작 |
| 2.9.1 | dev 직접 작업 통합 표시(X-06) | 해당 없음 | 실행본 동작 |
| 2.9.1 | 지시서 양식: 범위 없는 파괴적 정리 금지 줄 | 적용 | `.fullops/templates/handover.md` 본문을 2.9.1 자산으로 맞춤, front matter 유지 |

## 검증

- `fullops upgrade --verify` 필수 적용 0, `applied_version` 2.9.1.
- `fullops lint` 통과.