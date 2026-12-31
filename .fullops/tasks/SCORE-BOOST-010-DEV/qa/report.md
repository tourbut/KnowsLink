---
title: SCORE-BOOST-010-DEV 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [SCORE-BOOST-010-DEV]
summary: "첫 화면이 쓰지 않는 TextInput 묶음을 떼어 8f p75를 2,184ms에서 2,096ms로 줄였다. 1,800ms에는 못 미친다"
---

# SCORE-BOOST-010-DEV 검증 보고

이 PC(헤드리스 Chrome)에서 `scripts/rsi_score_ux.mjs`로 쟀다. 도구, 로그, 빌드는 `D:/workspace/KnowsLink/.devtools/score-boost-010-dev/`에 있다. SCORE-BOOST-009-WEB이 함께 돌아 값이 약 ±60ms 튀었으므로, 기준과 후보를 번갈아 쟀다.

## 처음 받는 파일(첫 화면 ko, gzip KB, 받기 시작 → 끝 ms)

| 차례 | 파일 | 기준 | 후보 |
|---|---|---|---|
| 1 (180ms) | CSS 38.0 · mount 99.0 · reducedMotion_stylex 102.7 · themeAdaptations 10.1 · index 5.6 · 그 밖 1.0 | 끝 1,800~1,986 | 같음 |
| 2 (CSS가 온 뒤 약 1,000ms) | start 4.3 · Card·container·presentation 4.6 · mcp-guide 11.8 · Collapsible 계열 · animatedLayout 9.4 | 끝 2,046 | 끝 1,902 |
| 2 | **TextInput 15.7 · useMobileKeyboard 10.8 · reducedMotion 14.0 · fieldParts 3.2 · useBusyAnnouncement 3.6** | 받음 | 받지 않음 |
| 합 | | 334KB | 306KB |

회선을 계속 꽉 채우므로 바이트 수가 곧 시간이다(30KB ≈ 0.15초). 홈은 289KB이고, 그 가운데 256KB가 두 화면이 함께 받는 공용 묶음이다.

## 후보마다 잰 값

| 후보 | 잰 값 | 결정 |
|---|---|---|
| A. 첫 화면에서 TextInput 떼기 | 첫 화면 가운데 값 2,256~2,272 → 2,112~2,156ms(-130ms), 홈은 그대로 | **넣음** |
| B. CSS를 화면 묶음마다 나누기(lead 후보 1) | Astryx 규칙 gzip 26.0KB 가운데 첫 화면이 21.0KB, 홈이 20.2KB를 쓴다. 줄일 몫은 약 5~6KB(25~30ms) | 재는 폭 안이라 넣지 않음 |
| C. 테마 CSS(gzip 8.6KB)에서 쓰지 않는 컴포넌트 빼기 | 앱이 테마 규칙의 컴포넌트 대부분을 써서 1~2KB | 넣지 않음 |
| D. 화면 밖 절에 `content-visibility:auto` | 첫 그리기의 긴 작업 141 → 117ms, LCP 약 -25ms. 절 밖으로 나가는 초점 테두리가 잘릴 수 있다 | 넣지 않음 |
| E. dict(영어 글 묶음) 나누기(lead 후보 2) | ko 화면은 dict를 받지 않는다(8f는 ko). 영어 화면만 36KB를 더 받는다 | 이번에 하지 않음(아래 후속) |
| F. 빌드 때 HTML로 첫 화면 그리기(lead 후보 3) | 셸 하나를 모든 주소가 쓰고, 첫 화면 내용은 로그인 상태·로그인 방법·언어에 따라 달라 서버 변경 없이는 틀린 내용이 보일 수 있다 | 하지 않음 |

A는 `pages/start.jsx`가 TextInput을 동적으로 불러오고, `loadPage(name, data)`가 화면을 그리기 전에 그 화면의 `prepare`를 기다리게 했다. 이메일 로그인이 켜진 서버(`EmailLogin`)와 코드 입력 화면(`verify`)에서는 그 묶음이 온 뒤에야 화면을 그리므로 칸이 늦게 나타나지 않는다. 운영 첫 화면 데이터는 `EmailLogin:false, Google:true`라(공개 `/web/api/`) 실제 사용자도 받는 양이 준다. 지난번에 하지 않기로 한 "이메일 칸 늦게 나타나기"와는 다르다.

## 앞뒤 값(8f 20회 p75, 8b·8c)

| 빌드 | 8f p75 | 첫 화면 가운데 | 홈 가운데 | 8b | 8c |
|---|---|---|---|---|---|
| 기준 4b65fecf | 2,188 · 2,184(번갈아 잰 8f만: 2,272 · 2,256) | 2,188 | 1,920 | 24/24, low44 0 | 24/24 |
| 최종(A) | 2,096 · 2,140 · 2,076, 가운데 **2,096** | 2,076~2,140 | 1,932~1,960 | 24/24, low44 0 (3회) | 24/24 (3회) |

## 확인

- 이메일 로그인이 켜진 첫 화면과 코드 입력 화면: 느린 회선에서 10ms마다 보니, 제목(main h1)이 처음 보이는 순간 `#email`과 코드 칸이 이미 있다(한·영).
- 운영 CSP 헤더를 붙인 가짜 서버, 새 프로필 Chrome: 첫 화면, 이메일 첫 화면, 코드 입력, 홈, 연결 동의, 친구를 한·영으로 열었다. 콘솔 오류 0. CSP 위반은 `style-src` 1건(첫 화면, 친구)인데 기준에도 똑같이 있다. Astryx `CodeBlock/highlightStyles.js`가 `<style>`을 넣으려다 막히는 것으로, Astryx 안이라 고치지 않았다.
- 같은 12화면을 390px와 1280px로 찍은 24장이 기준과 픽셀까지 같다. `node --test web/test/*.test.js` 35 통과, `vite build` 통과, `check_public_ingress.py --dist web/dist` 통과(47파일).

## 1,800ms에 못 미치는 까닭과 더 줄이려면

- 홈은 공용 묶음 256KB만으로 마지막 바이트가 약 1,830ms에 온다. 공용 묶음은 react-dom(최소화 202KB), Astryx 공용(Button이 부르는 Tooltip → Layer·motion·keyboard, ICU 메시지 해석기 약 32KB), Astryx 테마·한국어 글이다. 새 의존성이나 Astryx를 고치지 않고는 줄일 수 없다.
- 첫 화면은 바이트가 다 온 뒤 약 120~140ms를 그리기에 쓴다. 대부분 긴 한국어 글의 배치(글자 모양 계산 84곳)와 탭 목록이 커밋 중에 읽는 크기 값이다.
- 1,800ms에 닿으려면 다음 가운데 하나가 필요하다: (1) 서버가 `/`에 첫 화면 내용을 그린 HTML을 주기(서버 변경), (2) Astryx Button과 Tooltip·Layer 고리 끊기나 더 가벼운 화면 라이브러리(라이브러리 변경, 약 30KB), (3) 공개 경로에서 brotli로 주기(운영 설정). 후속 후보: 영어 화면의 dict 36KB를 화면 묶음마다 나누기(Go 표와 TestWebDictionary도 바꿔야 함).
