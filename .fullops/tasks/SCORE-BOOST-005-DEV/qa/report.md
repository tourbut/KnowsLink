---
title: SCORE-BOOST-005-DEV 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [SCORE-BOOST-005-DEV]
summary: "Google 계정 확인을 시작하지 못한 화면이 기한 지난 연결, 서버 멈춤, 요청 한도를 가려 말하고 저마다 다음 할 일을 적는다"
---

# SCORE-BOOST-005-DEV 검증 보고

## 바뀐 것

`googleStart`의 실패는 이제 새 함수 `googleStartFailed`(internal/relay/google.go)가 까닭별로 나눠 그린다. 오류 코드와 HTTP 상태 값은 바꾸지 않았고(`statusFor` 그대로), 화면 글과 다음에 누를 곳만 바꿨다.

| 까닭 (코드, 상태) | 앞 글 | 뒤 글(ko) | 다음에 누를 곳 |
|---|---|---|---|
| 기기 연결을 쓸 수 없음: 기한 지남, 이미 씀, 없음, 남의 연결, 원격과 함께 옴 (`invalid_auth`, 401) | 로그인을 시작할 수 없습니다. 현재 로그인과 요청 한도를 확인한 뒤 다시 시도하세요. | 이 기기 연결은 기한이 지났거나 이미 쓰였거나 지금 로그인과 맞지 않아 로그인을 시작하지 못했습니다. 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요. | 첫 화면(앞과 같음) |
| 로그인 다시 확인(reauth)인데 로그인이 끝났거나 Google 로그인이 아님 (`invalid_auth`, 401) | 위와 같음 | 로그인이 끝났거나 Google 계정 로그인이 아니어서 다시 확인하지 못했습니다. 바뀐 것은 없습니다. 다시 로그인하세요. | 첫 화면의 로그인 |
| 서버나 저장소가 멈춤 (`unavailable`, `abnormal_clock`, 503) | 위와 같음 | 지금 서버가 응답하지 못해 로그인을 시작하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시도하세요. | 원격 연결 중이면 그 동의 화면(`googleStopped`의 Consent 링크), 아니면 첫 화면 |
| 서버 멈춤 + 기기 연결 중 (503) | 위와 같음 | 기존 `connectUnavailable`(연결 링크를 다시 열거나 10분이 지났으면 앱에서 다시 시작) | 첫 화면 |
| 원격 요청 만료·다른 계정 (`remote_expired`, `remote_account`, 401) | `consentRefused` | 그대로 | 그대로 |
| 그 밖의 코드 (기본, 422) | 위와 같음 | 로그인을 시작하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시작하세요. | 첫 화면 |

영어 글은 `i18n_en_member.go`에 새로 넣었고, `web/src/i18n/dict.json`은 `KL_WEB_DICT=write`로 다시 만들었다.

### 요청 한도

`googleStart` 안에서는 요청 한도 실패가 나오지 않는다. `memberHit`은 세션만 찾고, 요청 한도는 `boundedHTTP`(capacity.go)가 핸들러보다 먼저 써서 거절한다. 그 거절은 이미 `limited(retry)`를 쓴다: "요청이 많습니다. HH:MM 이후 다시 시도하세요." 실제 한도에서 나온 시각이 들어가므로 바꾸지 않았다. 동시 처리 한도도 `capacityResponse`가 "1초 뒤 수동으로 다시 시도하세요"로 이미 말한다. 앞 글이 "요청 한도를 확인"하라고 한 것은 틀린 까닭이었고, 새 글에서는 뺐다.

### 그 밖의 까닭

트랜잭션이 낼 수 있는 다른 코드는 `unavailable`과 `abnormal_clock`뿐이다(store.go, ephemeral.go, db_limits.go, human.go). 둘 다 503이라 서버 멈춤 글로 간다. 기본 글은 혹시 생길 다른 코드를 위해 남겼고, 틀린 까닭을 말하지 않는다.

### 86, 90, 190줄

- 86줄(본문을 읽지 못함, 422): 까닭이 없었다. → "로그인 요청을 읽지 못해 로그인을 시작하지 못했습니다. 화면을 다시 연 뒤 다시 시작하세요."
- 90줄(Google 미설정, 503): 까닭과 다음 할 일이 이미 있다. 그대로 뒀다.
- 190줄(콜백의 Google 미설정, 503): 다음 할 일이 없었다. → 90줄과 같은 글로 맞췄다.

### 드러내지 않는 것

기한 지난 연결, 없는 연결, 남의 연결은 모두 같은 `invalid_auth`에 같은 글이다. 화면은 이 셋을 가르지 않는다. reauth 글은 그 브라우저가 가진 자기 세션만 말하고, 계정이 있는지나 연결이 누구 것인지는 말하지 않는다.

## 시험

| 시험 | 무엇을 단언하나 | 결과 |
|---|---|---|
| `TestGoogleStartFailureSaysCauseAndNext` (google_test.go, 단위) | 7가지 경우마다 상태 값, 까닭, 다음 할 일을 ko와 en으로 확인한다. en 화면에 한글이 남지 않는다. 원격이면 `/remote/consent/att` 링크가 있다. 어느 글도 요청 한도를 탓하지 않는다. 저장소 멈춤은 동의 거절 시험처럼 `fault("unavailable")`로 그린다. | 통과 |
| `TestGoogleStartConnectionRefusalsMatch` (connect_refusal_integration_test.go, 통합) | 실제 `POST /auth/google`에서 기한 지난 연결, 없는 연결, 남의 연결이 모두 401이고 본문이 글자까지 같다. | 통과 |
| `TestNonConnectRefusalHasNoConnectAdvice` (단위에서 통합으로 옮김) | 앞 리뷰의 low. `/v1/send`(잘못된 서명)와 `/v1/agents`(이미 있는 kid)를 실제 HTTP 핸들러로 보낸다. 본문은 키 `error` 하나로 코드와 같아야 한다. 상태 값이 `statusFor`와 같아야 한다는 단언을 더했다. | 통과 |
| `go test ./internal/relay/` | 전체 단위 시험 | 통과 |
| `python3 scripts/make.py lint` | gofmt, vet(통합 태그 포함), adapters, config | 통과 |
| `node --test web/test/*.test.js` | web 시험 | 통과 |
| `go test -tags integration ./internal/relay` | 끝에 한 번 돌린 전체 통합 시험. Docker `kl-score5dev-pg`(postgres:17), `kl-score5dev-redis`(redis:7)를 쓰고 끝난 뒤 컨테이너, 익명 볼륨, 새로 받은 redis:7 이미지를 지웠다 | 통과 (193s) |

로그는 `D:/workspace/KnowsLink/.devtools/score-boost-005-dev/`에 있다.

## 바뀐 기대 값

- i18n 키 삭제: "로그인을 시작할 수 없습니다. 다시 시작하세요.", "로그인을 시작할 수 없습니다. 현재 로그인과 요청 한도를 확인한 뒤 다시 시도하세요.", "Google 로그인이 아직 설정되지 않았습니다." 이 셋은 더 쓰지 않는다. 기존 시험 중 이 글을 기대한 것은 없었다.
- 새 키 5개(위 표의 뒤 글과 86줄 글).
- 기존 시험의 기대 값은 바꾸지 않았다. `TestNonConnectRefusalHasNoConnectAdvice`는 단언을 더했을 뿐이다.

## 확인하지 못한 것

- 브라우저에서 화면을 직접 보지 않았다. 테스트 레벨이 lite라 캡처를 만들지 않았다.
- reauth 화면은 첫 화면으로 간다. 하던 화면(`Back`)으로 돌아가는 길은 만들지 않았다. 지금 `googleStopped`의 Back 분기는 문제 글을 덮어쓰기 때문이다.
