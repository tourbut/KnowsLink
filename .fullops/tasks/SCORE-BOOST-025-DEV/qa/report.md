---
title: SCORE-BOOST-025-DEV 검증 보고
status: draft
updated: 2027-01-02
owner: dev
tasks: [SCORE-BOOST-025-DEV]
summary: "authorize JSON 거절 글에 까닭 넷을 나란히 넣고, 로그인하는 앱의 입장 429를 JSON으로, D217 가·나(503·422)는 주인의 허락(D217)으로 넣고 기존 시험 세 자리를 글자 그대로 맞췄다. 1c 표 30칸 중 남긴 2칸은 사람에게 생기지 않는 자리다"
---

# SCORE-BOOST-025-DEV 검증 보고

상태 값과 `error` 값은 바꾸지 않았다. 커밋은 둘이다: `c8e0b58b`(1번·다·안내·문서), `22ae6569`(D217 가·나, 빼기 쉽게 따로). D217 허락 뒤 기존 시험 세 자리를 따로 맞췄다.

## 1c 표 (고치기 전 → 뒤)

칸: ○ 까닭과 할 일이 있다, △ 할 일만, × 없음. 등록·토큰 칸은 `/.well-known/oauth-*`도 같다. 근거의 줄은 `internal/relay/` 기준, 시험은 `connect_refusal_test.go`.

| 거절 | authorize 화면 | authorize JSON | 등록 JSON | 토큰 JSON | 기기 연결 화면 | 기기 연결 JSON |
|---|---|---|---|---|---|---|
| 처리기 거절 | ○ `authorizeRefused` 까닭별(`TestAuthorizeRefusalByClient`) | △ → ○ `authorizeNext` 까닭 넷을 나란히(1번) | ○ `oauthNext`(`TestOAuthRefusalSaysCauseAndNextStep`) | ○ 같음 | ○ `TestConnectScreenStopsFitTheirPlace`, `TestConnectStopsSayWhyAndWayOn` | ○ `connectNext`(`TestConnectJSONRefusalSaysCauseAndNextStep`) |
| 입장 503 저장소 멈춤 | ○ `storeStopped`(`TestStoppedStoreAnswersHTTP`) | × → ○ `oauthNext["unavailable"]`(가, D217) | ○ SCORE-BOOST-021 | ○ 같음 | ○ `storeStopped` | ○ `connectNext` |
| 입장 429 capacity | ○ 동시 처리 한도 화면 | × 화면 → ○ JSON `capacity`(다) | × 화면 → ○ JSON(다) | × 화면 → ○ JSON(다) | ○ 같은 화면 | ○ `connectNext` |
| 입장 429 rate_limited | ○ `limited(retry)` 화면 | × 화면 → ○ JSON `rate_limited`(다) | × 화면 → ○ JSON(다) | × 화면 → ○ JSON(다) | ○ 같은 화면 | ○ `connectNext` |
| 입장 422 본문 못 읽음 | 남김: 브라우저의 GET에는 본문이 없어 생기지 않는다 | × → ○ `oauthNext["invalid_json"]`(나, D217) | × → ○ (나) | × → ○ (나) | 남김: 연결 화면의 폼은 8 KB보다 한참 작아 사람에게 생기지 않는다 | ○ `connectNext` |

- 다의 근거: `capacity.go` `oauthApp`·`rateRefused`(boundedHTTP의 rate 분기를 옮김)·`capacityResponse`. 시험 `TestSignInAppReadsBusyAsJSON`이 주소 여섯(authorize는 Accept 없음과 application/json)의 답 전체를 글자 그대로 견주고(capacity의 `retry_at`만 시각 범위로 따로 봄), text/html의 authorize·revoke·`/home`은 전과 같은 화면임을 본다.
- 가·나의 근거: `TestSignInAppReadsStoppedAndUnreadAsJSON`이 503·422의 답 전체를 글자 그대로 견주고, 브라우저 authorize 화면과 revoke의 맨 JSON이 그대로임을 본다.
- 표에서 나온 같은 까닭의 자리: 웹 안내의 `invalid_request` 줄이 "요청을 읽을 수 없다"뿐이라 authorize의 나머지 세 까닭에 참이 아니었다. 네 까닭을 나란히 말하게 고쳤다. `/.well-known/oauth-*`의 429도 등록·토큰과 같이 JSON으로 했다.
- 그대로 둔 것: `/v1/send`, `/mcp`, `/owner`, `/files`, `/install`, revoke.

## 바뀐 답

- 1번: authorize JSON 거절의 `error_description`만 바뀐다. 400, `invalid_request`, 헤더는 까닭 넷에 같다. 기존 시험 둘(단위·통합)의 견주는 글을 새 글로 맞췄다(글자 그대로).
- 다: 로그인하는 앱의 429가 화면에서 `{"error","error_description","retry_at"}` JSON으로 바뀐다. 상태 429, capacity의 `Retry-After: 1`은 그대로다. rate_limited는 `/v1/`와 같은 `rateLimited`를 써서 HTTP 날짜의 `Retry-After`가 새로 붙는다(전 화면에는 없었다).
- 웹 안내(`mcp-guide.jsx` `stuck`): `rate_limited`·`capacity` 한 줄, `invalid_json` 한 줄을 더하고 영어를 Go 사전과 `dict.json`에 넣었다.

## 검증

- 고치기 전 실패: 새 시험 둘 모두 고치기 전 코드에서 실패했다(다는 등록의 429가 화면, 가·나는 authorize 503에 설명 없음).
- D217 허락 뒤 맞춘 기존 시험(상태·`error`는 그대로, 답 전체를 글자 그대로): `TestAdmissionRefusalsSayNextStepOnlyWhileConnecting`의 214행 목록(authorize를 빼고 503 답을 따로 견줌)과 229행 목록(등록·토큰·authorize·well-known은 `invalid_json` 설명이 붙은 답), `TestStoppedStoreAnswersHTTP` 끝의 authorize 두 번.
- `go test ./internal/relay`: 통과. 통합(실제 Postgres 17·Redis 8, 컨테이너 `kl-score-boost-025-dev-*`): `TestStoppedStoreAnswersHTTP`, `TestConnectRefusalRecoveryHTTP` 통과.
- 웹 `node --test test/*.test.js`: 38개 통과. `TestWebDictionary` 통과.

## 남은 일

- 없음. rate_limited에 새로 붙는 `Retry-After`는 쿠어가 확인해 그대로 둔다. 독립 리뷰는 lead가 맡긴다.
