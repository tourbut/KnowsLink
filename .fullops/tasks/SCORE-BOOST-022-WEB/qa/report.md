---
title: SCORE-BOOST-022-WEB 검증 보고
status: draft
updated: 2027-01-01
owner: web
tasks: [SCORE-BOOST-022-WEB]
summary: "공용 묶음에서 뺄 수 있는 가장 큰 몫(gzip 28.5KB)을 모두 빼도 첫 화면 1,944ms, 홈 1,768ms라 1,700ms에 못 닿는다. 제품 코드는 바꾸지 않았다"
---

# SCORE-BOOST-022-WEB 검증 보고

**결론: 못 닿는다. 제품 코드를 바꾸지 않았다.** 첫 그리기에 쓰지 않는 코드를 모두 뺀 상한 후보도 첫 화면 1,944ms, 홈 1,768ms다. 도구·빌드·로그는 `D:/workspace/KnowsLink/.devtools/score-boost-022-web/`에 있다(`analyze.mjs`는 모듈별 크기, `sum.cjs`는 화면별 합, `stubs-*.mjs`는 후보).

## 공용 묶음 안(기준 83ec632a, 모듈 gzip은 따로 압축한 값이라 묶음 합보다 크다)

| 묶음(gzip) | 큰 모듈(gzip KB) | 첫 그리기에 필요한가 |
|---|---|---|
| mount 96.7 | react-dom 97.1 · scheduler 2.3 · Theme 2.5 · app.jsx 2.2 · ko-KR 글 5.5 · knowslink 토큰 3.6 · lucide 아이콘 약 4 | 필요 |
| 〃 | **테마 생성기** generateThemeRules 9.3 · declarationBoundary 3.3 · defineTheme 2.5 · statusRole* 3.7 · statusColor 1.7 · dataTokens 등 약 3 · theme-neutral 원본 3.5 | **필요 없음.** 미리 빌드한 테마(`__built`)는 CSS를 만들지 않는다. theme-neutral 원본이 읽힐 때 `defineTheme`을 불러 끌려온다. 쓰는 것은 그 `icons`뿐이다 |
| themeAdaptations 9.8, defineSyntaxTheme 0.7 | 위 생성기가 부름 | 필요 없음(모드 선택이 늦게 받는 Selector가 일부를 따로 씀) |
| ui 98.9 (예전 reducedMotion_stylex) | Layer 약 17 · ICU 해석기 약 13 · hitArea 6.2 · Button 4.8 · react 4.1 · MobileNav 3.4 · focusReturn·pressFeedback·selectionLock 약 10 | 필요. TopNav, MobileNav, Button이 정적으로 부르고, ICU는 Astryx 글이 바로 쓴다(014 길 2) |
| 첫 화면 묶음 약 48 | mcp-guide 12.2 · Collapsible 13.1 · animatedLayout 9.2 · useScrollableArea 4.1 | 필요. 탭 목록과 접는 절이 첫 그림에 보인다. 늦추면 나중에 채워진다 |

## 셈과 잰 값

- 처음 받는 양(CSS 포함): 첫 화면 297.0KB, 홈 282.5KB. 뺄 수 있는 몫은 테마 생성기와 theme-neutral 토큰 객체 합 **28.5KB**뿐이다(상한 후보: 첫 화면 268.7KB, 홈 253.9KB).
- 회선이 꽉 차 있어 시간은 바이트에 따른다. 1,700ms에 닿으려면 첫 화면은 약 80KB, 홈은 약 45KB를 줄여야 하므로 28.5KB는 둘 다에 모자란다. 비율을 확인하려고 상한 후보를 한 번 쟀다.
- 상한 후보 `dist-max`: 빌드에서 `generateThemeRules.js`를 던지는 빈 함수로, theme-neutral 원본을 `{icons}`만 주는 판으로 바꿨다(새 의존성 없음, 제품에 넣지 않음). 공식 `scripts/rsi_score_ux.mjs`로 기준과 한 번씩 이어서 쟀다(`mabu-dev-mut-run` 컨테이너가 돌았고 CPU 11%).

| 빌드 | 8f p75 | 첫 화면 가운데 | 홈 가운데 | 8b | 8c |
|---|---|---|---|---|---|
| 기준 `dist-base` | 2,104 | 2,104 | 1,924 | 24/24, low44 0 | 24/24 |
| 상한 후보 `dist-max` | 1,944 | 1,944 | **1,768** | 24/24, low44 0 | 24/24 |

- 28.5KB로 -160ms이므로 약 5.6ms/KB다. 남은 차이는 첫 화면 -244ms(약 44KB), 홈 -68ms(약 12KB)다. 첫 화면은 react-dom, Astryx 공용 부품, 보이는 화면 묶음밖에 남지 않는다.
- 다른 길: (2) 화면 묶음을 CSS와 나란히 받기와 (3) 우선순위 낮추기는 회선이 빈 틈이 없어 바이트를 줄이지 못한다. 모드 선택(Selector 약 34KB)은 이미 그린 뒤 받는다. (4) react는 한 벌(react 4.1, react-dom 97.1, production)이고, 개발용 코드는 없다.
- 넣지 않은 까닭: 두 화면 모두 1,700ms 아래라는 기준에 못 닿는다. 닿으려면 014의 서버 HTML(D208로 하지 않음)이나 Astryx·화면 라이브러리 변경이 필요하다.
- 후속 후보: 상한 후보만으로 두 화면이 약 -160ms다. 모양과 글은 바뀌지 않고, 빌드 바꿔치기라 Astryx를 올릴 때마다 다시 확인해야 한다(`layer-rules.js`와 같은 위험). 넣을지는 lead가 정한다.
- 확인하지 못한 것: 24장 스크린숏 가운데 `landing-ko.png` 하나가 기준과 3바이트 다르다(나머지 23장은 같다). 재기마다 흔들리는 것인지 가리지 않았으니 넣게 되면 먼저 가린다. 번갈아 여러 번 재지 않았다(재는 폭은 지난 보고서 기준 ±60ms).
