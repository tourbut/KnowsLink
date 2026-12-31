---
id: handover-dev
title: "SCORE-BOOST-005-DEV — Google 계정 확인을 시작하지 못한 화면이 기한 지난 연결, 서버 멈춤, 요청 한도를 가려 말하고 저마다 다음 할 일을 적는다"
status: draft
updated: 2026-12-31
owner: dev
summary: "Google 계정 확인을 시작하지 못한 화면이 기한 지난 연결, 서버 멈춤, 요청 한도를 가려 말하고 저마다 다음 할 일을 적는다"
key: SCORE-BOOST-005-DEV
role: dev
goal: "Google 계정 확인을 시작하지 못한 화면이 기한 지난 연결, 서버 멈춤, 요청 한도를 가려 말하고 저마다 다음 할 일을 적는다"
base: c072c243d630a2a9b5e0e6c9b37e4f69b5b190ab
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-005-DEV — Google 계정 확인을 시작하지 못한 화면이 기한 지난 연결, 서버 멈춤, 요청 한도를 가려 말하고 저마다 다음 할 일을 적는다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 할 일. 데이터베이스 변경, 새 의존성, 운영 접속, 배포, 채점은 승인되지 않았다. 필요하면 멈추고 preamble의 `ask`로 묻는다.
- 상위 의도와 맡는 성공 기준: [SCORE-BOOST-005](../docs/planning/intents/SCORE-BOOST-005.md)의 S2
- 병합 전에 만들지 않은 세션의 독립 리뷰를 꼭 받는다. 리뷰는 lead가 맡긴다.

## 현재 상황과 확인 근거

- 동의 화면이나 첫 화면에서 "Google 계정 확인"을 누르면 google.go의 `googleStart`가 돈다. 원격 연결의 `remote_expired`와 `remote_account`는 `consentRefused`가 까닭을 말한다. 그 밖의 실패는 까닭이 무엇이든 145줄의 한 문장("로그인을 시작할 수 없습니다. 현재 로그인과 요청 한도를 확인한 뒤 다시 시도하세요.")이다.
- 그 문장으로 가는 까닭은 적어도 셋이다: 기한이 지났거나 이미 쓴 기기 연결과 맞지 않는 로그인(`invalid_auth`), 요청 한도(`memberHit`), 서버나 저장소가 멈춤(`unavailable`). 다른 것이 있는지 코드에서 모두 찾는다.
- 채점 근거: `.fullops/docs/evaluations/RSI-SCORE-2026-12-31-B3/confirm.md`의 1c 줄.

## 적용 기준과 예외

- 오류 코드와 HTTP 상태 값은 그대로 둔다. 화면의 글과 다음에 누를 곳만 바꾼다.
- 로그인 여부, 계정의 존재, 연결이 누구 것인지를 새로 드러내지 않는다. 기한 지난 연결, 없는 연결, 남의 연결의 답은 글자까지 같아야 한다. 지금 `invalid_auth` 하나로 답하는 경우들을 화면에서 서로 가르지 않는다.
- 허락된 기대 값 변경: 뜻이 그대로이고 말만 친절해진 거절·안내 문구. 그 밖은 묻는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- `.fullops/rsi/rubric.toml`의 1c(읽기만 한다)

## 해야 할 일과 파일 소유권

이 과제의 파일: internal/relay의 google.go, i18n_en_*.go와 그 시험, connect_refusal_test.go, `web/src/i18n/dict.json`(Go 표에서 `KL_WEB_DICT=write`로 다시 만들기만). web 과제가 동시에 `web/src/**`, README, remote_auth.go를 고치니 그 파일은 건드리지 않는다. 꼭 필요하면 `ask`로 묻는다.

- [x] 1. `googleStart`의 실패를 까닭별로 나눈다. 저마다 까닭 한 문장과 다음 할 일 한 문장을 한국어와 영어로 적는다.
  - 연결을 쓸 수 없음(`invalid_auth`): 기한이 지났거나 이미 쓴 연결이니 연결을 시작한 앱에서 다시 시작한다. 연결이 없는 로그인 다시 확인(reauth)의 `invalid_auth`는 뜻이 다르니 그 경우에 맞는 글을 쓴다.
  - 서버나 저장소가 멈춤(`unavailable`): 내 잘못이 아니며 잠시 뒤 다시 한다. 원격 연결 중이면 동의 화면으로 돌아가는 길을 준다(`googleStopped`와 `consentRefused`가 이미 하는 방식을 쓴다).
  - 요청 한도: 짧은 동안 너무 많이 눌렀으니 얼마 뒤 다시 한다. 기다릴 시간은 코드의 실제 한도에서 가져온다. 모르면 숫자를 쓰지 않는다.
  - 그 밖의 까닭이 있으면 보고서에 적고, 틀린 까닭을 말하지 않는 기본 글을 남긴다.
- [x] 2. 86, 90, 190줄의 글도 까닭과 다음 할 일이 둘 다 있는지 보고, 빠졌으면 맞춘다.
- [x] 3. 시험: 까닭마다 상태 값, 까닭, 다음 할 일을 한국어와 영어로 단언한다. 기한 지난 연결, 없는 연결, 남의 연결의 답이 같은 것도 단언한다. 저장소가 멈춘 경우는 기존 시험의 방법을 쓴다.
- [x] 4. 앞 리뷰의 low: connect_refusal_test.go의 `TestNonConnectRefusalHasNoConnectAdvice`가 `respond`를 직접 부른다. `/v1/send`와 `/v1/agents`의 거절을 실제 HTTP 핸들러를 거쳐 보게 바꾼다. 단언은 그대로 두거나 더 엄하게만 한다.

## 완료 기준과 검증

- 목표 숫자: `googleStart`에서 나오는 실패마다 까닭과 다음 할 일이 한국어와 영어로 있다.
- 확인 명령: `python3 scripts/make.py lint`, `go test ./internal/relay/`, `node --test web/test/*.test.js`, 바꾼 통합 시험. 전체 통합 시험은 끝에 한 번만 돌린다. 서로 상관없는 가벼운 검사는 함께 돌려 시간을 줄인다.
- 낮추지 않을 조건: 오류 코드와 상태 값, 기존 시험의 기대 값, 남의 것이나 계정이 있는지 드러내지 않는 것.
- 멈출 때: 같은 실패를 세 번 고쳐도 남으면 `ask`로 묻는다.

## 갱신할 산출물

- `.fullops/tasks/SCORE-BOOST-005-DEV/qa/report.md`(까닭마다 앞뒤 글, 시험 이름과 결과, 바뀐 기대 값, 확인하지 못한 것)

## 제약·협업·후속

- `mabu-`로 시작하는 컨테이너와 다른 워크트리는 건드리지 않는다. 무거운 것(도커 통합 시험, `-race` 전체)은 한 번에 하나만 돌린다. 시작 전에 `docker ps`로 `kl-`나 `knowslink-mvp-` 컨테이너가 없는지 본다. web 과제가 첫 화면 시간을 재는 중이면(`kl-score5web-`) 끝날 때까지 가벼운 일을 먼저 한다.
- 도커 이름은 `kl-score5dev-`로 시작하고 끝나면 이름을 지정해 치운다. prune은 쓰지 않는다. 로그는 `D:/workspace/KnowsLink/.devtools/score-boost-005-dev/`에 둔다.
- 비밀값, .env, 키, 토큰은 열지 않는다. 실제 회원의 내용을 읽지 않는다. 실제 계정으로 로그인하지 않는다. 계정, 한도, 권한을 묻는 창은 고르지 않는다.

## 완료 보고

- 증거: [tasks/SCORE-BOOST-005-DEV/qa/report.md](../tasks/SCORE-BOOST-005-DEV/qa/report.md)
- 요청 한도: `googleStart` 안에서는 나오지 않는다. `boundedHTTP`가 핸들러보다 먼저 실제 재시도 시각(`limited(retry)`)으로 거절하므로 그 글은 두고, 틀린 까닭이던 "요청 한도 확인"을 시작 실패 글에서 뺐다.
- 산출물: D10(module-design.md)에 W-05 줄을 더했다.
- 남은 일: 독립 리뷰(lead가 맡긴다). 화면을 브라우저로 직접 보지 않았다(lite). 재확인 실패를 하던 화면(Back)으로 돌려보내는 길은 만들지 않았다.
