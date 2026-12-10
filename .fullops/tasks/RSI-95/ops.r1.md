---
id: handover-ops
title: RSI-95 — product-test paths에서 docs/**를 빼고 시험이 대조하는 docs/hosts.md만 남기기(D128 조건)
status: draft
updated: 2026-12-10
owner: ops
summary: product-test paths에서 docs/**를 빼고 시험이 대조하는 docs/hosts.md만 남기기(D128 조건)
key: RSI-95
role: ops
goal: product-test paths에서 docs/**를 빼고 시험이 대조하는 docs/hosts.md만 남기기(D128 조건)
base: c4259ee97efc9128fa403851fa1598cf6ba1b42d
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# RSI-95 — product-test paths에서 docs/**를 빼고 시험이 대조하는 docs/hosts.md만 남기기(D128 조건)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready (round 1 수정)
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: round 0 완료(390b6420)의 `.fullops/config/lint.json` `product-test` `paths`에서 `docs/**` 한 줄만 `docs/hosts.md`로 바꾼다. 보고서에 round 1 절 추가.
- 근거: D128(사람 승인, 조건부) — "docs/는 제품에 빌드되는 문서가 아니면 paths에서 뺀다". 시험이 읽는 문서는 `docs/hosts.md`뿐이다(`adapters/src/hosts-reasons.test.ts:7`, `adapters/src/plugin-version.test.ts:20`). 다른 `docs/` 파일 변경은 시험을 돌릴 이유가 없다.
- 추가 승인이 필요한 행위: 다른 `paths`·`required`·다른 lint 항목 변경.
- 병합: lead가 SAR-MCP-TEST-FLAKE-001(web, mcp.test 간헐 실패 수정)이 main에 들어간 뒤 병합한다(D128 조건). worker는 기다리지 않고 수정만 끝내 보고한다.
- 담당 워크트리 / 브랜치: ops 역할 워크트리 / `fullops/ops`(main c4259ee9를 먼저 병합한다).

## 해야 할 일

- [ ] `paths`의 `"docs/**"`를 `"docs/hosts.md"`로.
- [ ] 임시 커밋 확인(버리는 브랜치): `docs/hosts.md`만 바꾼 커밋은 product-test가 skipped가 아님, `docs/` 다른 파일(예: `docs/README.md` 또는 있는 파일 하나)만 바꾼 커밋은 skipped.

## 완료 기준과 검증

- 위 두 결과와 `fullops lint --from c4259ee97efc9128fa403851fa1598cf6ba1b42d` ERROR 0, `fullops rsi check RSI-95`를 보고에 더한다. 판정 줄 위주 발췌 5줄 이내.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`.fullops/config/lint.json`, `.fullops/tasks/RSI-95/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 임시 브랜치는 이 작업이 만든 것만 이름으로 지운다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-95/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / `ebad94ff51bff276e72b3eb55a96c6518c785376`
- 변경 이유: D128 조건. `paths`의 `docs/**`를 시험이 읽는 `docs/hosts.md`로 좁혔다.
- 검토 필요: 보호 경로 `.fullops/config/lint.json` 변경(D128 승인). 병합은 SAR-MCP-TEST-FLAKE-001 뒤.
- 검증한 것과 못 한 것: `hosts.md` 단독은 passed, `README.md` 단독은 skipped, lint ERROR 0. 실제 `make test`는 돌지 않았다.
- 스스로 정한 선택과 되돌리는 방법: 없음. 되돌리기는 `ebad94ff` revert.
- 산출물·로그 링크: [report.md](../tasks/RSI-95/qa/report.md) Round 1 절.
- 남은 일: lead 병합.
