---
id: handover-web
title: SCORE-BOOST-012-WEB — 입력 칸을 뒤에 받는 화면이 칸과 함께 그려지는지 자동 시험으로 지킨다
status: draft
updated: 2026-12-31
owner: web
summary: 입력 칸을 뒤에 받는 화면이 칸과 함께 그려지는지 자동 시험으로 지킨다
key: SCORE-BOOST-012-WEB
role: web
goal: 입력 칸을 뒤에 받는 화면이 칸과 함께 그려지는지 자동 시험으로 지킨다
base: 184aee569192260cb4cd09943277e3894a5431b4
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-012-WEB — 입력 칸을 뒤에 받는 화면이 칸과 함께 그려지는지 자동 시험으로 지킨다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: `web/test/`에 시험을 더하는 것까지다. 제품 코드(`web/src`)를 바꿔야만 시험할 수 있으면 멈추고 `ask`로 묻는다. 새 의존성은 넣지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: `.fullops/docs/planning/intents/SCORE-BOOST-009.md`의 S4 뒤의 후속

## 현재 상황과 확인 근거

- SCORE-BOOST-010-DEV가 `web/src/pages/start.jsx`에서 TextInput을 뒤에 받게 하고, `web/src/pages/index.js`의 `loadPage(name, data)`가 그 화면의 `prepare(data)`를 기다리게 했다. 이것이 깨지면 이메일 로그인을 켠 서버의 첫 화면과 코드 입력 화면이 통째로 깨지는데, 지키는 자동 시험이 없다(리뷰 `.fullops/tasks/SCORE-BOOST-010-DEV/reviews/859a915680e4/report.md`의 low 1).

## 적용 기준과 예외

- 가장 작은 시험으로 한다. 지금 있는 시험의 방식(`web/test/pages.test.js` 등)을 먼저 보고 그대로 따른다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`, 위 리뷰의 발견 1, `web/test/pages.test.js`, `web/src/pages/index.js`, `web/src/pages/start.jsx`

## 해야 할 일과 파일 소유권

- [x] `EmailLogin`이 켜진 `start`와 `verify`에서 `loadPage`가 끝났을 때 입력 칸이 준비돼 있음을 단언한다. 꺼진 `start`에서는 그 묶음을 받지 않는 것도 단언한다.
- [x] `loadPage`에서 `prepare`를 기다리는 줄을 잠깐 빼면 새 시험이 실패하는지 보고, 되돌린 뒤 통과하는지 본다. 둘 다 보고서에 적는다.
- 건드리지 않는 자리: `web/src`, `internal`, 안내 글

## 완료 기준과 검증

- 확인 명령: 새 시험 파일만 `node --test`로. 전체는 `fullops lint`로 한 번.
- **기다리기:** 지금 다른 세션이 이 PC에서 화면 시간을 재고 있다. 빌드, 전체 시험, `fullops lint`, 도커는 돌리지 않는다. 시험을 쓰고 커밋까지 한 뒤 `ask`로 "lint 돌려도 되는가"를 묻고, lead가 된다고 답하면 `fullops lint`와 완료 보고를 한다. 답이 늦으면 다시 물어도 된다.
- 낮추지 않을 조건: 기존 시험의 기대 값과 제한 시간을 바꾸거나 느슨하게 하지 않는다.
- 멈출 때: 제품 코드 변경이나 새 의존성이 필요할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-012-WEB/qa/report.md`(20줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-012-web/`에만 둔다. 다른 과제와 다른 세션의 폴더, 컨테이너는 건드리지 않는다.
- 다른 세션에 메시지를 보내지 않는다. 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-012-WEB/qa/report.md`
- 남은 일:
