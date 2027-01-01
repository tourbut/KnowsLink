---
id: handover-web
title: SCORE-BOOST-022-WEB — 첫 화면과 홈을 모양과 글을 바꾸지 않고 1700ms 아래로 줄일 작은 길이 있는지 재 본다
status: draft
updated: 2027-01-01
owner: web
summary: 첫 화면과 홈을 모양과 글을 바꾸지 않고 1700ms 아래로 줄일 작은 길이 있는지 재 본다
key: SCORE-BOOST-022-WEB
role: web
goal: 첫 화면과 홈을 모양과 글을 바꾸지 않고 1700ms 아래로 줄일 작은 길이 있는지 재 본다
base: 83ec632ac7c5843172fbc642f112651dd366145d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-022-WEB — 첫 화면과 홈을 모양과 글을 바꾸지 않고 1700ms 아래로 줄일 작은 길이 있는지 재 본다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 짧게 재 보고, 작은 변경으로 첫 화면과 홈이 모두 1700ms 아래로 내려가면 넣는다. 아니면 제품 코드를 바꾸지 않고 숫자와 까닭만 보고한다. 화면의 모양과 글, 기존 시험의 기대 값, CSP, 공개 규칙(`public-ingress.yml`)은 바꾸지 않는다. 새 의존성은 더하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 중계 msg_ca6ba26413f7(아홉째 묶음). 느린 휴대폰 회선의 사람이 첫 화면과 홈을 더 빨리 본다. D208에 따라 첫 화면의 큰 변경은 하지 않는다.

## 현재 상황과 확인 근거

- 지금 값(8f, 20회): p75 2140ms, 첫 화면 2088~2156ms, 홈 1908~1960ms. 재는 명령은 `scripts/rsi_score_ux.mjs`다(왕복 150ms, 1.6Mbps, 빈 캐시, gzip). 도구와 기준표는 바꾸지 않는다.
- **이미 재 본 것이니 다시 재지 않는다.** `.fullops/tasks/SCORE-BOOST-010-DEV/qa/report.md`의 A~F와 `.fullops/tasks/SCORE-BOOST-014-DEV/qa/report.md`의 길 1(서버가 HTML을 줌, D208로 하지 않음)과 길 2(Tooltip과 ICU 떼기, -52ms).
- 010의 표: 첫 화면이 받는 것은 gzip 약 306KB이고 회선을 계속 꽉 채운다. 1.6Mbps는 약 200KB/s이므로 400ms를 줄이려면 그리기 전에 받는 양을 80KB쯤 줄이거나, 그리기에 필요 없는 것을 뒤로 미뤄야 한다. 큰 것은 `mount` 99KB와 `reducedMotion_stylex` 103KB, CSS 38KB다. 둘째 차례(화면 묶음)는 CSS가 온 뒤 약 1,000ms에 시작한다.

## 적용 기준과 예외

- 먼저 **줄일 수 있는 가장 큰 몫**을 셈한다: 공용 묶음 둘(`mount`, `reducedMotion_stylex`) 안에 무엇이 몇 KB씩 들어 있고, 첫 화면과 홈을 그리는 데 정말 필요한 것은 무엇인지 빌드 결과(소스맵이나 모듈 크기)로 본다. 필요 없는 몫을 모두 빼도 1700ms에 못 닿으면 거기서 멈추고 보고한다. 여러 번 되풀이해 재지 않는다.
- 볼 만한 길: (1) 첫 그리기에 쓰지 않는 코드를 늦게 부르기(휴대폰 메뉴의 펼친 부분, 알림, 모드 선택의 목록 등. 누를 때 기다림이 생기면 안 된다). (2) 화면 묶음을 CSS와 나란히 받기(첫 주소를 보고 `start`나 `home` 묶음을 미리 부르기). 회선이 꽉 차 있어 순서만 바꾸면 이득이 작을 수 있으니 셈부터 한다. (3) 그리기 뒤에 받아도 되는 묶음이 먼저 회선을 쓰고 있는지 보고 우선순위를 낮추기. (4) react 계열이 두 번 들어 있거나 개발용 코드가 섞였는지.
- 화면이 먼저 비었다가 채워지거나, 글이 늦게 바뀌거나, 자리가 밀리면(CLS) 안 된다. 점수만 좋아지고 사람에게는 늦어지는 변경(가장 큰 글만 먼저 그리기 등)은 하지 않는다.
- 넣는다면: 기준과 후보를 번갈아 재고, 8b와 8c 24/24가 그대로이며, 모든 화면의 첫 그림이 같은지(390과 1440, 한국어와 영어) 보고, `scripts/check_public_ingress.py --dist`를 통과시키고, `web/test/prepare.test.js`처럼 지킬 것이 있으면 시험을 하나 남긴다.

## 차례와 PC 나눠 쓰기

- **이 과제가 먼저 잰다.** 그동안 SCORE-BOOST-021-DEV는 도커와 빌드를 돌리지 않고 기다린다. 재기가 모두 끝나면 바로 `status`로 "재기 끝"이라고 알린다. 재기 전에 `docker ps`와 CPU를 보고, 다른 무거운 일(`mabu` 컨테이너 등)이 돌면 값이 튈 수 있으니 기준을 함께 재서 견준다. 그 컨테이너는 건드리지 않는다.
- 모두 합쳐 한 시간 안에 끝내는 것을 목표로 한다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`, 위의 보고서 둘

## 해야 할 일과 파일 소유권

- [ ] 묶음 안의 내용과 크기, 뺄 수 있는 가장 큰 몫의 셈
- [ ] 닿을 수 있으면 후보를 만들어 재기, 아니면 멈추기
- [ ] "재기 끝" 알리기
- 이 과제가 맡는 것: `web/vite.config.js`, `web/index.html`, `web/src/main.jsx`, `mount.jsx`, `app.jsx`, `ui.jsx`, `mode-select.jsx`, `pages/`, `web/test`. 건드리지 않는 자리: `internal/`, `adapters/`, `web/src`의 글 파일(`app-text.js`, `view.js`, `i18n/`)은 SCORE-BOOST-021-DEV가 맡는다

## 완료 기준과 검증

- 제품을 바꿨으면 `node --test web/test/*.test.js`, 공식 8f·8b·8c, 끝에 `fullops lint` 한 번. 바꾸지 않았으면 보고서와 `fullops lint`만.
- 멈출 때: 1700ms에 닿으려면 모양, 글, 서버, CSP, 의존성 가운데 하나를 바꿔야 할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-022-WEB/qa/report.md`(40줄 이하): 묶음 안의 크기 표, 셈, 잰 값(기준과 후보), 넣었는지와 까닭, 확인하지 못한 것

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-022-web/`에만 두고, 만든 임시 폴더는 경로를 보고한다(지우는 것은 lead가 한다). 비밀값, 키, 토큰은 읽지 않는다. 운영 서버에 접속하지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-022-WEB/qa/report.md`
- 남은 일:
