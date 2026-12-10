---
id: handover-web
title: RSI-66 — knowslink_status에 실행 중인 플러그인 판 보이기
status: draft
updated: 2026-12-10
owner: web
summary: knowslink_status에 실행 중인 플러그인 판 보이기
key: RSI-66
role: web
goal: knowslink_status에 실행 중인 플러그인 판 보이기
base: 4093a4bebc97b34cf6ddfbff1b0ab79fa5aca1fc
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-66 — knowslink_status에 실행 중인 플러그인 판 보이기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/mcp-connect.ts`의 `knowslink_status`(필요하면 `mcp-shared.ts`의 결과 도우미, `mcp.ts`의 serverInfo 판을 한 곳에서 읽게 하는 최소 변경), 도구 description 한 구절, 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. 추가 승인이 필요한 행위: 기존 시험 수정(특히 RSI-60 `plugin-version.test.ts`), status의 기존 필드 변경·삭제, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-66. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: MCP 도구 모듈을 RSI-47·56·63에서 다룬 web. dev 인박스는 보류 과제 점유.

## 현재 상황과 확인 근거

- 판의 글자 그대로는 `adapters/src/mcp.ts` 27행 serverInfo `{ name: "knowslink", version: "0.1.8" }` 한 곳(묶음 도구 기준은 claude `plugin.json`). `knowslink_status`(mcp-connect.ts 약 155~196행)는 held·trial·synthetic이면 `result(...)`, public-node면 `trialResult({...})`를 돌려주고 판이 없다.
- RSI-60 시험 `plugin-version.test.ts`가 `mcp.ts`에서 `name: "knowslink", version: "X"` 꼴을 찾는다. 이 꼴을 깨거나 판 글자를 새 곳에 하나 더 두면 릴리스마다 고칠 곳이 늘거나 그 시험이 실패한다.

## 해야 할 일과 파일 소유권

- [ ] 판 글자는 지금처럼 한 곳에만 둔다(새 글자 사본 금지). 예: serverInfo 객체를 상수로 export하고 status가 그 값을 쓴다 — 단 `plugin-version.test.ts`가 찾는 글자 꼴이 그대로 남아야 한다. 순환 import가 생기면 상수를 `mcp-shared.ts`로 옮기고 `mcp.ts`가 그것을 쓴다(이 경우 시험이 찾는 꼴이 그 파일로 옮겨 가면 기존 시험 수정이 필요하므로, 그 길은 택하지 않는다). 택한 방법을 보고에 적는다.
- [ ] held·trial·synthetic·public-node 모든 `knowslink_status` 결과에 `version`을 더한다. 기존 필드는 그대로.
- [ ] description에 판을 돌려준다는 구절을 더한다.
- [ ] 새 시험: 각 상태의 status 결과 `version`이 claude `plugin.json`의 `version`과 같음을 확인(가능한 상태만, 못 돌리는 상태는 이유를 적는다).

## 완료 기준과 검증

- `cd adapters; npm test` 전부(RSI-60 시험 포함), `npm run check` 통과(Node 22.22.2).
- `fullops lint --from 4093a4bebc97b34cf6ddfbff1b0ab79fa5aca1fc` ERROR 0, `fullops rsi check RSI-66` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-66/qa/report.md --task RSI-66`로 시작해 시험 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 한다.

## 갱신할 산출물

없음(도구 문서에 status 필드 표가 있으면 한 구절만 맞춘다).

## 기대 산출물

`adapters/src/mcp-connect.ts`(필요 시 `mcp.ts`), 새 시험, `.fullops/tasks/RSI-66/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-66/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 완료 보고 (web, 2026-12-10)

- 브랜치 / SHA: `fullops/web` / 3a770dee(보고 커밋은 그 뒤).
- 변경 이유: 실행 중인 MCP process가 어느 플러그인 판인지 `knowslink_status`로 바로 보이게 한다.
- 방법: `mcp.ts`의 serverInfo를 `const info`로 두고 `registerConnectTools(s, info.version)`로 넘김. 판 글자 한 곳 유지, 순환 import 없음, RSI-60 시험 꼴 그대로. 4개 상태 모두 `version` 추가, 기존 필드 불변.
- 검토 필요: 없음(기존 시험 수정 없음, `registerConnectTools` 호출처는 `mcp.ts` 하나).
- 검증한 것과 못 한 것: `npm test` 24개 전부, `npm run check` 통과, lint ERROR 0, `rsi check` 위반 0. Node 22.22.2는 이 기계에 없어 24.13.0으로 돌림. 연결 폴더가 있는 public-node(`me`/`contacts`)는 같은 return이라 따로 안 돌림.
- 스스로 정한 선택과 되돌리는 방법: README 재시작 확인 절에 "`version`이 설치한 판인지" 한 구절 추가. 되돌리려면 그 구절만 지운다.
- 산출물: [qa/report.md](../tasks/RSI-66/qa/report.md). 남은 일: 없음(릴리스는 lead).
