---
title: report
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-18]
summary: PLANS.md·ops-guide.md 지난 이력 절 이동 전후 비교
---

# report

# RSI-18 이동 전후 비교

| 파일 | 이전 | 이후 |
|---|---|---|
| `.fullops/PLANS.md` | 2456줄 | 358줄 |
| `.fullops/docs/operations/ops-guide.md` | 825줄 | 418줄 |

- PLANS.md: 129~868행, 934~2293행(지난 이력 절 2100줄)을 `docs/exec-plans/archive/plans-history-2026-10-{1..6}.md`로 옮겼다. 현재 계획 표·위임 범위·열린 절(35~128행), `fullops plan list`가 표를 읽는 `## FullOps 0.9.12 업데이트` 절, `## 완료 보고 후속 요청`, `## 배정 기록`은 남겼다.
- ops-guide.md: 54~462행(`운영 적용 결과`·이행 기록 절 409줄)을 `docs/operations/archive/ops-history-2026-10-to-12.md`로 옮겼다. 미실행 배포 준비 절(14~53행)과 `## 1.~14.` 번호 절 이하는 남겼다.
- 옮긴 절은 문장을 바꾸지 않았다. 상대 링크의 경로 접두어만 보관 위치 기준으로 고쳤다. 각 보관 문서 본문은 옮긴 줄에 마지막 빈 줄 1개가 더 붙는다.
- `fullops plan list` 출력 58줄이 이동 전후 같다(`local/RSI-18/plan-before.txt`, `plan-after.txt` diff 0). `fullops plan check` 종료 0.
