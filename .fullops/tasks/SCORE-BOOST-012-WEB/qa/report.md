---
title: SCORE-BOOST-012-WEB 검증 보고
status: draft
updated: 2026-12-31
owner: web
tasks: [SCORE-BOOST-012-WEB]
summary: "web/test/prepare.test.js가 loadPage 뒤 이메일 로그인 start와 verify에 입력 칸이 그려지고 꺼진 start는 TextInput을 받지 않음을 단언한다. prepare 대기 줄을 빼면 2개가 실패하고 되돌리면 3개가 통과한다"
---

# SCORE-BOOST-012-WEB 검증 보고
증거는 `D:/workspace/KnowsLink/.devtools/score-boost-012-web/`(`mutated.txt`, `restored.txt`)에 있다.
## 방식
- Node는 .jsx를 못 읽으므로 시험이 `node:module`의 `registerHooks`로 `src/**/*.jsx`를 vite `transformWithOxc`로 바꾸고, `@astryxdesign/core/*`와 CSS를 빈 모듈로 바꾼다. TextInput 대역은 `<input id>`를 그리고 불렸음을 적는다. 새 의존성 없음, `web/src` 변경 없음.
- 시험마다 `?v=<이름>`으로 새 모듈 그래프를 써서(start.jsx가 TextInput을 모듈 변수에 남기므로) 세 경우가 서로 가리지 않는다. 화면은 app.jsx처럼 AppContext 안에서 `renderToString`으로 그린다.
## 결과 — `node --test web/test/prepare.test.js`
- 그대로: 3개 통과(꺼진 start는 TextInput을 받지 않고 `<input>`이 없음 / 켜진 start에 `<input id="email"` / verify에 `<input id="code"`).
- `web/src/pages/index.js`의 `await prepare[name]?.(data);`를 뺐을 때: 켜진 start와 verify 2개 실패(`Element type is invalid ... got: undefined`), 꺼진 start 1개 통과. `git checkout`으로 되돌린 뒤 다시 3개 통과.
- 전체 시험과 `fullops lint`는 lead 허락을 받은 뒤 돌린다(아래에 덧붙임).
