# SCORE-BOOST-022-WEB 리뷰 보고

- base: eca1e9d723d1150bd9bb72e91470d7e97e15c1da
- head: 568cb4fd7109561dda407b81c0d1e947fed594b1
- snapshot: D:/workspace/.fullops-review-5d749fc7
- 검토자: 구현자 세션 93f39d7c…와 다른 Orca worker 세션

## 요약

제품 코드를 바꾸지 않고 "공용 묶음에서 첫 그리기에 필요 없는 몫(테마 생성기와 theme-neutral 토큰 객체, 28.5KB)을 다 빼도 첫 화면 1,944ms·홈 1,768ms라 1,700ms에 못 닿는다"고 보고한 변경이다. 바뀐 파일은 `qa/report.md`, `web.r0.md`, `route.json` 셋뿐이다. 적용 규칙: 지시서 `web.r0.md`의 적용 기준·완료 기준, `targets.json`.

직접 확인: 다시 재지 않고, 도커와 빌드를 돌리지 않았다. `D:/workspace/KnowsLink/.devtools/score-boost-022-web/`의 `out-base-1/result.json`, `out-max-1/result.json`, `dist-*.json`, `analyze.mjs`, `sum.cjs`, `stubs-*.mjs`를 읽고, `node sum.cjs base max gtr tn`(JSON만 읽음)과 모듈 크기 집계를 직접 돌렸다. `scripts/rsi_score_ux.mjs`의 8f 부분과 `web/src`의 CodeBlock·dict 사용 자리를 읽었다.

## 발견 사항

- low [기록] `qa/report.md:21` 표의 "Layer 약 17"이 작다. Layer·Tooltip·keyboard·MobileNav·gestures 계열은 모듈별 압축 합 60.0KB, 묶음 압축비 0.53으로 줄이면 약 32KB다. Astryx 안에서 정적으로 불려 라이브러리를 바꾸지 않고는 미룰 수 없고, 다 빼도 첫 화면은 약 1,767ms라 결론은 그대로다.
- low [nit] `qa/report.md:30-33` "가운데"는 10개 중 5번째 값이다(참 중앙값과 0~2ms 차). 28.5KB도 화면별로 28.3·28.6KB다.
- critical·high·medium 없음.

## 결론

accept. 미해결은 low 2건이고 병합을 막지 않는다. 처분: 둘 다 기록 정정만 하면 되고 후속 과제는 필요 없다.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다. 제품 코드가 바뀌지 않은 보고서라 짧게 본다. 다시 재지 않고, 도커와 빌드를 돌리지 않는다(다른 과제가 같은 PC에서 시험을 돌린다).

1. 맞다. 8f p75 기준 2,104·상한 1,944, 8b 24/24 low44 0, 8c 24/24가 두 `result.json`의 summary와 같다. 첫 화면·홈 "가운데"는 10개씩 정렬한 5번째 값(2,104/1,924, 1,944/1,768)과 같다(low nit). `sum.cjs`를 다시 돌려 처음 받는 양 297.0/282.5KB(기준), 268.7/253.9KB(상한)를 얻었다. 표의 모듈 크기(react-dom 97.1, generateThemeRules 9.3, ko-KR 5.5, MobileNav 3.4, ICU 7.0+2.7+2.7+0.7 등)도 `dist-base.json`과 맞는다. 스크린숏은 `landing-ko.png`만 668,340→668,337바이트로 다르고 나머지 23장은 크기가 같다(보고서대로).
2. 맞다. 놓친 것 가운데 가장 큰 몫은 Layer 계열이다. Layer·Tooltip·keyboard·MobileNav·gestures를 모두 합치면 묶음 기준 약 32KB다(표의 17KB보다 크다, low). 그러나 MobileNav 토글이 첫 그림에 보이고 Layer는 Astryx의 MobileNav·Text(TruncationTooltip)가 정적으로 부르므로 라이브러리를 바꿔야 한다. 모두 빼도 첫 화면은 1,944−32×5.6 ≈ 1,767ms다. 첫 화면 묶음 안의 CodeBlock(약 14KB, Collapsible 묶음에 같이 듦)은 `start.jsx:156`의 MCP 주소 CodeBlock이 첫 그림에 보이니 필요하다는 판단이 맞다. 영어 글 묶음 `dict` 36.6KB는 영어일 때만 불리고 8f는 한국어로만 잰다(`rsi_score_ux.mjs`의 `newTab('ko')`). react는 한 벌이고 개발용 빌드가 없다는 것도 맞다.
3. 아니다. 상한 후보의 10번은 첫 화면 1,912~2,008ms, 홈 1,748~1,800ms로 가장 빠른 값도 1,700ms 위다. 첫 화면은 기준선까지 244ms가 남아 재는 폭(±60ms)의 네 배다. 기준 한 번의 p75(2,104)도 지시서의 20회 값(2,140)과 40ms 안이다. 홈 하나만 보면 68ms라 가깝지만, 기준은 두 화면 모두여서 결론이 바뀌지 않는다.
4. 맞다. `git diff --stat 83ec632a 568cb4fd`는 `.fullops/tasks/SCORE-BOOST-022-WEB/` 아래 `qa/report.md`, `route.json`, `web.r0.md` 셋뿐이다. `web/`, `internal/`, `adapters/`, `scripts/`는 바뀌지 않았다. 상한 후보의 바꿔치기(`stubs-*.mjs`)는 `.devtools` 안의 빌드 플러그인으로만 쓰였다.
