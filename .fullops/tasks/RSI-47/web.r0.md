---
id: handover-web
title: RSI-47 — adapters/src/mcp.ts를 도구 묶음별 모듈로 나눠 각 500줄 이하로(동작 무변경)
status: draft
updated: 2026-12-10
owner: web
summary: adapters/src/mcp.ts를 도구 묶음별 모듈로 나눠 각 500줄 이하로(동작 무변경)
key: RSI-47
role: web
goal: adapters/src/mcp.ts를 도구 묶음별 모듈로 나눠 각 500줄 이하로(동작 무변경)
base: 51e1869732ffea141fc7020dc3c7b39fc7e72659
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-47 — adapters/src/mcp.ts를 도구 묶음별 모듈로 나눠 각 500줄 이하로(동작 무변경)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/mcp.ts`와 새 `adapters/src/*.ts` 모듈. 추가 승인이 필요한 행위: 기존 시험 파일 변경, 도구 이름·스키마·응답 변경, 의존성 추가, 빌드·번들 설정(`package.json` scripts) 변경, 릴리스·운영 배포(모두 하지 않는다).
- 상위 의도: 없음(원천: RSI 레저 RSI-47)
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`
- 병합 책임자 / 기본 브랜치: coor / main
- 배정 사유: 본래 dev 범위이나 dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유하고 ops는 RSI-45 진행 중이다. `adapters/src`만 바꿔 web 범위(`web/`·`/web/api`)와 파일이 겹치지 않는다.

## 현재 상황과 확인 근거

- `adapters/src/mcp.ts` 953줄(상한 500). 플러그인 MCP 서버의 진입점이며 `bundle:plugin`이 이 파일을 `dist/plugin.js`로 묶는다. 모듈 최상위에 `process.env` 읽기와 서버 기동 부작용이 있다.
- 구성(base 기준 줄): 이벤트 스트림(58~222), 소유자 승인·elicit(224~305), 자동 수신·codex 세션(307~349), 결과 도우미와 연결 상태(350~425), `build()`의 도구 등록 11개(426~868: `knowslink_connect`·`connect_status`·`status`·`pull_once`·`test_send`·`test_receive`·`text_send`·`text_receive`·`text_receipt`·`session` 등), 오류 변환과 기동(869~953).
- 이미 있는 선례: `adapters/src/orca-mcp.ts`의 `registerOrcaTools(server, …)`가 도구 묶음을 따로 등록한다. 같은 형태를 따른다.
- 시험은 `mcp.ts`를 직접 import하지 않고 빌드 산출을 프로세스로 띄워 확인한다.

## 해야 할 일과 파일 소유권

- [x] 나누기 전 도구 목록 기준을 뜬다: 빌드한 서버에 MCP `tools/list`를 보내 `name`·`inputSchema`(·`description`)를 정렬 없이 JSON으로 직렬화해 `.fullops/tasks/RSI-47/qa/tools-before.json`에 저장한다. 스크립트는 `.fullops/tasks/RSI-47/qa/`에 둔다.
- [x] 도구 등록을 묶음별 모듈로 옮긴다(예: 연결·상태, 시험 메시지, 텍스트 송수신, 세션). 각 모듈은 `registerXTools(server, deps)` 꼴로 `build()`가 같은 순서로 부른다. 공유 도우미(`result`·`status`·`named` 등)는 필요한 곳에서 import한다.
- [x] 이벤트 스트림·승인 부분이 여전히 크면 별도 모듈로 옮긴다. 최상위 부작용(환경 읽기, 기동)은 `mcp.ts`에 남겨 진입점 동작을 그대로 둔다.
- [x] 등록 순서·문구·스키마를 그대로 옮긴다. 리팩터 중 동작 수정은 하지 않는다(발견한 결함은 완료 보고 남은 일에 적는다).

## 완료 기준과 검증

- `mcp.ts`와 새 모듈이 각각 500줄 이하(`(Get-Content f).Count` 또는 `wc -l`).
- 나눈 뒤 같은 스크립트로 뜬 `tools-after.json`이 `tools-before.json`과 바이트 단위로 같다(해시 두 줄을 증거에 붙인다).
- `cd adapters; npm test` 전부 통과, `npm run lint`·`npm run format:check` 통과(정의돼 있으면).
- `fullops lint --from 51e1869732ffea141fc7020dc3c7b39fc7e72659` ERROR 0.
- `fullops rsi check RSI-47` 위반 0(기존 시험 파일 무변경).
- 증거: `fullops doc stamp --path tasks/RSI-47/qa/report.md --task RSI-47`로 시작해 줄 수 표, 해시 비교, 시험 결과 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음(UI 없는 플러그인 서버 리팩터).

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 판단한다.

## 갱신할 산출물

`.fullops/docs/design-docs/module-design.md`에 adapters MCP 모듈 구성이 적혀 있으면 새 파일 구성으로 고친다. 없으면 없음.

## 기대 산출물

`adapters/src/mcp.ts`(조립·기동), 새 `adapters/src/mcp-*.ts` 모듈, `.fullops/tasks/RSI-47/qa/`(report.md, tools-before/after.json, 직렬화 스크립트).

## 제약·협업·후속

- 하위 에이전트는 쓰지 않아도 된다.
- `dist/`는 빌드 산출이라 커밋 규칙을 레포 관례대로 따른다(추적 중이면 함께 갱신, 아니면 손대지 않는다).
- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-47/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 결과

- 브랜치 / SHA: `fullops/web` / `91f246d6`
- 변경 이유: `mcp.ts` 955줄 → 진입점 113줄 + `mcp-shared`·`mcp-events`·`mcp-approval`·`mcp-receive`·`mcp-connect`·`mcp-trial`·`mcp-text`(각 91~193줄). 공유 가변 상태는 `mcp-shared.ts`의 `state` 객체로 모았다.
- 검토 필요: `busy`·`login`·`auto` 등 모듈 `let`을 `state.*` 속성으로 바꾼 부분(의미 동일, 기계적 치환).
- 검증한 것: 분리 전후 `tools/list`(default·codex·orca 세 환경) SHA-256 동일, `npm run check`·`npm test` 14개 통과(Node 22.22.2). 못 한 것: 2026-07-28 `events/*` 직렬화 비교(기존 시험으로 대신).
- 스스로 정한 선택: 하위 에이전트 없이 직접 분리(모듈 간 결합이 커서 나눌 수 없음). 되돌리기: `git revert 91f246d6`.
- 산출물: [QA 보고](../tasks/RSI-47/qa/report.md), [D10 RSI-47 절](../docs/design-docs/module-design.md).
- 남은 일: 시스템 Node 24로는 `adapters` `npm ci`가 `engines`에 막힌다(검증은 `.devtools` Node 22). 리팩터 중 발견한 결함 없음.
