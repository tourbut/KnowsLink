---
id: handover-dev
title: "SCORE-BOOST-009-DEV — 앱이 받는 authorize 거절에 까닭과 다음 할 일을 넣고, 초 경계에서 흔들리는 시험을 고친다"
status: draft
updated: 2026-12-31
owner: dev
summary: "앱이 받는 authorize 거절에 까닭과 다음 할 일을 넣고, 초 경계에서 흔들리는 시험을 고친다"
key: SCORE-BOOST-009-DEV
role: dev
goal: "앱이 받는 authorize 거절에 까닭과 다음 할 일을 넣고, 초 경계에서 흔들리는 시험을 고친다"
base: e665977e5816fb4d65578f85354dfdddc00dc00c
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-009-DEV — 앱이 받는 authorize 거절에 까닭과 다음 할 일을 넣고, 초 경계에서 흔들리는 시험을 고친다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: `internal/relay`의 authorize JSON 거절 답과 아래 시험이다. 오류 코드, 상태 값, 데이터베이스, 의존성은 바꾸지 않는다. migration이 필요하면 멈추고 묻는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: `.fullops/docs/planning/intents/SCORE-BOOST-009.md`의 S2, S5

## 현재 상황과 확인 근거

- `internal/relay/remote_auth.go`의 `authorizeRefused`: 브라우저(`Accept`에 `text/html`)는 까닭을 화면으로 받지만, 다른 앱은 `{"error":"invalid_request"}`만 받는다. 까닭은 `invalid_schema`, `invalid_auth`, `capacity`, 그 밖(저장소 멈춤 등)으로 갈린다.
- 같은 파일의 `oauthNext`가 다른 거절의 `error_description`(영어 ASCII, 까닭과 다음 할 일)을 이미 담고 있다.
- `internal/relay/integration_test.go`의 `auth_first_atomic_replay_and_rollback`: `time.Now().Add(301*time.Second)`를 초 단위로 버려 적으므로 실제 여유가 0~1초다. 요청이 닿을 때 300초 안으로 들어오면 422 대신 200이 나온다. 이 설명이 맞는지 먼저 확인한다.

## 적용 기준과 예외

- `error_description`은 RFC 6749가 허락하는 ASCII만 쓰고 따옴표와 역빗금을 쓰지 않는다. 까닭마다 화면의 글과 뜻이 같아야 한다. 저장소, 내부 주소, 원래 오류 글처럼 안쪽 사정은 넣지 않는다. 계정의 존재를 새로 드러내지 않는다.
- 코드 `invalid_request`와 상태 400은 까닭과 상관없이 그대로다. 다른 주소의 답도 그대로다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- 위 의도 문서

## 해야 할 일과 파일 소유권

- [x] S5 먼저: 그 시험에서 시각을 만드는 방법만 고친다. 기대하는 422는 그대로 둔다. 그 밖의 것을 바꿔야 하면 `ask`로 묻는다. 같은 모양(한도에 1초만 더한 시각)이 다른 시험에도 있으면 고치지 말고 보고서에 적는다.
- [x] S2: 까닭마다 `error_description`을 넣고, 까닭이 서로 다른 글인지와 ASCII 규칙을 시험으로 확인한다. (D204로 바로잡음: 넷 모두 같은 글, 서로 다른 글 확인은 취소)
- [x] S2는 기존 시험 두 줄(`connect_refusal_test.go:51`, `connect_refusal_integration_test.go:31`)의 글자 그대로 단언과 부딪힌다. lead가 결정으로 묻고 있다. 답이 전해지기 전에는 그 두 줄을 바꾸지 않고 커밋하지 않는다. S5와 S2의 코드를 끝낸 뒤에도 답이 없으면 `ask`로 기다린다.
- 웹 화면 파일(`web/`)은 건드리지 않는다(SCORE-BOOST-009-WEB의 자리).

## 완료 기준과 검증

- 목표 숫자: S5는 초의 여러 자리에서 시작하게 되풀이해 실패 0. 고치기 전 실패를 한 번은 재현한다.
- 확인 명령: `internal/relay`의 관련 단위 시험, 통합 시험은 `TestPostgresSafety`와 `TestConnectRefusalRecoveryHTTP`만, `python3 scripts/make.py lint`. 전체 `make test`는 `fullops lint`로 한 번.
- 낮추지 않을 조건: 기존 시험의 기대 값과 제한 시간을 바꾸거나 느슨하게 하지 않는다. 허락된 것은 lead가 전하는 것뿐이다.
- 멈출 때: 오류 코드나 상태를 바꿔야 할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-009-DEV/qa/report.md`(40줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-009-dev/`에만 둔다.
- 무거운 시험은 이 PC에서 한 번에 하나만 돌린다. 도커 자원은 `kl-<과제>-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지). 남의 컨테이너와 다른 과제의 `.devtools` 폴더는 건드리지 않는다.
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-009-DEV/qa/report.md`
- 남은 일:
