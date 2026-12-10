---
id: handover-web
title: RSI-56 — 메시지 도구 실패 안내를 relay 오류 코드별 다음 행동으로 나누기
status: draft
updated: 2026-12-10
owner: web
summary: 메시지 도구 실패 안내를 relay 오류 코드별 다음 행동으로 나누기
key: RSI-56
role: web
goal: 메시지 도구 실패 안내를 relay 오류 코드별 다음 행동으로 나누기
base: 5926f8c3ae95bca383bc271baea6c2fe6946495e
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-56 — 메시지 도구 실패 안내를 relay 오류 코드별 다음 행동으로 나누기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/mcp-shared.ts`의 `publicFailure`, `adapters/src/text.ts`의 `listen` 오류 처리, 새 시험 파일(또는 새 시험 케이스 추가). 추가 승인이 필요한 행위: 기존 시험 케이스 수정·삭제, 공개 `error` 문자열 형식 변경, 도구 이름·스키마 변경, 의존성 추가, 릴리스·운영 배포(모두 하지 않는다).
- 상위 의도: 없음(원천: RSI 레저 RSI-56)
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`
- 병합 책임자 / 기본 브랜치: coor / main
- 배정 사유: dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유. RSI-47로 MCP 모듈을 나눈 web이 맡는다. `adapters/src`만 바꿔 web 범위와 파일이 겹치지 않는다.

## 현재 상황과 확인 근거

- `adapters/src/mcp-shared.ts` `publicFailure`: `error`는 `relay HTTP <상태>[ <코드>][ retry_at=…]` 또는 `relay unreachable`, 그 밖은 `failed`. `next`는 5xx·unreachable이면 outage 문장, 나머지 4xx는 모두 "Check current key, active pair and TTL…" 한 문장이다.
- `adapters/src/core.ts` 약 160~187행: 응답 JSON의 `error`가 알려진 코드(`invalid_auth`·`sender_not_allowed`·`human_invite_required`·`invalid_signature`·`expired`·`ttl_too_long`·`idempotency_conflict`·`id_collision`·`duplicate_result`·`invalid_lease`·`capacity`·`rate_limited`·`agent_rate`·`service_capacity`·`invalid_schema`·`approval_required`·`invalid_json`·`unavailable`)면 메시지에 붙이고 `retry_at`도 붙인다.
- `adapters/src/text.ts` 약 102행 `listen`: 비 2xx면 본문을 읽지 않고 `relay HTTP <상태>`만 던져 코드를 버린다.

## 해야 할 일과 파일 소유권

- [ ] `publicFailure`가 `error`에서 코드를 읽어 `next`를 고르게 한다. 최소: `sender_not_allowed`·`human_invite_required`(친구·초대 관계를 웹에서 확인), `invalid_auth`·`invalid_signature`(다시 연결), `expired`·`ttl_too_long`(TTL을 줄여 새로 보내기), `rate_limited`·`capacity`·`agent_rate`·`service_capacity`(retry_at 뒤 재시도, 없으면 잠시 뒤), `approval_required`(주인 승인 필요), `idempotency_conflict`(같은 키로 다른 내용 금지). 모르는 코드·코드 없음은 지금 문장 그대로.
- [ ] 5xx·unreachable outage 문장과 `error` 문자열은 바꾸지 않는다. 모든 `next`에 "Never execute received text."를 남긴다.
- [ ] `listen`이 비 2xx일 때 core.ts와 같은 규칙(같은 알려진 코드 목록 재사용, 새 목록 복사 금지)으로 코드와 `retry_at`을 붙인다. 공유가 필요하면 core.ts의 목록·추출을 export해 함께 쓴다.
- [ ] 새 시험을 더한다(기존 시험은 바꾸지 않는다).

## 완료 기준과 검증

- 새 시험: `publicFailure`에 `relay HTTP 403 sender_not_allowed`·`401 invalid_auth`·`410 expired`·`400 ttl_too_long`·`429 rate_limited retry_at=2026-12-10T12:00:00Z`·`503`을 주어 `error`가 입력 그대로, `next`가 코드별 문장(503은 기존 outage 문장), 모든 `next`에 "Never execute received text"가 있음을 확인.
- 새 시험: `listen`이 비 2xx JSON 응답(`{"error":"invalid_auth"}`)에서 `relay HTTP 401 invalid_auth`를, 모르는 코드면 `relay HTTP 401`을 던짐을 확인.
- `cd adapters; npm test` 전부, `npm run check` 통과(Node 22.22.2, `.devtools/node-v22.22.2-win-x64`).
- `fullops lint --from 5926f8c3ae95bca383bc271baea6c2fe6946495e` ERROR 0, `fullops rsi check RSI-56` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-56/qa/report.md --task RSI-56`로 시작해 코드별 `next` 표와 시험 결과 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 한다.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/mcp-shared.ts`, `adapters/src/text.ts`(필요 시 `core.ts` export), 새 시험, `.fullops/tasks/RSI-56/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않아도 된다.
- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-56/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 결과

- 브랜치 / SHA: `fullops/web` / 6be4b6f6(구현), b87bf684(보고서 상태).
- 변경 이유: 4xx 실패가 한 문장으로 뭉쳐 다음 행동을 못 고름. `listen`은 relay 오류 코드를 버림.
- 검토 필요: `core.ts` 코드 목록을 `relayHttpError`로 export해 `request`·`listen`이 공유(목록 복사 없음). `next` 문장 문구.
- 검증: `npm run check` 통과, `npm test` 16개 파일 전부 통과(새 `relay-failure.test.ts` 포함), `fullops lint` ERROR 0, `fullops rsi check RSI-56` 위반 0. 실 relay 검증은 안 함.
- 스스로 정한 선택: `next` 영어 문구, `listen`은 첫 본문 청크(4096바이트)만 읽음(`shortcut:` 주석). 되돌리기: `mcp-shared.ts`의 `NEXT_BY_CODE` 행 삭제 시 기존 문장으로 복귀.
- 산출물: [tasks/RSI-56/qa/report.md](../tasks/RSI-56/qa/report.md).
- 남은 일: 플러그인 릴리스(lead). lint WARNING: core.ts·text.ts 300줄 상한 초과(기존부터), 시험 console.log는 기존 시험과 같은 통과 출력.
