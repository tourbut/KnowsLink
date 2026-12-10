---
id: handover-web
title: SAR-MCP-TEST-FLAKE-001 — make test 전체 실행에서만 나는 adapters mcp.test 간헐 실패(MCP synthetic boundary check failed) 원인을 찾아 고치기
status: draft
updated: 2026-12-10
owner: web
summary: make test 전체 실행에서만 나는 adapters mcp.test 간헐 실패(MCP synthetic boundary check failed) 원인을 찾아 고치기
key: SAR-MCP-TEST-FLAKE-001
role: web
goal: make test 전체 실행에서만 나는 adapters mcp.test 간헐 실패(MCP synthetic boundary check failed) 원인을 찾아 고치기
base: e68ca08a67aa339e787d18d18ddf4ef7ec1dd94d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-TEST-FLAKE-001 — make test 전체 실행에서만 나는 adapters mcp.test 간헐 실패 원인을 찾아 고치기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 원인 조사, `adapters/src/mcp.test.ts`의 실패 원인 출력, 원인이 시험 쪽이면 시험의 대기·자원 처리 수정(기대 값·단언의 뜻은 그대로), 원인이 제품 코드면 그 결함 수정. 보고서.
- 추가 승인이 필요한 행위: 단언·기대 값을 바꾸거나 지우는 것, 시험을 건너뛰게 하는 것, `Makefile`·`.fullops/config/lint.json` 변경(tester RSI-92·ops RSI-95가 그 자리를 다룬다).
- 기존 시험의 선택자·대기값만 바꾸고 기대 값이 그대로인 변경은 쿠어가 대신 승인한다. 그 밖의 기존 시험 변경은 lead가 결정 카드로 사람 승인을 받은 뒤 병합한다.
- 담당 워크트리 / 브랜치: web 역할 워크트리 / `fullops/web`(main e68ca08a를 먼저 병합한다). 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- ops RSI-95 보고(`fullops/ops` 390b6420, `.fullops/tasks/RSI-95/qa/report.md`): `make test` 전체 실행(131초)에서 `FAILED: dist/mcp.test.js` / `MCP synthetic boundary check failed`. 같은 빌드에서 `node dist/mcp.test.js` 단독 실행은 PASS(호스트 환경변수 유무 모두). 원인 미확인.
- `adapters/src/mcp.test.ts:314` `main().catch(() => { console.error("MCP synthetic boundary check failed"); ... })`가 오류를 버려 원인이 로그에 남지 않는다.
- RSI-95(lint `product-test` required)가 병합되면 이 시험이 더 많은 병합에서 게이트로 돈다. 간헐 실패는 worker마다 재실행 비용이 된다.
- 비슷한 선례: RSI-89(`inbox.test`의 부하 의존 단언)와 RSI-78(권한 검사 지연).

## 해야 할 일

- [ ] catch가 실패한 단언·오류를 출력하게 한다(비밀값은 출력하지 않는다).
- [ ] 전체 실행에서 재현: `python3 scripts/make.py test`를 여러 번, 또는 `adapters`의 시험을 동시에 여러 개 띄워 부하를 준다. 실패 지점과 원인(시간 의존·포트·자식 프로세스·환경변수·공유 파일 등)을 찾는다.
- [ ] 원인을 고친다. 고친 뒤 같은 부하 조건에서 20회 이상 실패 0.

## 완료 기준과 검증

- 원인과 근거(실패 출력 발췌)를 보고에 적는다. 재현하지 못했으면 시도한 조건과 횟수, 그리고 출력 보강만 한 상태로 보고한다.
- 고친 뒤 부하 조건 20회 이상 통과, `npm test --prefix adapters` 통과.
- `fullops lint --from e68ca08a67aa339e787d18d18ddf4ef7ec1dd94d` ERROR 0. 판정 줄 위주 발췌 5줄 이내.
- 보고: `fullops doc stamp --path tasks/SAR-MCP-TEST-FLAKE-001/qa/report.md --task SAR-MCP-TEST-FLAKE-001`로 시작.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/mcp.test.ts`(및 원인이 있는 파일), `.fullops/tasks/SAR-MCP-TEST-FLAKE-001/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/SAR-MCP-TEST-FLAKE-001/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 결과

- 브랜치 / SHA: `fullops/web` / 이 보고를 담은 커밋.
- 변경 이유: 시험 서버의 `listen(0)`이 Fetch 금지 포트(이 호스트 동적 범위 1024–15000에 19개)를 받으면 `fetch`가 `bad port`로 거절해 mcp.test redirect 단언(`requests`=1)이 실패한다.
- 검토 필요: 시험 11개 14곳의 bind를 `listenLocal`로 바꿈(기대 값 그대로, 포트 선택만). 쿠어 대신 승인 범위로 판단.
- 검증한 것: 수정 후 부하 20회 중 mcp 19/19 ok(1회는 외부 종료로 결과 없음), `npm test --prefix adapters` 27/27, check 통과. 못 한 것: RSI-95 원 실패의 원문 출력(당시 catch가 버림).
- 스스로 정한 선택: 같은 원인의 다른 시험 10개도 함께 고침, trial-boundaries catch도 오류 출력. 되돌리기는 커밋 revert.
- 산출물: `tasks/SAR-MCP-TEST-FLAKE-001/qa/report.md`.
- 남은 일: trial-boundaries 100ms 스트림 제한의 부하 의존 실패, 외부 프로세스 종료(RSI-97과 같은 모양) 원인 미확인, run-tests.mjs 시작 줄 출력은 후속 후보.
