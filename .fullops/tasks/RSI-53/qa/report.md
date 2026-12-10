---
title: RSI-53 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-53]
summary: 연결 실패에서 서버 오류·예상 밖 응답을 인터넷 연결 확인으로 안내하지 않기
---

# RSI-53 검증 보고

## 입력별 사유와 문구

`adapters/src/reasons.ts` `failureOf`. 위 행이 먼저 판정된다. 기존 사유의 순서·문구는 바꾸지 않았다.

| 입력 | 사유 | 문구 요지 (ko / en) |
|---|---|---|
| `relay HTTP 429 agent_rate`, `relay HTTP 409 service_capacity` | `agent_rate`, `service_capacity` | 기존 문구 |
| 승인 뒤 확인 실패(5xx 포함) | `unconfirmed` | 기존 문구 |
| 비공개 폴더 오류, 429, `login expired`, `login cancelled` | `private_folder`, `rate_limited`, `expired`, `cancelled` | 기존 문구 |
| `relay HTTP 5xx` | `server_unavailable` | 서버에 일시적인 문제 / temporary problem |
| 그 밖의 `relay HTTP <상태>` | `unexpected` | 예상하지 못한 응답(HTTP 상태) / unexpected response (HTTP status) |
| JSON 파싱 오류, 빈 응답, 크기 초과, `invalid login response`·`approval`·`credential response` | `unexpected` | 같은 문구, 상태 코드 없음 |
| `relay unreachable`, `TimeoutError`, `TypeError`, 그 밖의 알 수 없는 오류 | `unreachable` | 인터넷 연결 확인 / check your internet connection |

`unexpected` 문구에는 상태 코드만 들어간다. 오류 코드(`invalid_auth`)와 본문은 넣지 않는다.

## 검증

Node v22.22.2, `adapters/`.

- `npm run check` 통과 (prettier, eslint, tsc).
- `npm test` 통과: `all 16 test files passed`.
- 새 시험 `src/failure-reasons.test.ts` (ko·en): `PASS: connect failure reasons for network, 5xx, unexpected and existing codes in ko and en`.
- 기존 시험 케이스는 바꾸지 않았다. `run-tests.mjs`에 새 파일 이름 한 줄만 추가했다.

## 한계

- 로컬 `login.json`·`pending.json`이 깨져 나는 JSON 파싱 오류도 `unexpected`("서버가 예상하지 못한 응답")로 안내된다. 오류 타입만으로는 구분할 수 없다. 이전에는 `unreachable`이었다.
- 실제 relay 5xx 상황의 호스트 화면은 확인하지 않았다. 시험은 `failureOf` 입력 단위다.
- `text.ts`의 수신 상태 `unreachable`(5xx 포함)은 범위 밖이라 그대로다.
