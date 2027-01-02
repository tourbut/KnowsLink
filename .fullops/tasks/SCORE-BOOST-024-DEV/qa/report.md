---
title: SCORE-BOOST-024-DEV 검증 보고
status: draft
updated: 2027-01-01
owner: dev
tasks: [SCORE-BOOST-024-DEV]
summary: 연결 거절의 호출 자리를 지키는 시험과 로컬 앱 시각 표시 바로잡기
---

# SCORE-BOOST-024-DEV 검증 보고

리뷰 `SCORE-BOOST-023-DEV/reviews/5d96c2f004d1`의 발견 1~4를 메웠다. 서버 코드와 전부터 있던 기대 값은 그대로다.

## 바꾼 것

1. `connect_refusal_integration_test.go`: `TestConnectRefusalRecoveryHTTP`가 실제 `s.Handler()`로 8 KB 폼을 `/v1/connect/start`에 보내 `invalid_json`과 `connectNext["invalid_json"]`를 본다. 입장이 DB 트랜잭션을 먼저 거쳐 DB 없는 단위 시험으로는 닿지 않아 통합 시험에 넣었다.
2. `core.ts` `relayDetail`: 시각은 글이 시각을 말하는 `rate_limited`·`agent_rate`에만 붙는다. `capacity`에는 붙지 않는다.
3. `core.ts` `relayHttpError`: `retry_at`은 `YYYY-MM-DDTHH:MM`(초·소수 초는 있어도 없어도)에 `Z`로 끝날 때만 실린다. `1`, `-05:00` 같은 꼴은 빠진다. 서버의 세 곳(capacity.go 344·393, device.go 153)은 모두 RFC 3339 UTC(`Z`)다. `inbox.ts`·`mcp-shared.ts`의 `[0-9TZ:.-]+`, `reasons.ts`의 `\S+`는 더 좁은 값을 그대로 받는다.
4. `module-design.md:153`: 마침표를 넣고 위 2·3을 한 줄로 적었다.

## 검증

- `node dist/failure-reasons.test.js`(고치기 전 core.ts) → AssertionError로 실패. 소수 초(보임), `1`·`-05:00`·`capacity`(안 보임) 경우를 더했다.
- `node dist/failure-reasons.test.js`(고친 뒤) → PASS
- `go test -tags integration -run 'TestConnectRefusalRecoveryHTTP$' ./internal/relay`(326행을 `respond`로) → FAIL `422 {"error":"invalid_json"}`; 되돌린 뒤 → ok
- `go test ./internal/relay` → ok; `npm test --prefix adapters` → all 30 test files passed
- `fullops lint --from e07065e7` → 통과(ERROR 0, WARNING 1: core.ts 412줄, 전부터 300 초과)
- 증거 폴더: `D:/workspace/KnowsLink/.devtools/score-boost-024-dev/`. 컨테이너 `kl-score-boost-024-dev-pg`·`-redis`는 `docker rm -f -v`로, 받은 `redis:7-alpine`은 지웠다.

## 남은 일

- 시각을 분으로 올리는 것(발견 2의 앞부분)은 쿠어의 답을 기다린다.
