---
id: handover-tester
title: RSI-94 — Claude mod 시험(adapters/hooks/register.test.ts)을 make test에 묶어 lint 게이트가 전송 승인·차단 회귀를 잡게 하기
status: draft
updated: 2026-12-10
owner: tester
summary: Claude mod 시험(adapters/hooks/register.test.ts)을 make test에 묶어 lint 게이트가 전송 승인·차단 회귀를 잡게 하기
key: RSI-94
role: tester
goal: Claude mod 시험(adapters/hooks/register.test.ts)을 make test에 묶어 lint 게이트가 전송 승인·차단 회귀를 잡게 하기
base: 5318f88c99d19212bffd846b952f50fcba888841
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-94 — Claude mod 시험을 make test에 묶어 lint 게이트가 전송 승인·차단 회귀를 잡게 하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `Makefile`에 `test-claude-mod` 목표를 더하고 `test` 묶음에 넣는다(`.PHONY`, `-j` 수 포함). 임시 폴더를 쓰는 도우미가 필요하면 `scripts/` 아래 새 파일 하나까지. 보고서.
- 추가 승인이 필요한 행위: `adapters/hooks`의 기존 파일 변경, 다른 test·lint 목표 변경, `adapters/scripts/run-tests.mjs`·`tsconfig` 변경, 사용자 Claude 설정(`settings.json`) 변경.
- 사람 승인: 시험(CI) 구성 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/tester-2` / `fullops/tester`(main 5318f88c를 먼저 병합한다). 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- RSI 레저 RSI-94(`fullops rsi observe RSI-94`): `adapters/hooks/register.test.ts`(13건: 세션 연결 전 문자 도구 차단, 전송 승인 대화, 서브에이전트 차단 등)는 `claude plugin test`로만 돈다. Makefile `test` 묶음, `adapters/scripts/run-tests.mjs` 목록, `tsconfig` include 어디에도 없다.
- RSI 실험: hooks 폴더만 담은 임시 폴더로 `claude plugin test`를 돌리면 13 pass 0 fail, 약 6초. adapters 루트로 돌리면 src 시험을 읽기 실패로 세어 실패한다.
- 같은 묶음의 선례: RSI-90(`test-orca-plugin`, 도구 없으면 건너뜀), RSI-91(`test-web`·`test-mcp`), RSI-92(`test-autosetup` 글롭). 모두 main에 병합됨.

## 해야 할 일

- [ ] `test-claude-mod`: `claude` CLI가 있으면 hooks 폴더만 임시 폴더(작업 트리 밖, 끝나면 그 폴더만 지움)에 복사해 `claude plugin test`로 돌리고, 없으면 `skip test-claude-mod: claude CLI not on PATH` 한 줄 뒤 exit 0.
- [ ] 이 실행이 사용자 Claude 설정(`settings.json` 등)을 바꾸지 않는지 실행 전후 해시로 확인한다.
- [ ] `test` 묶음에 더하고 `-j` 수를 맞춘다. `make test` 전·후 시간.

## 완료 기준과 검증

- `python3 scripts/make.py test`: Claude mod 시험 13 pass 0 fail, exit 0.
- `adapters/hooks/register.ts`에 임시 결함(커밋하지 않음)을 넣으면 같은 명령이 0이 아닌 코드로 끝난다.
- PATH에서 claude를 뺀 셸: 건너뜀 안내 한 줄과 함께 exit 0.
- 실행 뒤 `git status`에 새 추적 대상 없음, 사용자 설정 파일 해시 무변경, `adapters/hooks` 기존 파일 무변경.
- `fullops lint --from 5318f88c99d19212bffd846b952f50fcba888841` ERROR 0, `fullops rsi check RSI-94` 결과. 판정 줄 위주 발췌 5줄 이내.
- 보고: `fullops doc stamp --path tasks/RSI-94/qa/report.md --task RSI-94`로 시작.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`Makefile`(필요하면 `scripts/` 도우미 하나), `.fullops/tasks/RSI-94/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다. 임시 폴더는 이 실행이 만든 것만 지운다.
- `claude plugin test`가 시험 안에서 다시 Claude를 부르지 않는지 확인한다(재귀 실행 금지).

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-94/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
