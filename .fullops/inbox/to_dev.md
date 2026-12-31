---
id: handover-dev
title: "SCORE-BOOST-007-DEV — 흔들리는 어댑터 연결 시험의 까닭을 고치고, 저장소가 멈췄을 때 앱 승인 주소도 사람에게 까닭을 보인다"
status: draft
updated: 2026-12-31
owner: dev
summary: "흔들리는 어댑터 연결 시험의 까닭을 고치고, 저장소가 멈췄을 때 앱 승인 주소도 사람에게 까닭을 보인다"
key: SCORE-BOOST-007-DEV
role: dev
goal: "흔들리는 어댑터 연결 시험의 까닭을 고치고, 저장소가 멈췄을 때 앱 승인 주소도 사람에게 까닭을 보인다"
base: 7f158fecf8d2a984ce4a7d9b4e427cf2f6185017
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-007-DEV — 흔들리는 어댑터 연결 시험의 까닭을 고치고, 저장소가 멈췄을 때 앱 승인 주소도 사람에게 까닭을 보인다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 할 일. 데이터베이스 변경, 새 의존성, 운영 접속, 배포, 채점은 승인되지 않았다. 필요하면 멈추고 preamble의 `ask`로 묻는다.
- 상위 의도와 맡는 성공 기준: [SCORE-BOOST-005](../docs/planning/intents/SCORE-BOOST-005.md)의 S2(막힌 까닭과 다음 할 일)와 전체 시험을 믿을 수 있게 하기
- 병합 전에 만들지 않은 세션의 독립 리뷰를 꼭 받는다. 리뷰는 lead가 맡긴다.

## 현재 상황과 확인 근거

- 병합 검사에서 `adapters/dist/connect-simple.test.js`가 한 번 실패했다. `knowslink_text_receive`를 쓰는 단계에서 state가 `failed`였다. 그때 고친 것은 어댑터와 관계가 없었고, 단독으로 두 번 돌리면 통과했다(33초, 32초). 다시 돌린 전체 검사도 통과했다. SCORE-BOOST-004-DEV에서도 한 번 흔들렸다. 까닭은 아직 모른다. 기록: `D:/workspace/KnowsLink/.devtools/score-boost-006-dev/merge-fail-1/product-test.log`.
- 저장소가 멈추면 capacity.go의 앞단이 답한다. SCORE-BOOST-006-DEV가 사람 화면 주소는 503 화면으로 바꿨지만 `/remote/oauth/authorize`는 애매해 JSON으로 두었다(capacity.go:346의 주석). 이 주소는 앱이 사람의 브라우저에 여는 주소라 사람이 JSON을 본다. 같은 주소의 다른 거절(`authorizeRefused`, remote_auth.go)은 Accept에 `text/html`이 있으면 화면, 없으면 JSON으로 가른다.

## 적용 기준과 예외

- 시험을 느슨하게 하지 않는다. 제한 시간을 늘리거나 다시 시도하게 하거나 건너뛰는 것은 까닭을 찾은 뒤 그것이 맞는 고침일 때만 하고, 그 앞에 `ask`로 묻는다. 제품 코드의 결함이면 제품을 고친다.
- `/remote/oauth/authorize`는 Accept에 `text/html`이 있을 때만 사람 화면으로 답한다. 그 밖의 답, 상태 값(503), 오류 코드, 기계가 읽는 다른 주소는 그대로다.
- 전부터 있던 시험의 기대 값을 바꿔야 하면 바꾸지 말고 `ask`로 묻는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- `.fullops/tasks/SCORE-BOOST-006-DEV/qa/report.md`: 주소 가르기 표

## 해야 할 일과 파일 소유권

이 과제의 파일: internal/relay의 capacity.go와 그 시험, `adapters/src/**`. web 과제(SCORE-BOOST-008-WEB)가 remote_auth.go, i18n_en_*.go, `web/**`, README를 고치니 건드리지 않는다. 글은 이미 번역된 것을 다시 쓴다.

- [ ] 1. 흔들리는 까닭을 찾는다. 실패 기록과 코드로 `failed`가 되는 길을 가리고, 병합 검사처럼 여러 시험이 함께 돌아 바쁜 때를 흉내 내 다시 일으킨다. 되풀이해 돌리는 것은 한 번에 몇 분 안에 끝나게 나눈다.
- [ ] 2. 까닭을 고치고, 고치기 전에는 실패하고 고친 뒤에는 통과하는 것을 보인다. 다시 일으키지 못하면 고쳤다고 적지 않는다. 그때는 다음 실패에서 까닭이 드러나게 기록만 더하고 그렇게 적는다.
- [ ] 3. 저장소가 멈췄을 때 `/remote/oauth/authorize`를 위 기준대로 가른다. 실제 HTTP 핸들러로 브라우저(한국어, 영어)는 503과 까닭·다음 할 일, 그 밖은 전과 같은 JSON인 것을 단언한다. 주석도 맞춘다.

## 완료 기준과 검증

- 목표 숫자: 흔들림의 까닭 하나를 코드로 짚고, 바쁜 때를 흉내 낸 되풀이 20번에서 실패 0(또는 다시 일으키지 못했다는 정직한 기록).
- 확인 명령: `python3 scripts/make.py lint`, `go test ./internal/relay/`, 바꾼 통합 시험, 어댑터 시험(Node 22: `D:/workspace/KnowsLink/.devtools/node-v22.22.2-win-x64`). 전체 시험은 끝에 한 번만 돌린다.
- 낮추지 않을 조건: 기계가 읽는 답, 오류 코드와 상태 값, 기존 시험의 기대 값과 제한 시간.
- 멈출 때: 같은 실패를 세 번 고쳐도 남으면 `ask`로 묻는다.

## 갱신할 산출물

- `.fullops/tasks/SCORE-BOOST-007-DEV/qa/report.md`(흔들림의 까닭과 다시 일으킨 방법, 앞뒤 답, 시험 이름과 결과, 확인하지 못한 것)

## 제약·협업·후속

- `mabu-`로 시작하는 컨테이너와 다른 워크트리는 건드리지 않는다. 무거운 것(전체 통합 시험, 도커 빌드)은 한 번에 하나만 돌린다. 시작 전에 `docker ps`로 다른 `kl-`, `knowslink-mvp-` 컨테이너가 도는지 보고, 돌면 끝난 뒤에 돌린다. 서로 상관없는 가벼운 검사는 함께 돌려 시간을 줄인다. 시험을 빼지는 않는다.
- 도커 이름은 `kl-score7dev-`로 시작하고 끝나면 이름을 지정해 치운다. prune은 쓰지 않는다. 로그는 `D:/workspace/KnowsLink/.devtools/score-boost-007-dev/`에 둔다.
- 비밀값, .env, 키, 토큰은 열지 않는다. 실제 회원의 내용을 읽지 않는다. 계정, 한도, 권한을 묻는 창은 고르지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-007-DEV/qa/report.md`
- 남은 일:
