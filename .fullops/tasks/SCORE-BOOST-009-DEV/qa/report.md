---
title: SCORE-BOOST-009-DEV 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [SCORE-BOOST-009-DEV]
summary: "앱이 받는 authorize 거절에 까닭과 다음 할 일을 넣고, 초 경계에서 흔들리는 시험을 고친다"
---

# SCORE-BOOST-009-DEV 검증 보고

## 바꾼 것

- S5 `internal/relay/integration_test.go` `auth_first_atomic_replay_and_rollback`: 만료 시각을 `time.Now().Add(301*time.Second)`에서 `time.Now().Add(peerEnvelopeTTL+time.Minute)`로만 바꿨다. 기대 422는 그대로다.
- S2 `internal/relay/remote_auth.go` `authorizeRefused`: JSON 답에 `authorizeNext` 하나를 `error_description`으로 넣었다. D204대로 네 까닭(invalid_schema, invalid_auth, capacity, unavailable) 모두 같은 글이다. 10분 기다려 다시 연결하고, 그래도 안 되면 앱을 올리고 지운 뒤 웹 안내대로 다시 추가하라는 글이라 넷 모두에 참이다. 코드 `invalid_request`, 상태 400, 브라우저 화면은 그대로다.
- 바꾼 기존 시험은 D204가 허락한 두 줄뿐이다(`connect_refusal_test.go:51` → 지금 58줄, `connect_refusal_integration_test.go:31`). 둘 다 답 전체를 글자 그대로 본다. `TestAuthorizeRefusalByClient`에 RFC 6749 ASCII 검사와, 까닭마다 헤더가 같은지 보는 단언을 더했다.

## S5 원인 확인

- `wire`가 `exp`를 초 단위로 버려 `floor(t0)+301`이 되고, 서버는 `exp.After(now+300s)`로 본다. 서버의 `now`가 `floor(t0)+1`을 넘으면 200이 된다. 여유는 `1-frac(t0)`초였다. 지시서 설명이 맞다.
- 재현(임시 반복, 커밋 안 함): 같은 시험 안에서 초의 0·100·300·500·700·900·990·998·999ms에서 시작해 보냈다. 고치기 전 998ms·999ms가 200, 시험 FAIL.
- 고친 뒤 같은 아홉 자리를 3번 되풀이: 27번 모두 422, 실패 0.

## 같은 모양(한도 + 1초)인 다른 시험, 고치지 않음

- `grants_test.go:221`, `public_text_test.go:151`, `remote_events_scope_test.go:105`, `test_messages_test.go:52`. 넷 모두 같은 고정 `now`를 만료 계산과 판정 함수에 함께 넘기므로 벽시계가 끼지 않아 흔들리지 않는다.

## 검증

- `go test ./internal/relay/`(단위 전체) 통과.
- 통합 `TestPostgresSafety`, `TestConnectRefusalRecoveryHTTP`: 격리 Postgres 17·Redis 8 컨테이너(`kl-score-boost-009-dev-*`)에서 통과. 끝난 뒤 컨테이너와 그 익명 볼륨을 이름으로 지웠다.
- `/mcp`의 `{"error":"invalid_request"}`(`mcp_blackbox_integration_test.go:201-203`)는 다른 주소라 그대로다.
