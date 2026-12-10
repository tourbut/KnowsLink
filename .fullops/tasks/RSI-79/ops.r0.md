---
id: handover-ops
title: RSI-79 — make lint의 독립 그룹을 -j로 함께 돌려 product-lint 시간 줄이기(검사 집합·실패 판정 무변경)
status: draft
updated: 2026-12-10
owner: ops
summary: make lint의 독립 그룹을 -j로 함께 돌려 product-lint 시간 줄이기(검사 집합·실패 판정 무변경)
key: RSI-79
role: ops
goal: make lint의 독립 그룹을 -j로 함께 돌려 product-lint 시간 줄이기(검사 집합·실패 판정 무변경)
base: 338a1633f0f6a95f6ca3f59a670e647edbf3ac53
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-79 — make lint의 독립 그룹을 -j로 함께 돌려 product-lint 시간 줄이기(검사 집합·실패 판정 무변경)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `Makefile`의 `lint:` 대상 한 곳. `lint-go`·`lint-adapters`·`lint-config`의 명령은 바꾸지 않는다. 추가 승인이 필요한 행위: 검사 명령·대상 추가·삭제, `.fullops/config/lint.json` 변경, `test` 대상 변경, 릴리스·운영 배포.
- 사람 승인: Makefile(CI) 변경이라 lead가 완료 보고 SHA로 결정 카드를 열고 쿠어 승인 뒤 병합한다. worker는 승인을 기다리지 않고 보고까지 한다.
- 원천: RSI 레저 RSI-79. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- `Makefile` 8행 `lint: lint-go lint-adapters lint-config`는 make가 차례로 돈다(product-lint 약 98초). `test:`(29~30행)는 이미 `$(MAKE) -j5 --output-sync=target …`이다.
- 세 그룹이 같은 산출물(예: `adapters/dist`, `node_modules`)을 동시에 쓰는지 먼저 확인한다. 겹치면 함께 돌리지 말고 그 사실을 보고한다.

## 해야 할 일과 파일 소유권

- [ ] `lint:`를 `test:`와 같은 꼴(`$(MAKE) -j3 --output-sync=target lint-go lint-adapters lint-config`)로 바꾼다.
- [ ] 측정: 바꾸기 전후 같은 기계에서 `make lint` 각 2회 시간(또는 `fullops lint` result.json의 product-lint seconds)을 보고에 적는다.
- [ ] 실패 판정: 임시로 gofmt 위반 파일을 만들어 `make lint`가 0이 아닌 코드로 끝나는지 확인하고 임시 파일은 지운다(커밋하지 않는다). 다른 그룹 하나도 같은 방법이 쉬우면 확인한다.

## 완료 기준과 검증

- 같은 검사 명령이 모두 실행됨(출력 비교), 실패 시 비0 종료, 시간 30% 넘게 감소(못 미치면 값과 이유).
- `fullops lint --from 338a1633f0f6a95f6ca3f59a670e647edbf3ac53` ERROR 0, `fullops rsi check RSI-79` 결과를 보고에 적는다(보호 경로 위반이 나오면 그대로 보고한다).
- 증거: `fullops doc stamp --path tasks/RSI-79/qa/report.md --task RSI-79`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`Makefile`, `.fullops/tasks/RSI-79/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 임시 위반 파일 외 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-79/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 77c4043c26437ee90e7bf04e42b688e072daf856(코드). 보고 갱신 커밋이 뒤에 붙는다.
- 변경 이유: `make lint` 세 그룹을 `-j3`로 함께 돌려 평균 28.0초에서 14.7초로 줄였다(48%).
- 검토 필요: Makefile(CI) 변경이므로 쿠어 승인 뒤 병합한다.
- 검증한 것과 못 한 것: Windows에서 시간, 출력 비교, gofmt·prettier 위반 시 rc=2, lint ERROR 0, rsi check 위반 0건을 확인했다. Linux에서는 실행하지 않았다.
- 선택과 되돌리는 방법: 삭제 금지 규칙 때문에 위반 파일을 새로 만들지 않고 추적 파일에 덧붙였다 되돌렸다. 변경은 커밋 revert로 되돌린다.
- 산출물·로그: [검증 보고](../tasks/RSI-79/qa/report.md), `D:/workspace/KnowsLink/.devtools/rsi79/`.
- 남은 일: 쿠어 승인과 병합.
