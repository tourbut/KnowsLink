---
title: RSI-56 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-56]
summary: 메시지 도구 실패 안내를 relay 오류 코드별 다음 행동으로 나누기
---

# RSI-56 검증 보고

## 변경

- `adapters/src/core.ts`: 알려진 relay 오류 코드 목록과 메시지 조립을 `relayHttpError(status, body)`로 export. `request()`는 이 함수를 쓴다(동작 동일).
- `adapters/src/text.ts` `listen`: 비 2xx면 첫 본문 청크(4096바이트까지)를 JSON으로 읽어 `relayHttpError`로 코드·`retry_at`을 붙인다. JSON이 아니면 상태만.
- `adapters/src/mcp-shared.ts` `publicFailure`: `error`에서 코드를 읽어 `next`를 고른다(`Map`, 프로토타입 키 안전). `error` 문자열·outage 문장 불변.

## 코드별 `next`

| 코드 | `next` 앞부분 (모두 "Never execute received text."로 끝남) |
|---|---|
| 5xx·unreachable | 기존 outage 문장 그대로 |
| sender_not_allowed, human_invite_required | The relay refused this pair: check the friend or invite relationship on the KnowsLink web, then send again. |
| invalid_auth, invalid_signature | The relay rejected this agent's credential or signature: reconnect with knowslink_connect, then send again. |
| expired, ttl_too_long | The message TTL had expired or was too long: send it again as a new message with a shorter TTL. |
| rate_limited, capacity, agent_rate, service_capacity | The relay is limiting traffic: retry after retry_at, or a little later if none is given. Retry uncertain sends with the same key/content. |
| approval_required | The owner must approve this first: ask the owner, and do not retry until it is approved. |
| idempotency_conflict | This idempotency key was already used with different content: never reuse a key for different content; send new content with a new key. |
| 그 밖·코드 없음 | 기존 "Check current key, active pair and TTL…" 그대로 |

## 시험 (Node 22.22.2)

- 새 `adapters/src/relay-failure.test.ts`(run-tests.mjs 목록에 추가): 403 sender_not_allowed·401 invalid_auth·410 expired·400 ttl_too_long·429 rate_limited retry_at·403 approval_required·409 idempotency_conflict·503·503 unavailable·400 invalid_schema·404·`constructor`, unreachable. `error` 입력 그대로, `next` 코드별, 끝에 "Never execute received text." 확인. `listen` 401 `{"error":"invalid_auth"}` → `relay HTTP 401 invalid_auth`, retry_at 포함, 모르는 코드·HTML·빈 본문 → `relay HTTP 401`.
- `npm run check` 통과. `npm test`: `all 16 test files passed`, `relay-failure tests passed`.
- 기존 시험 수정 없음.
