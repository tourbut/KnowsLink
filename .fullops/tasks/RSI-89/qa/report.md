---
title: RSI-89 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-89]
summary: inbox.test 백오프 단언의 기준 시각을 status.lastErrorAt으로 바꿔 부하 플레이크 없애기
---

# RSI-89 검증 보고

## 변경

- `adapters/src/inbox.test.ts` 264행: 기준 시각 `Date.now()` → `Date.parse(status.lastErrorAt)`(Prettier가 3줄로 감쌌다). 임계 10000과 다른 단언은 그대로다. 존재 단언은 넣지 않았다: `lastErrorAt`이 없으면 `Date.parse(undefined)`가 NaN이라 비교가 거짓이 되어 같은 단언이 실패한다.

## 단언이 결정적인 근거

- `adapters/src/inbox.ts:268`에서 `lastErrorAt`을 찍고 `:269`에서 `delay = min(300000, 10000·2^failures)`(≥20000)를 정한 뒤, 이 실패 경로에서는 await 없이 `:290` `schedule(delay)` → `:244` `nextPollAt = Date.now() + delay`로 이어진다. 따라서 `nextPollAt − lastErrorAt ≥ 20000 > 10000`이 부하와 무관하게 성립한다. 예전 기준 `Date.now()`는 상태 조회 시각이라 부하로 10초 넘게 늦으면 실패했다.

## 검증

- `npm test`(adapters): all 27 test files passed, `dist/inbox.test.js` PASS(64s).
- `dist/inbox.test.js` 20개 동시 실행: 20/20 통과(종료 코드 0, PASS 줄 20개).
- `fullops lint --from 476489eb`, `fullops rsi check RSI-89`: 아래 절.
- 재실행(Prettier 정리 뒤 동일 논리) 20개 동시: 16/20 통과. 실패 4건은 모두 264행이 아닌 다른 지점이다: `inbox.test.ts:476` `wait(... "uncertain")` 타임아웃(wake gateway `reset` 경로, `wait`는 300회 폴링). 264행 단언 실패는 두 번의 40회 실행에서 0건이다.
- 별도 플레이크(`uncertain` 대기)는 이 과제 범위(264행만) 밖이라 고치지 않았다. 후속 RSI 후보로 남긴다.

## lint·RSI 검사

- `fullops lint --from 476489eb`: 통과, head 98327f76, ERROR 0 / WARNING 1(SIZE-001 inbox.test.ts 648줄, 이전 646 — Prettier 줄바꿈 2줄).
- `fullops rsi check RSI-89`: 기존 시험 변경 위반 1건(`adapters/src/inbox.test.ts`) — 승인된 범위의 예상 위반이다. lead가 결정 카드로 승인한다.

## 선택과 되돌리기

- 존재 단언 한 줄은 허용됐지만 NaN 비교로 같은 보장이 나와 넣지 않았다. 되돌리기: 264행 앞에 `assert(status.lastErrorAt);`를 더한다.
- 참고: 보고만 바꾼 커밋 bbe7dc63의 첫 lint에서 `dist/connect-simple.test.js`가 한 번 실패했고 같은 head 재실행은 통과했다. 이 과제 변경과 무관한 별도 플레이크다.
