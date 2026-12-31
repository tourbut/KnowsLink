# SCORE-BOOST-012-WEB 리뷰 보고

- base: b3cfcbcf1264a95010fc85df1ca487237d0b46ea
- head: dfaaefc128ce597fffc2aa39543f01f3b55a36fa
- snapshot: D:/workspace/.fullops-review-4bb9df65

## 요약

바뀐 코드는 새 시험 `web/test/prepare.test.js` 하나다(나머지 둘은 과제 기록). 제품 코드(`web/src`)와 기존 시험은 b3cfcbcf..dfaaefc1 사이에 바뀌지 않았다. 시험은 `registerHooks`로 `src/*.jsx`를 vite `transformWithOxc`로 미리 컴파일해 싣고, `@astryxdesign/core/*`와 CSS를 대역으로 바꾼 뒤, `loadPage`가 끝난 시점에 TextInput 대역이 실렸는지와 SSR 결과에 `<input id=...>`가 있는지를 본다. 시험마다 `?v=<이름>`을 src 모듈 전체에 퍼뜨려 모듈 그래프를 따로 쓰므로 `start.jsx`의 모듈 변수 `TextInput`가 시험 사이에 남지 않는다.

확인한 것(web 워크트리 `C:/Users/shin/orca/workspaces/KnowsLink/web`, HEAD dfaaefc1, Node 24.13.0, vite 8.4.0):

- `node --test test/prepare.test.js`: 3/3 통과, 세 번 되풀이해도 같음. 경고 출력 없음.
- `node --test test/*.test.js`(Makefile `test-web`과 같은 꼴, 기본 프로세스 격리): 38/38 통과.
- 변이 시험(scratchpad 사본에서 제품 코드를 한 줄씩 망가뜨림), 모두 실패로 잡혔다:
  - `loadPage`에서 `await prepare[name]` → `prepare[name]`: 2건 실패
  - `loadPage`가 prepare를 부르지 않음: 2건 실패
  - `loadGroup`이 `m.prepare`를 합치지 않음: 2건 실패
  - `start.jsx`의 `prepare`를 `{}`로: 2건 실패
  - `EmailLogin`을 `Google`로 잘못 봄: 2건 실패
  - `start`가 늘 TextInput을 실음: 1건(이메일 없는 첫 화면) 실패
  - `verify`의 prepare 삭제: 1건(코드 입력) 실패
  - `loadTextInput`이 import를 기다리지 않음: 2건 실패

## 발견 사항

없음.

참고(결함 아님):

- `registerHooks`는 Node 22.15.0에 들어왔고 Stability 1.1(Active development)이다. CI는 Node 22.22.2, Dockerfile은 24.23.0이라 둘 다 지원 범위다. 다만 1.1이라 판 올림에서 hook 모양이 바뀔 수 있고, 그때는 이 시험이 시끄럽게 깨진다. Node 22에서는 이 리뷰에서 직접 돌려 보지 않았다(로컬에 22가 없다). Docker 빌드는 web 시험을 돌리지 않는다.
- 대역이 내보낼 이름은 oxc 출력의 `import {…} from "@astryxdesign/core/X"` 꼴(큰따옴표, 한 줄)을 정규식으로 읽는다. 출력 꼴이 바뀌면 이름 목록이 비어 대역이 `export const ;` 문법 오류가 되므로 조용히 통과하지 않고 실패한다. vite가 8.4.0으로 고정돼 있어 지금 위험은 낮다.
- hook은 프로세스 전역이지만 `node --test`의 기본 격리(파일마다 자식 프로세스) 아래서는 다른 시험 파일에 닿지 않는다. `--test-isolation=none`으로 한 프로세스에서 돌리면 `labels.test.js`의 1건이 실패하는데, 새 시험을 빼고 돌려도 똑같이 실패하므로 이번 변경과 무관하다.
- 더 짧은 길: `pages/index.js`의 `loaders`가 모듈 안에 닫혀 있어 주입할 틈이 없다. 실제 `start.jsx`를 컴파일해 싣는 것 말고는 `prepare` 빠짐과 `EmailLogin` 판단을 함께 지킬 방법이 마땅치 않다. 79줄이 과하다고 보지 않는다.

## 결론

accept. high 0.

## lead가 꼭 보라고 한 것

1. 지킨다. 위 변이 8건이 모두 실패로 잡혔고, 대역 때문에 늘 통과하는 자리는 찾지 못했다(TextInput 대역이 실렸는지를 `?v=`별로 따로 센다).
2. CI Node 22.22.2·Dockerfile Node 24.23.0 모두 `registerHooks` 지원 판이다(Stability 1.1). `transformWithOxc`는 고정된 vite 8.4.0에 있다. Node 24.13.0에서 경고 없음. Node 22 실행은 확인하지 않았다.
3. 기본 프로세스 격리에서 영향 없음. `web/test/*.test.js` 함께 38/38 통과.
4. 더 짧고 같은 힘의 방법은 찾지 못했다.
5. 제품 코드와 기존 시험은 그대로다.
