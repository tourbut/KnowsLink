# SCORE-BOOST-010-DEV 리뷰 보고

- base: cc60ce81199c451cc81fa9d789270825ba8758d8
- head: 859a915680e491277dcaa67d58bc3cb50dcea0af
- snapshot: D:/workspace/.fullops-review-729f5551

## 요약

`start.jsx`가 TextInput을 동적 import로 받고, `loadPage(name, data)`가 그 화면의 `prepare`를 기다린 뒤 그리게 한 변경이다. 코드 3파일을 모두 읽었고 `app.jsx`의 화면 전환 길 전체와 `main.jsx`의 미리 받기를 따라갔다. 웹 단위 시험 35개를 snapshot에서 돌려 모두 통과했다. snapshot에 node_modules가 없어 빌드는 직접 돌리지 않았고, 구현자의 `dist-final`에 `check_public_ingress.py --dist`를 돌려 47파일 통과를 확인했다.

## lead가 꼭 보라고 한 것에 대한 답

1. prepare를 거치지 않는 길: 없다. `setView`는 `run` 안 한 곳뿐이고, 링크·`follow`·뒤로 가기(popstate)·언어 바꾸기(`/lang/` 주소)·폼 답·오류 화면(`errorView`)·429 모두 `loadPage(v.page, v.data)`를 지난다. `loadPage`는 묶음이 이미 `pages`에 있어도 매번 `prepare[name]`을 부르므로, 이미 받은 start 화면에 `EmailLogin`이 켜진 자료가 와도 받고 나서 그린다. agents·connect·talk 묶음이 같은 TextInput 모듈을 정적으로 들여와도 start.jsx의 지역 변수는 prepare가 채우므로 문제없다. 한 번 채운 뒤에는 다시 그리기(모드 바꾸기, 상태 변경)에서 비지 않는다. `vite.config.js`의 used-astryx-css 정규식이 `import('...')`도 따라가 TextInput의 CSS 규칙도 남는다.
2. 받기 실패: `loadTextInput`이 던지면 `loadPage`가 던지고, 기존 catch로 가서 링크로 연 화면은 한 번 새로 고침, 폼 답이나 두 번째 실패는 network 오류 화면이 된다. 실패하면 `TextInput`이 undefined로 남아 다음 `run`에서 다시 import한다. 묶음 받기 실패와 같은 복구다.
3. 늦게 나타나지 않음: 코드로 맞다. `setView`가 `await Promise.all([loadPage(...)])` 뒤에만 오므로 start(EmailLogin)와 verify는 TextInput이 온 뒤 한 번에 그려진다.
4. 보고서 수치: `.devtools/score-boost-010-dev/run-*/result.json`의 8f p75가 기준 2,188·2,184, 최종 2,096·2,140·2,076이고 8b 24/24 low44 0, 8c 24/24로 보고서와 같다. 1,800ms에 못 미친 것을 요약과 끝 절에 바르게 적었다. base..head에서 `scripts/`와 `web/test/`는 바뀌지 않았다.
5. 기존 시험 단언은 그대로다. 새 파일 이름(`TextInput-*.js`, `useMobileKeyboard-*.js`, `fieldParts-*.js`, `useBusyAnnouncement-*.js`)은 공개 주소 규칙에 맞는다(dist-final 검사 통과). start 청크는 이 묶음들을 정적으로 들여오지 않는다.
6. 새 갈래를 지키는 자동 시험은 없다. 아래 low 1건으로 적었다.

## 발견 사항

- low, `web/src/pages/start.jsx:15-21` [시험 공백]: prepare 갈래를 지키는 자동 시험이 없다. 지금은 맞지만, 같은 묶음의 다른 화면이나 Start의 다른 조건에서 `<TextInput>`을 쓰면서 prepare를 고치지 않으면 undefined 요소로 React가 던지고 오류 경계가 없어 화면 전체가 빈다. 다음에 이 파일을 고칠 때 `test/pages.test.js`에 start.jsx에서 `<TextInput`을 쓰는 컴포넌트가 Start·Verify뿐인지 읽는 단언을 두면 된다. 막을 일은 아니다.

## 결론

accept. high 0, low 1.

빌드를 snapshot에서 직접 돌리지 않았다(node_modules 없음). `dist-final`(17:29)은 커밋(17:34) 전 작업 트리에서 만든 것이라 커밋과 바이트가 같다는 것은 확인하지 않았다.
