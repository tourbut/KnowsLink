---
title: RSI-89 검증 보고
status: draft
updated: 2026-12-10
owner: web
tasks: [RSI-89]
summary: inbox.test 백오프 단언의 기준 시각을 status.lastErrorAt으로 바꿔 부하 플레이크 없애기
---

# RSI-89 검증 보고

## 변경

- `adapters/src/inbox.test.ts` 264행: 기준 시각 `Date.now()` → `Date.parse(status.lastErrorAt)`, 앞에 `assert(status.lastErrorAt)` 한 줄 추가. 임계 10000과 다른 단언은 그대로다.

## 단언이 결정적인 근거

- `adapters/src/inbox.ts:268`에서 `lastErrorAt`을 찍고 `:269`에서 `delay = min(300000, 10000·2^failures)`(≥20000)를 정한 뒤, 이 실패 경로에서는 await 없이 `:290` `schedule(delay)` → `:244` `nextPollAt = Date.now() + delay`로 이어진다. 따라서 `nextPollAt − lastErrorAt ≥ 20000 > 10000`이 부하와 무관하게 성립한다. 예전 기준 `Date.now()`는 상태 조회 시각이라 부하로 10초 넘게 늦으면 실패했다.

## 검증

- `npm test`(adapters): all 27 test files passed, `dist/inbox.test.js` PASS(64s).
- `dist/inbox.test.js` 20개 동시 실행: 20/20 통과(종료 코드 0, PASS 줄 20개).
- `fullops lint --from 476489eb`, `fullops rsi check RSI-89`: 아래 절.
