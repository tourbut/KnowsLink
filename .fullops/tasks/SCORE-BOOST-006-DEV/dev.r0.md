---
id: handover-dev
title: SCORE-BOOST-006-DEV — 저장소가 멈췄을 때 사람이 여는 화면이 JSON 대신 까닭과 다음 할 일을 보인다
status: draft
updated: 2026-12-31
owner: dev
summary: 저장소가 멈췄을 때 사람이 여는 화면이 JSON 대신 까닭과 다음 할 일을 보인다
key: SCORE-BOOST-006-DEV
role: dev
goal: 저장소가 멈췄을 때 사람이 여는 화면이 JSON 대신 까닭과 다음 할 일을 보인다
base: e5e28bb871eecb5a5c15da4b9b60992015590d5f
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-006-DEV — 저장소가 멈췄을 때 사람이 여는 화면이 JSON 대신 까닭과 다음 할 일을 보인다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 할 일. 데이터베이스 변경, 새 의존성, 운영 접속, 배포, 채점은 승인되지 않았다. 필요하면 멈추고 preamble의 `ask`로 묻는다.
- 상위 의도와 맡는 성공 기준: [SCORE-BOOST-005](../docs/planning/intents/SCORE-BOOST-005.md)의 S2를 실제로 저장소가 멈춘 때까지 채운다
- 병합 전에 만들지 않은 세션의 독립 리뷰를 꼭 받는다. 리뷰는 lead가 맡긴다.

## 현재 상황과 확인 근거

- SCORE-BOOST-005-DEV가 `googleStart`의 서버 멈춤 글을 만들었다. 그런데 저장소가 정말 멈추면 `boundedHTTP`(capacity.go)의 입장 transaction이 먼저 실패하고 `respond(w, nil, err)`가 JSON `{"error":"unavailable"}`(503)를 쓴다. 사람은 까닭도 다음 할 일도 보지 못한다. 근거: `.fullops/tasks/SCORE-BOOST-005-DEV/reviews/04e7b1c5787f/report.md`의 medium.
- 같은 함수의 요청 한도 갈래는 `/v1/`이면 JSON, 아니면 `refused` 화면으로 이미 가른다. `capacityResponse`는 `/v1/`과 `/files/`를 JSON으로 가른다.
- 웹 앱의 JSON 요청(`apiOf`)은 `refused`를 JSON 모드로 받는다.

## 적용 기준과 예외

- 기계가 읽는 답은 한 글자도 바꾸지 않는다: `/v1/`, `/files/`, `/mcp`, OAuth 등록·토큰·안내 문서, 그 밖에 앱이나 어댑터가 읽는 모든 주소. 어느 주소가 사람 화면인지 라우트 표에서 모두 가려 보고서에 적는다. 가리기 애매하면 지금 답을 그대로 둔다.
- 오류 코드와 상태 값(503)은 그대로다. 저장소 오류의 자세한 내용, 로그인 여부, 계정이나 연결이 있는지는 드러내지 않는다.
- 기존 시험의 기대 값이 바뀌어야 하면 바꾸기 전에 `ask`로 묻는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- 위의 리뷰 보고서

## 해야 할 일과 파일 소유권

이 과제의 파일: internal/relay의 capacity.go, i18n_en_*.go와 시험 파일, `web/src/i18n/dict.json`(`KL_WEB_DICT=write`로 다시 만들기만). web 과제가 `web/src/**`, README, remote_auth.go를 고치니 건드리지 않는다.

- [x] 1. 입장 transaction이 실패했을 때 사람 화면의 주소면 까닭 한 문장과 다음 할 일 한 문장이 있는 화면으로 답한다. 이미 있는 `refused`를 쓰고, 주소를 가르는 조건은 요청 한도 갈래와 함께 쓸 수 있으면 함께 쓴다.
- [x] 2. `POST /auth/google`에서 앱 연결 중(connection, remote)이면 SCORE-BOOST-005-DEV가 만든 글과 같은 다음 할 일이 나오는지 본다. 이미 있는 함수로 작게 되면 맞추고, 앞단이 요청 내용을 새로 해석해야 하면 일반 글로 두고 보고서에 적는다.
- [x] 3. 동의 화면(`/remote/consent/…`), 기기 연결 화면(`/connect/…`), 홈, 첫 화면도 같은 경우에 사람이 읽을 화면이 나오는지 본다. 웹 앱이 그 답을 받았을 때 무엇을 보이는지도 코드로 확인한다(web/src는 고치지 않는다).
- [x] 4. 시험: 닫은 pool처럼 저장소가 정말 멈춘 상태에서 실제 HTTP 핸들러로 사람 화면 주소는 503과 까닭·다음 할 일(한국어, 영어), 기계 주소는 전과 같은 본문인 것을 단언한다. 막는 코드를 지우면 실패하는지 한 번 확인한다.
- [x] 5. 앞 리뷰의 low: connect_refusal_integration_test.go:49 주석이 실제와 다르다(같은 transaction의 `sweepConnections`가 먼저 expired로 바꾼다). 주석을 맞춘다.

## 완료 기준과 검증

- 목표 숫자: 저장소가 멈췄을 때 사람 화면 주소는 모두 까닭과 다음 할 일이 있고, 기계 주소의 답은 그대로다.
- 확인 명령: `python3 scripts/make.py lint`, `go test ./internal/relay/`, `node --test web/test/*.test.js`, 바꾼 통합 시험. 전체 통합 시험은 끝에 한 번만 돌린다. 서로 상관없는 가벼운 검사는 함께 돌려 시간을 줄인다.
- 낮추지 않을 조건: 기계가 읽는 답, 오류 코드와 상태 값, 기존 시험의 기대 값.
- 멈출 때: 같은 실패를 세 번 고쳐도 남으면 `ask`로 묻는다.

## 갱신할 산출물

- `.fullops/tasks/SCORE-BOOST-006-DEV/qa/report.md`(주소 가르기 표, 앞뒤 답, 시험 이름과 결과, 확인하지 못한 것)

## 제약·협업·후속

- `mabu-`로 시작하는 컨테이너와 다른 워크트리는 건드리지 않는다. 무거운 것은 한 번에 하나만 돌린다. 시작 전에 `docker ps`로 `kl-`나 `knowslink-mvp-` 컨테이너가 없는지 본다.
- 도커 이름은 `kl-score6dev-`로 시작하고 끝나면 이름을 지정해 치운다. prune은 쓰지 않는다. 로그는 `D:/workspace/KnowsLink/.devtools/score-boost-006-dev/`에 둔다.
- 비밀값, .env, 키, 토큰은 열지 않는다. 실제 회원의 내용을 읽지 않는다. 계정, 한도, 권한을 묻는 창은 고르지 않는다.

## 완료 보고

- 증거: [qa/report.md](../tasks/SCORE-BOOST-006-DEV/qa/report.md), 커밋 bfcdeb58
- 산출물: D10(module-design.md) W-05 (SCORE-BOOST-006) 줄 추가
- 남은 일: 웹 앱 `ErrorPage`는 503 `unavailable`에 까닭 문장 없이 제목·다시 시도만 보인다(web 과제 범위, 후속 권고). `/remote/oauth/authorize`·`/owner`는 애매해 JSON을 그대로 두었다.
