---
id: handover-ops
title: RSI-45 — 추적 문서의 깨진 상대 링크 398개를 옮겨 간 보관 위치로 고치기
status: draft
updated: 2026-12-10
owner: ops
summary: 추적 문서의 깨진 상대 링크 398개를 옮겨 간 보관 위치로 고치기
key: RSI-45
role: ops
goal: 추적 문서의 깨진 상대 링크 398개를 옮겨 간 보관 위치로 고치기
base: 51e1869732ffea141fc7020dc3c7b39fc7e72659
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-45 — 추적 문서의 깨진 상대 링크 398개를 옮겨 간 보관 위치로 고치기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 추적 `.md` 파일의 상대 링크 대상 경로만 고치기. 추가 승인이 필요한 행위: 파일 삭제·이동, 링크 외 본문 변경, lint·CI 설정 변경, 운영 배포(모두 하지 않는다).
- 상위 의도: 없음(RSI 레저 RSI-45, 원천은 RSI 레저)
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: coor / main

## 현재 상황과 확인 근거

- lead 집계(12-10, base 51e18697): `git ls-files '*.md'`에서 `archive/`·`node_modules/` 경로를 빼고, `http(s):`·`mailto:`·`<`·`/`로 시작하는 링크를 빼고, `](상대경로#앵커)`의 상대경로가 그 문서 폴더 기준으로 없는 것이 398개다.
- 상위: `.fullops/guide/roles/dev.md` 22, `.fullops/docs/operations/transition.md` 20, `.fullops/guide/roles/designer.md` 20, `.fullops/docs/design-docs/module-design.md` 13, `mockups/service-member-ui.md` 11, `roles/tester.md` 11, `design-docs/SAR-UX-ISSUES-002.md` 11.
- 주 원인: QA 보고서가 `docs/evaluations/qa-reports/<X>/`에서 `.fullops/archive/qa-reports/<X>/`(또는 `<X>-test/`)로, 지난 phase 문서와 역할 지침 이력이 보관 폴더로 옮겨졌다. 예: `../evaluations/qa-reports/SAR-UX-ISSUES-002-LANG-VISUAL/report.md` → `.fullops/archive/qa-reports/` 아래에 같은 이름 폴더가 있다. `handovers/to_dev.md` 같은 옛 지시서 경로도 남아 있다.

## 해야 할 일과 파일 소유권

- [ ] 위 집계를 재현하는 스크립트를 `.fullops/local/`(커밋 안 함) 또는 과제 qa 폴더에 두고 전후 개수를 잰다.
- [ ] 깨진 링크마다 대상 파일명을 레포 안에서 찾는다(`git ls-files`). 정확히 한 곳에 있으면 그 문서 기준 상대 경로로 고친다. 앵커(`#...`)는 그대로 둔다.
- [ ] 후보가 여럿이면 폴더 이름(과제 키)까지 같은 것을 고른다. 그래도 정할 수 없거나 없으면 링크를 걷어 글자(`` `옛 경로` ``)로 남기고 바로 뒤에 `(보관 안 됨)`을 적는다.
- [ ] 수정 파일: 깨진 링크가 있는 추적 `.md`만. `archive/` 아래 문서와 `node_modules/`는 건드리지 않는다.

## 완료 기준과 검증

- 같은 집계로 깨진 링크가 10개 이하. 남은 것은 완료 보고에 목록과 이유를 적는다.
- 링크 외 글자 무변경: `git diff --word-diff`에서 바뀐 낱말이 모두 `](...)` 안 경로이거나 위 규칙의 `(보관 안 됨)` 표기여야 한다. 확인 명령과 결과 줄을 증거에 붙인다.
- `fullops lint --from 51e1869732ffea141fc7020dc3c7b39fc7e72659` ERROR 0.
- 증거: `fullops doc stamp --path tasks/RSI-45/qa/report.md --task RSI-45`로 시작해 전후 개수, 남은 링크, word-diff 확인을 적는다.
- `fullops rsi check RSI-45`를 완료 보고 전에 돌려 위반 0을 확인한다.

### UI 작업의 디자인 기준과 검증

해당 없음(문서 링크만 바꾼다).

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음(링크 경로 정정만, front matter `updated`는 lint가 요구할 때만 갱신).

## 기대 산출물

링크를 고친 `.md` 파일들, `.fullops/tasks/RSI-45/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않아도 된다. 쓰면 파일을 나눠 겹치지 않게 한다.
- 파일 이동·삭제·이름 바꾸기는 하지 않는다. 대상이 없다고 새 파일을 만들지 않는다.
- 범위 없는 파괴적 정리는 하지 않는다.
- 변경이 커서 SIZE-002 경고가 나면 링크 경로만 바뀐 기계적 변경이라 나누지 않은 이유를 완료 보고에 적는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-45/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

## 완료 보고 (ops, RSI-45)

- 브랜치 / SHA: `fullops/ops` / `352cfc013d8b` (검사 통과 head).
- 변경 이유: 보관 폴더로 옮겨 간 문서를 가리키던 상대 링크 정정. 경로 정정 353, `(보관 안 됨)` 41, 문서 138개.
- 검토 필요: 남긴 링크 4개를 lead가 고칠지. `SIZE-002` 경고(515줄)는 링크 치환뿐이라 나누지 않았다.
- 검증: 깨진 링크 399→5, 링크 외 변경 0(338줄), lint ERROR 0, `rsi check` 위반 0. 앵커 대상 제목은 확인하지 않았다.
- 선택과 되돌리기: `handovers/to_dev.md`·`to_ops.md`는 inbox로 연결하지 않았다(`done`이 지우는 파일). 전체는 `RSI-45:` 커밋 revert.
- 로그: [검증 보고](../tasks/RSI-45/qa/report.md).
- 남은 일: `guide/roles/designer.md:37,45`, `guide/roles/dev.md:44,74` 4개. 고치면 `rsi check`가 기존 `coor`·과제 키를 누출로 잡는다.
