---
id: handover-tester
title: RSI-90 — orca-plugin 자체 시험을 make test에 묶어 lint 게이트가 플러그인 결함을 잡게 하기
status: draft
updated: 2026-12-10
owner: tester
summary: orca-plugin 자체 시험을 make test에 묶어 lint 게이트가 플러그인 결함을 잡게 하기
key: RSI-90
role: tester
goal: orca-plugin 자체 시험을 make test에 묶어 lint 게이트가 플러그인 결함을 잡게 하기
base: eb543c42da9465ef6b03267a6dce712eacd78746
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-90 — orca-plugin 자체 시험을 make test에 묶어 lint 게이트가 플러그인 결함을 잡게 하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `Makefile`에 `test-orca-plugin` 대상을 더하고 `test` 묶음의 목록과 `.PHONY`에 그 이름을 더하기(`-j` 값은 그대로 두거나 묶음 수에 맞춰 1 올림). `orca` CLI가 PATH에 없으면 건너뜀 안내 한 줄을 내고 0으로 끝난다. 추가 승인이 필요한 행위: 다른 test·lint 대상 변경, `orca-plugin/src`의 시험·코드 변경.
- 사람 승인: 시험(CI) 구성 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다. worker는 보고까지 한다.
- 협업: ops가 같은 시각에 SAR-FASTSHIP-001-OPS로 Makefile lint·test 시간을 줄이는 중이다. 이 과제는 대상 하나와 목록 한 단어만 더해 충돌을 작게 한다. 이 시험이 `make test` 전체 시간을 얼마나 늘리는지(전후 초) 보고에 적는다.
- 원천: RSI 레저 RSI-90. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/tester`(없으면 dispatch가 만든다) / `fullops/tester`. 병합 책임자: coor / main.

## 해야 할 일

- [ ] `test-orca-plugin:` 대상(`orca plugin test orca-plugin --json` 또는 그 폴더에서 `orca plugin test . --json`, 실패면 0이 아닌 코드).
- [ ] 확인(커밋하지 않음): `python3 scripts/make.py test` 출력에 orca-plugin 10건 통과, `orca-plugin/src/worker.ts`에 일부러 결함을 넣으면 같은 명령이 실패, 되돌린 뒤 `git status`에 변경 없음, PATH에서 orca를 뺀 실행이 건너뜀 안내와 함께 통과.

## 완료 기준과 검증

- 위 확인 출력 발췌, `fullops lint --from eb543c42da9465ef6b03267a6dce712eacd78746` ERROR 0, `fullops rsi check RSI-90` 결과.
- 증거: `fullops doc stamp --path tasks/RSI-90/qa/report.md --task RSI-90`로 시작하고 끝낼 때 `--status review`를 붙인다.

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

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-90/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/tester` / `50894b21` (`Makefile`만).
- 변경 이유: orca-plugin 자체 시험 10건이 `make test`에서 실패를 잡게 함.
- 검토 필요: 시험(CI) 구성 변경이라 lead 결정 카드 승인 뒤 병합.
- 검증한 것 / 못 한 것: 통과·결함 주입 실패·orca 없는 PATH 건너뜀 확인 / Linux·구버전 Orca 미확인.
- 선택 / 되돌리기: `-j5`→`-j6`, `--json` / `git revert 50894b21`.
- 산출물·로그: [report.md](../tasks/RSI-90/qa/report.md).
- 남은 일: Linux에서 bare `orca`가 GNOME 낭독기일 위험의 후속 여부 판단.
