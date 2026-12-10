---
id: handover-tester
title: RSI-90 — test-orca-plugin 조건에 Orca 터미널 확인 추가(Linux GNOME orca 낭독기 오실행 방지)
status: draft
updated: 2026-12-10
owner: tester
summary: test-orca-plugin 조건에 Orca 터미널 확인 추가(Linux GNOME orca 낭독기 오실행 방지)
key: RSI-90
role: tester
goal: test-orca-plugin 조건에 Orca 터미널 확인 추가(Linux GNOME orca 낭독기 오실행 방지)
base: bf72a6fdaf980f7e9b08f8e869676737cc863da8
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# RSI-90 — test-orca-plugin 조건에 Orca 터미널 확인 추가(Linux GNOME orca 낭독기 오실행 방지)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / tester
- 상태: ready (round 1 수정)
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: round 0 완료(da25f31c)의 `Makefile` `test-orca-plugin` 조건 한 줄만. 추가 승인이 필요한 행위: 다른 test·lint 대상 변경, `orca-plugin/src` 변경.
- 사람 승인: 시험(CI) 구성 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/tester-2` / `fullops/tester`. 병합 책임자: coor / main.

## 수정 요청 (lead)

- Linux에서 `orca`는 GNOME 화면 낭독기(`/usr/bin/orca`)일 수 있어, 지금 조건(`command -v orca`)이면 `make test`가 낭독기를 띄운다. 조건을 `[ -n "$$ORCA_APP_VERSION" ] && command -v orca`처럼 Orca IDE 터미널에서만 돌게 바꾼다(그 밖은 지금 건너뜀 안내 그대로).

## 해야 할 일

- [ ] 조건 수정, main(bf72a6fd) 반영.
- [ ] 확인: Orca 터미널에서 `python3 scripts/make.py test-orca-plugin` 10/10, `ORCA_APP_VERSION`을 비운 셸에서 건너뜀 안내 exit 0.

## 완료 기준과 검증

- 위 확인 출력을 보고에 더하고 `fullops lint --from bf72a6fdaf980f7e9b08f8e869676737cc863da8` ERROR 0, `fullops rsi check RSI-90` 결과.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`Makefile`, `.fullops/tasks/RSI-90/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

- 브랜치 / SHA: `fullops/tester` / `143f22a0`.
- 변경 이유: Orca 터미널 밖 Linux의 `orca`는 GNOME 화면 낭독기일 수 있어 `ORCA_APP_VERSION`이 있을 때만 시험을 돌린다.
- 검토 필요: 시험 구성 변경이라 lead 결정 카드와 사람 승인 뒤 병합.
- 검증한 것과 못 한 것: Orca 터미널 10/10, 변수 비우면 건너뜀 exit 0, lint ERROR 0, rsi check 위반 0건. Linux와 `make test` 전체는 미실행.
- 스스로 정한 선택과 되돌리는 방법: 건너뜀 문구는 지시대로 유지. 되돌리기는 `git revert 143f22a0`.
- 산출물·로그 링크: [검증 보고](../tasks/RSI-90/qa/report.md).
- 남은 일: 없음(병합은 lead).

항목당 1~2줄로 쓰고 상세는 `tasks/RSI-90/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
