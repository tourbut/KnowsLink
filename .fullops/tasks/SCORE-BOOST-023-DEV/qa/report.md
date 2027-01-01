---
title: SCORE-BOOST-023-DEV QA 보고
status: draft
updated: 2027-01-01
owner: dev
summary: "읽지 못한 연결 본문에 글이 붙고, relayDetail이 안내된 시각을 보인다. 두 시험 모두 고치기 전 실패, 고친 뒤 통과"
---

# SCORE-BOOST-023-DEV QA 보고

기준 4a3dd626. 테스트 레벨 lite, 도커 없음.

## 바뀐 것

1. `internal/relay/capacity.go`: 입장이 본문을 읽지 못한 답(8KB 초과 등)이 `bodyUnread`→`admissionBody`를 지난다. `/v1/connect/*`는 `invalid_json`에 `error_description`(connectUnreadable)이 붙고, 다른 주소는 `respond`와 바이트까지 같다(OAuth 글 표에 `invalid_json`이 없다). 상태 코드·오류 코드는 그대로.
2. `adapters/src/core.ts` `relayDetail`: 메시지 끝 `retry_at=…`(이미 `/^[0-9TZ:.-]+$/`를 지난 값)이 있으면 `[code] 글 (2026-10-27 01:02 UTC)`. 시각 꼴은 `reasons.ts`와 같은 `utcTime` 하나를 쓴다. 시각이 없으면 글은 전과 같다.
   - 부르는 자리: `reasons.ts` `failureOf`(unconfirmed·unexpected의 `told`)와 `connect.ts` CLI. `agent_rate`·`rate_limited` 실패는 relayDetail을 부르기 전에 자기 시각으로 돌아가므로 시각이 두 번 보이는 자리는 없다.
3. nit: `remote_auth.go`의 `agentRefused` 변수 `r`→`ar`.

## 021 1c 표

SCORE-BOOST-021-DEV 1c 표 26행 "입장 본문 읽기 실패 … `/v1/connect/*` → `connectUnreadable`"의 입장 쪽은 이 과제로 이제 맞다(`device.go` `invalid_json` 주석 포함). 53행(8 KB 초과 폼 POST는 JSON 그대로)도 그대로다.

## 검증

- `TestAdmissionRefusalsSayNextStepOnlyWhileConnecting`: `/v1/connect/*` 다섯 곳에 읽지 못한 본문 길을 더하고, `/v1/send` `/mcp` `/files/` `/owner` `/install` OAuth 네 곳은 `respond`와 코드·바이트가 같음을 본다.
- `failure-reasons.test.ts`: 승인된 시도의 429 `rate_limited`에 시각이 글 뒤에 한 번, 검사를 못 지난 값은 안 보임(ko/en).
- 고치기 전 코드에서 둘 다 실패: Go `/v1/connect/start map[error:invalid_json]`, TS 끝 문자열 불일치.
- `go test ./internal/relay` ok, `npm test --prefix adapters` 30개 통과. 기존 기대 값 변경 없음.
- 로그: `D:/workspace/KnowsLink/.devtools/score-boost-023-dev/`
