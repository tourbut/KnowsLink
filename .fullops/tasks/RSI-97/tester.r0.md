---
id: handover-tester
title: RSI-97 — development.md의 make test 설명을 Makefile test 묶음과 맞추고 어긋나면 실패하는 대조 시험 더하기
status: draft
updated: 2026-12-10
owner: tester
summary: development.md의 make test 설명을 Makefile test 묶음과 맞추고 어긋나면 실패하는 대조 시험 더하기
key: RSI-97
role: tester
goal: development.md의 make test 설명을 Makefile test 묶음과 맞추고 어긋나면 실패하는 대조 시험 더하기
base: 0316635c46f7eed1bf3bc6ff139841467f8b025a
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-97 — development.md의 make test 설명을 Makefile test 묶음과 맞추고 어긋나면 실패하는 대조 시험 더하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `docs/development.md`의 `make test` 행(123행 근처) 고침, 새 대조 시험 파일 하나(`adapters/src/` 아래 `hosts-reasons.test.ts` 꼴), 그 시험을 `adapters/run-tests.mjs` 목록에 한 줄 추가. 보고서.
- 추가 승인이 필요한 행위: 기존 시험 파일·`Makefile`·다른 문서 변경.
- 새 시험만 더하고 기존 시험은 바꾸지 않으므로 결정 카드 없이 리뷰 뒤 병합한다. 범위 검사가 보호 경로로 잡으면 lead가 카드를 연다.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/tester-2` / `fullops/tester`(main 0316635c를 먼저 병합한다). 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- RSI 레저 RSI-97(`fullops rsi observe RSI-97`): `docs/development.md:123`은 목표 4개, `make -j4`, adapter 시험 파일 14개라고 적는다. main 0316635c의 `Makefile` `test` 묶음은 `-j9`에 목표 9개(`test-go`, `test-adapters`, `test-shell-guard`, `test-autosetup`, `test-plugin-puller`, `test-orca-plugin`, `test-web`, `test-mcp`, `test-claude-mod`)이고 adapters 시험 파일은 27개다.
- 오늘 RSI-90·91·92·94가 묶음을 바꿀 때마다 이 사본이 어긋났다.
- 본보기: `adapters/src/hosts-reasons.test.ts`(문서를 읽어 코드 목록과 대조).

## 해야 할 일

- [ ] `make test` 행에서 바뀌는 숫자(`-j` 값, 파일 수)를 빼고 묶음의 목표 이름 9개를 모두 적는다. 각 목표가 무엇을 도는지 짧게.
- [ ] 대조 시험: 저장소 루트 `Makefile`의 `test:` 묶음 줄에서 `test-*` 목표 이름을 읽어 `docs/development.md`의 `make test` 행에 하나라도 없으면 실패.
- [ ] 새 시험을 `adapters/run-tests.mjs` 목록에 더한다(목록에 없으면 돌지 않는다. RSI-98이 이 빈틈을 따로 고친다).

## 완료 기준과 검증

- `python3 scripts/make.py test`에서 새 대조 시험 통과, exit 0.
- `Makefile` `test` 묶음에 가짜 목표 이름을 임시로 더하면(커밋하지 않음) 그 시험이 실패하고 명령이 0이 아닌 코드로 끝난다. 되돌린 뒤 `git status` 깨끗함.
- `docs/development.md`에 `-j4`와 `14개`가 없다. 기존 시험 무변경.
- `fullops lint --from 0316635c46f7eed1bf3bc6ff139841467f8b025a` ERROR 0, `fullops rsi check RSI-97` 결과. 판정 줄 위주 발췌 5줄 이내.
- 보고: `fullops doc stamp --path tasks/RSI-97/qa/report.md --task RSI-97`로 시작.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

`docs/development.md`(개발 지침 문서의 `make test` 행).

## 기대 산출물

`docs/development.md`, `adapters/src/<새 대조 시험>.test.ts`, `adapters/run-tests.mjs`, `.fullops/tasks/RSI-97/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.
- ops가 곧 RSI-98로 `adapters/run-tests.mjs`를 바꾼다. 이 과제는 목록에 한 줄만 더해 충돌을 작게 둔다.

## 완료 보고

- 브랜치 / SHA: `fullops/tester` / `80004aa32f94`
- 변경 이유: `make test` 설명이 묶음 변경마다 어긋남. 목표 이름 9개를 적고 대조 시험 추가.
- 검토 필요: lint 1회차 `test-adapters` 실패(원인 시험 미특정, 재실행 통과).
- 검증: `make.py test` exit 0, 가짜 목표 시 exit 2, lint ERROR 0, rsi check 위반 0건. 못 한 것: Linux·macOS.
- 스스로 정한 선택: `-j9` 대신 `-j` 값 생략, adapter 병렬 수 `4개씩`은 기본값으로 유지. 되돌리기: 커밋 revert.
- 산출물: [qa/report.md](../tasks/RSI-97/qa/report.md)
- 남은 일: 없음(목록 누락 빈틈은 RSI-98).

처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
