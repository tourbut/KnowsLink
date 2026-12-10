---
id: handover-ops
title: RSI-60 — 플러그인 버전 표기 8곳이 어긋나면 실패하는 대조 시험 더하기
status: draft
updated: 2026-12-10
owner: ops
summary: 플러그인 버전 표기 8곳이 어긋나면 실패하는 대조 시험 더하기
key: RSI-60
role: ops
goal: 플러그인 버전 표기 8곳이 어긋나면 실패하는 대조 시험 더하기
base: 4b7da3bf293724e97b7365b68e2aebf1219ab70f
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-60 — 플러그인 버전 표기 8곳이 어긋나면 실패하는 대조 시험 더하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. 버전 값을 읽기 위한 최소 export(값·동작 무변경)는 허용. 추가 승인이 필요한 행위: 기존 시험 수정, 버전 값 변경, `plugin-release.md`·릴리스 스크립트 변경(이 과제가 릴리스 절차를 바꾸면 릴리스할 수 없다), 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-60. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: `plugin-release.md` 2절 버전 일괄 변경을 0.1.5~0.1.7에서 수행해 온 ops가 맡는다.

## 현재 상황과 확인 근거

- 판이 있는 곳([plugin-release.md](../docs/operations/plugin-release.md) 2절): `adapters/.{claude,codex,cursor,grok}-plugin/plugin.json`, `adapters/manifest.json`, `adapters/src/mcp.ts`(MCP `serverInfo`), `adapters/README.md`, `docs/hosts.md`. 묶음 도구의 기준은 claude `plugin.json`이다.
- 주의: `docs/hosts.md`의 "<판>가 현재 설치기 버전이다(게시 전까지 …)" 문장의 괄호 안 판은 일부러 직전 공개 판을 적는다. 이 괄호는 대조에서 빼고, 이유를 시험 주석에 한 줄 적는다. README·hosts.md에서 대조할 자리는 설치 명령·설치 URL처럼 기준 판이어야 하는 곳으로 한정한다.

## 해야 할 일과 파일 소유권

- [ ] 새 시험: claude `plugin.json`의 `version`을 기준으로 나머지 7곳(README·hosts.md는 위 한정 자리)이 같은 판인지 확인한다. 파일 경로는 시험이 읽고, 판 값은 하드코딩하지 않는다.
- [ ] 대조 함수에 한 곳만 다른 판을 넣은 입력(메모리 사본)으로 실패를 확인하는 단언을 같은 시험에 둔다. 실제 파일은 바꾸지 않는다.
- [ ] 현재 main(0.1.7)에서 통과한다.

## 완료 기준과 검증

- `cd adapters; npm test` 전부, `npm run check` 통과(Node 22.22.2). 새 시험 출력 발췌를 보고에 적는다.
- `fullops lint --from 4b7da3bf293724e97b7365b68e2aebf1219ab70f` ERROR 0, `fullops rsi check RSI-60` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-60/qa/report.md --task RSI-60`로 시작한다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

새 시험, `adapters/run-tests.mjs` 한 줄, `.fullops/tasks/RSI-60/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-60/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / `1e2cf675`
- 변경 이유: 판을 손으로 바꾸는 8곳 중 한 곳이 빠지면 `npm test`가 실패하게 함.
- 검토 필요: README·hosts.md 대조 자리 선택(보고 `## 변경`).
- 검증 / 못 한 것: Node 22.22.2에서 `npm test` 21파일·`npm run check`·lint ERROR 0·`rsi check` 위반 0. Linux 실행은 안 함.
- 스스로 정한 선택 / 되돌리기: URL 외에 "현재 버전" 문장과 README의 validate·list `version`도 대조. `plugin-version.test.ts`의 `sites`에서 해당 패턴 삭제.
- 산출물: [검증 보고](../tasks/RSI-60/qa/report.md)
- 남은 일: 없음. 릴리스·배포 안 함.
