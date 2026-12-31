---
title: SCORE-BOOST-006-DEV 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [SCORE-BOOST-006-DEV]
summary: "저장소가 멈춰 입장 transaction이 실패하면 사람 화면 주소는 503과 까닭·다음 할 일 화면, 기계 주소는 전과 같은 JSON을 받는다"
---

# SCORE-BOOST-006-DEV 검증 보고

## 바뀐 것

`boundedHTTP`(internal/relay/capacity.go)의 입장 transaction이 실패하면 `respond(w, nil, err)` 대신 새 함수 `admissionFailed`가 답한다. 상태 값은 그대로 `statusFor(err)`(저장소 멈춤 `unavailable`·`abnormal_clock`은 503)이다.

- 웹 앱 JSON 요청(`apiOf`)이거나 사람 화면 주소가 아니면 전과 같은 `respond`다.
- `POST /auth/google`은 SCORE-BOOST-005-DEV의 `googleStartFailed(w, r, false, err)`를 그대로 부른다. 입장 단계에서 폼은 이미 읽혀 있으므로(`r.ParseForm`) 앞단이 요청을 새로 해석하지 않는다. 기기 연결 중이면 `connectUnavailable`, 원격 연결 중이면 동의 화면 링크가 있는 같은 글이 나온다.
- 그 밖의 사람 화면은 기존 `refused`로 "요청 대기" 화면을 그린다. 글: "지금 서버가 응답하지 못해 요청을 처리하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시도하세요." / EN "The server could not answer right now, so the request was not processed. Nothing changed. Try again in a moment." 돌아가기는 `refused`의 `/home`(로그인 전이면 첫 화면으로 간다)이다. 저장소 오류 내용, 로그인 여부, 계정·연결 유무는 드러내지 않는다(답이 요청과 상관없이 같은 글이다).

주소 가르기는 요청 한도 갈래와 함께 쓰지 않았다. 요청 한도 갈래는 `/v1/`만 JSON이고 `/mcp`·OAuth·`/install/`에도 이미 `refused` 화면을 쓰므로, 같은 조건으로 묶으면 둘 중 한쪽의 기계 답이 바뀐다.

## 주소 가르기 표 (라우트 표 전체)

| 주소 | 판정 | 저장소 멈춤 때 답 |
|---|---|---|
| `GET /`, `GET /lang/{code}`, `/auth/start`, `/auth/verify`, `/auth/reauth`, `/auth/logout`, `/auth/logout-all` | 사람 | 503 refused 화면 |
| `POST /auth/google` | 사람 | 503 `googleStartFailed`(기기 연결·원격 연결의 다음 할 일) |
| `GET /auth/google/callback` | 사람(브라우저 최상위 이동) | 503 refused 화면 |
| `/home`, `/home/**`(receipts는 기존 `receiptFailure`가 먼저) | 사람 | 503 refused 화면 |
| `GET /connect/{id}` | 사람 | 503 refused 화면 |
| `GET·POST /remote/consent/{id}` | 사람 | 503 refused 화면 |
| `GET /privacy`, `GET /terms` | 사람 | 503 refused 화면 |
| `/web/api/**`(웹 앱) | 앱이 읽음 | 전과 같음 `{"error":{"code":"unavailable","data":null,"message":""}}` |
| `/v1/**`(`/v1/connect/*`, `/v1/text/*`, `/v1/files/*` 포함) | 기계 | 전과 같음 `{"error":"unavailable"}` |
| `POST /mcp`, `/internal/mcp/**` | 기계 | 전과 같음 |
| `/.well-known/oauth-*`, `/remote/oauth/register`, `/token`, `/revoke` | 기계 | 전과 같음 |
| `GET /remote/oauth/authorize` | 애매(브라우저가 열지만 자체 거절 화면은 400) | 전과 같음. 503 유지와 화면을 함께 하려면 따로 정해야 한다 |
| `/owner`, `/owner/gates/**`(Basic 인증) | 애매(스크립트가 부를 수 있음) | 전과 같음 |
| `GET /install/{version}/{file}` | 기계 | 전과 같음 |
| `/files/{token}`, `GET /v1/text/events` | 입장 밖(root mux) | 바뀌지 않음 |

## 웹 앱이 받는 것 (코드 확인, web/src는 고치지 않음)

배포에 웹 앱(`s.WebUI`)이 있으면 `GET /`, `/home`, `/connect/…`, `/remote/consent/…`는 `webUI`가 저장소 없이 index.html을 주고, 화면 데이터는 `/web/api/…`로 읽는다. 그 답은 위 표대로 전과 같은 `{"error":{"code":"unavailable","message":""}}` 503이다. `api.js`의 `call`이 `ApiError(503, "unavailable", "")`를 던지고, `view.js`의 `errorView`는 `data.page`가 없으니 `ErrorPage`를 그린다. `ErrorPage`(app.jsx)는 "화면을 열지 못했습니다." 제목, 다시 시도 단추, 홈으로 링크를 보이고 message가 비어 까닭 문장은 없다. 웹 앱 쪽 까닭 문장은 web 과제 범위다(후속 권고: `code === 'unavailable'`이면 서버 멈춤 글을 보이기).

따라서 웹 앱이 있는 배포에서 이 과제가 바꾸는 화면은 웹 앱 밖의 브라우저 이동이다: `POST /auth/google` 폼 제출, `GET /auth/google/callback`, `/privacy`·`/terms`, 웹 앱 없는 배포의 모든 사람 화면.

## 앞뒤 답

| 요청 | 앞 | 뒤 |
|---|---|---|
| `GET /home`(HTML) | 503 `{"error":"unavailable"}` | 503 refused 화면, 위 글(ko/en) |
| `POST /auth/google` connection=… | 503 `{"error":"unavailable"}` | 503 첫 화면 + `connectUnavailable` |
| `POST /auth/google` remote=… | 503 `{"error":"unavailable"}` | 503 "지금 서버가 응답하지 못해 로그인을 시작하지 못했습니다…" + `/remote/consent/<id>` 링크 |
| `POST /v1/send` 등 기계 주소 | 503 `{"error":"unavailable"}` | 같음(바이트 비교) |
| `GET /web/api/home` | 503 `{"error":{"code":"unavailable","data":null,"message":""}}` | 같음(바이트 비교) |

## 시험

- 새 통합 시험 `TestStoppedStoreAnswersHTTP`(internal/relay/store_stopped_integration_test.go): 격리 Postgres pool을 `Close()`해 저장소를 정말 멈춘 뒤 실제 `s.Handler()`로 사람 주소 10개는 503과 ko·en 글, `POST /auth/google` 기기·원격 연결은 005의 다음 할 일(ko·en), 기계 주소 11개(`/v1/send`, `/v1/connect/start`, `/mcp`, `/owner`, `/install/…`, `/.well-known/…`, OAuth register·token·authorize, `/web/api/home`, `/web/api/`)는 503과 전과 같은 본문 바이트를 단언한다. PASS.
- 검출력: `admissionFailed` 호출을 옛 `respond(w, nil, err)`로 되돌리면 같은 시험이 `store_stopped_integration_test.go:27: missing "지금 서버가 응답하지 못해 요청을…"`으로 실패함을 확인하고 되돌렸다.
- 함께 돌린 통합 시험: `TestGoogleStartConnectionRefusalsMatch`, `TestConnectRefusalRecoveryHTTP` PASS.
- `go test ./internal/relay/` PASS, `node --test web/test/*.test.js` PASS, `python3 scripts/make.py lint` PASS, `KL_WEB_DICT=write go test -run TestWebDictionary`로 dict.json에 새 글 한 줄.
- 전체 통합 `go test -tags=integration -count=1 ./internal/relay`: PASS(191s), 끝에 한 번.
- 컨테이너: compose 프로젝트 `kl-score6dev`(postgres·redis·relay, relay는 마이그레이션 뒤 정지). 끝난 뒤 `down --volumes`와 두 이미지를 이름으로 지웠다. 로그 `D:/workspace/KnowsLink/.devtools/score-boost-006-dev/`.

## 앞 리뷰 low

`connect_refusal_integration_test.go:112` 주석을 실제에 맞췄다: 같은 transaction의 sweep이 먼저 expired로 바꾸고 시작이 다른 경우와 같이 거절한다.

## 확인하지 못한 것

- 웹 앱이 있는 실제 배포에서 브라우저로 본 화면(코드로만 확인).
- `-race`는 Windows에 cgo가 없어 돌리지 않았다.
- `/remote/oauth/authorize`, `/owner`는 애매해 그대로 두었다.
