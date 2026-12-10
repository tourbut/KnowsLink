---
id: handover-ops
title: RSI-95 — lint.json product-test에서 required true 줄을 뺀다(2.9.22부터 paths만으로 비코드 파일 변경에도 실행되고 required는 LINT-002 경고만 더함). paths는 그대로 둔다.
status: draft
updated: 2026-12-11
owner: ops
summary: lint.json product-test에서 required true 줄을 뺀다(2.9.22부터 paths만으로 비코드 파일 변경에도 실행되고 required는 LINT-002 경고만 더함). paths는 그대로 둔다.
key: RSI-95
role: ops
goal: lint.json product-test에서 required true 줄을 뺀다(2.9.22부터 paths만으로 비코드 파일 변경에도 실행되고 required는 LINT-002 경고만 더함). paths는 그대로 둔다.
base: d79b08d909a78dd8e7712d21b0f86781743bae56
route: direct
from: lead
round: 2
budget: 2
test_level: lite
parallel: on
---
# RSI-95 — lint.json product-test에서 required true 줄을 뺀다

- 작성일: 2026-12-11
- From / To: coor → ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on(한 줄 수정이라 하위 에이전트 쓰지 않음)
- 승인된 범위 / 추가 승인이 필요한 행위: `.fullops/config/lint.json` product-test의 `"required": true` 한 줄 삭제와 RSI-95 보고 갱신(D128 승인 범위 안). 그 밖의 lint·시험 설정 변경은 묻는다.
- 상위 의도: 없음
- 담당 repo id / 워크트리 절대경로 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/ops / fullops/ops
- 병합 책임자 / 기본 브랜치: coor / main
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860, run run_fac856e75848

## 현재 상황과 확인 근거

- 1회차 보고(71573bb0): product-test에 `"required": true`와 `paths`(Makefile, go.mod, go.sum, Dockerfile, compose.yaml, cmd/**, internal/**, adapters/**, web/**, mcp/**, orca-plugin/**, scripts/**, deploy/**, db/**, docs/hosts.md)를 더했다. D128 조건(docs/는 hosts.md만)도 반영됐다.
- main은 fullops 2.9.22(`applied_version` 2.9.22, `.fullops/docs/exec-plans/phases/FULLOPS-UPDATE-2.9.22.md`). 2.9.22부터 `kind: test`의 `paths`가 맞으면 코드 확장자 밖 파일만 바뀌어도 실행되고, `paths`가 있고 `required`가 없으면 LINT-002가 나지 않는다. 그래서 `required: true`는 불필요하고 제품 경로가 바뀔 때마다 경고만 더한다.
- adapters 시험 간헐 실패(막힌 포트)는 SAR-MCP-TEST-FLAKE-001로 main에 병합됐다(D131). D128의 "간헐 실패를 먼저 고친다" 조건이 채워졌다.

## 적용 기준과 예외

- `.fullops/guide/lint.md`의 `paths` 안내(2.9.22판). lint 코드 정의도 같은 문서.
- 예외 없음.

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`
- `.fullops/guide/lint.md`의 `paths`·LINT-002 항목
- `.fullops/tasks/RSI-95/qa/report.md`(1회차)

## 해야 할 일과 파일 소유권

- [ ] origin/main(d79b08d9)을 fullops/ops에 병합한다(이미 ddce3b1a로 병합됨, 확인만).
- [ ] `.fullops/config/lint.json` product-test에서 `"required": true` 줄만 지운다. `paths`는 그대로.
- [ ] `.fullops/tasks/RSI-95/qa/report.md`에 2회차 절을 더한다(왜 뺐는지, 검증).

## 완료 기준과 검증

- `lint.json`이 JSON으로 읽히고 product-test에 `required`가 없으며 `paths` 15개가 그대로다.
- 증명: ops 워크트리에서 `fullops lint --from origin/main`이 ERROR 0이고 LINT-002가 없다. 출력 마지막 줄을 보고에 붙인다.
- Makefile만 바꾼 임시 변경(커밋하지 않음)에서 product-test가 실행 대상에 잡히는지 확인할 수 있으면 한 줄로 적는다. 못 하면 못 한 이유를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음(설정 파일 한 줄).

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`.fullops/config/lint.json`, `.fullops/tasks/RSI-95/qa/report.md`.

## 제약·협업·후속

- 범위 밖 수정 금지. 다른 lint 명령·시험 파일은 건드리지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검증한 것과 못 한 것 / 남은 일. 항목당 1~2줄, 상세는 `tasks/RSI-95/qa/report.md`.
