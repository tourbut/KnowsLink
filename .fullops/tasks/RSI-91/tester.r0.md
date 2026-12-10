---
id: handover-tester
title: RSI-91 — web·mcp 자체 시험을 make test 묶음에 더해 lint 게이트가 웹 화면·MCP 서버 결함을 잡게 하기
status: draft
updated: 2026-12-10
owner: tester
summary: web·mcp 자체 시험을 make test 묶음에 더해 lint 게이트가 웹 화면·MCP 서버 결함을 잡게 하기
key: RSI-91
role: tester
goal: web·mcp 자체 시험을 make test 묶음에 더해 lint 게이트가 웹 화면·MCP 서버 결함을 잡게 하기
base: db95883c6908f6260c1da742993bae5c7b900898
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-91 — web·mcp 자체 시험을 make test 묶음에 더해 lint 게이트가 웹 화면·MCP 서버 결함을 잡게 하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `Makefile`에 `test-web`·`test-mcp` 목표를 더하고 `test` 묶음(지금 `-j6`, RSI-90의 `test-orca-plugin` 포함)에 넣는다. `.PHONY` 갱신. 보고서.
- 추가 승인이 필요한 행위: `web/test`·`mcp/src`의 기존 시험 변경, 다른 test·lint 목표 변경, 의존성 추가, `.fullops/fullops.toml` 변경.
- 사람 승인: 시험(CI) 구성 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/tester-2` / `fullops/tester`(main db95883c를 먼저 병합한다). 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- RSI 레저 RSI-91(`fullops rsi observe RSI-91`): web/test 5파일 19건(`node --test test/*.test.js`, node_modules 없이 약 2초), mcp 크레이트 17건(`cargo test --locked`, 툴체인 1.99.1)이 `make test`에 없어 `fullops lint`의 product-test가 web·mcp 결함을 못 잡는다.
- 선행 RSI-90(main 병합)이 같은 방식으로 `test-orca-plugin`을 더했다. 같은 모양(도구가 없으면 건너뜀 안내 한 줄 뒤 통과)을 따른다.

## 해야 할 일

- [x] `test-web`: `web`에서 `node --test test/*.test.js`(Windows `scripts/make.py` 경유에서도 셸 글롭이 풀리는지 확인).
- [x] `test-mcp`: `command -v cargo`가 있으면 `cargo test --locked --manifest-path mcp/Cargo.toml`, 없으면 `skip test-mcp: cargo not on PATH` 한 줄 뒤 exit 0. 빌드 산출물이 추적되지 않는 자리인지(`mcp/target` gitignore) 확인.
- [x] `test` 묶음에 둘을 더하고 `-j` 수를 목표 수에 맞춘다.
- [x] 걸린 시간: `make test` 전체를 바꾸기 전·후로 잰다(cargo 첫 빌드와 두 번째 실행 따로).

## 완료 기준과 검증

- `python3 scripts/make.py test`: web `pass 19 / fail 0`, mcp `17 passed; 0 failed`, exit 0.
- 결함 주입(임시, 커밋하지 않음): `web/src` 한 곳, `mcp/src` 한 곳에 각각 결함을 넣으면 같은 명령이 0이 아닌 코드로 끝난다.
- PATH에서 cargo를 뺀 셸: 건너뜀 안내 한 줄과 함께 exit 0.
- 실행 뒤 `git status`에 새 추적 대상 없음. `web/test`·`mcp/src` 기존 시험 무변경.
- `fullops lint --from db95883c6908f6260c1da742993bae5c7b900898` ERROR 0, `fullops rsi check RSI-91` 결과를 보고에 적는다. 판정 줄 위주 출력 발췌 5줄 이내.
- 보고: `fullops doc stamp --path tasks/RSI-91/qa/report.md --task RSI-91`로 시작.

### UI 작업의 디자인 기준과 검증

해당 없음(시험 구성만).

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`Makefile`, `.fullops/tasks/RSI-91/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다. 결함 주입은 되돌린 뒤 `git status`가 깨끗한지 확인한다.
- 다음 RSI-92(test-autosetup)도 같은 Makefile 자리라 이 과제 병합 뒤 배정한다.

## 완료 보고

- 브랜치 / SHA: `fullops/tester` / 제품 `b25c0bbe` (base `db95883c`).
- 변경 이유: web·mcp 시험이 `make test` 밖이라 lint 게이트가 결함을 못 잡았다. `Makefile`에 `test-web`·`test-mcp` 추가.
- 검토 필요: 시험 구성 변경이라 lead 결정 카드 승인 뒤 병합. `--manifest-path` 대신 `cd mcp`(툴체인 고정 적용).
- 검증: web 19·mcp 17 통과, 결함 주입 2건 exit 2, cargo 없는 PATH exit 0, lint ERROR 0, rsi check 위반 0. Linux 미실행.
- 되돌리기: `git revert b25c0bbe`.
- 산출물·로그: [`tasks/RSI-91/qa/report.md`](../tasks/RSI-91/qa/report.md).
- 남은 일: RSI-92(test-autosetup) 배정, `docs/development.md`의 낡은 `make test` 설명.
