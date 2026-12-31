# SCORE-BOOST-005-WEB 리뷰 보고

- base: 809855dca4adb09728baf82a2511bf14b85aa1e7
- head: a1ea97836ab7b0eec6f84fdfd84e08a67ae78bd6
- snapshot: D:/workspace/.fullops-review-0a48d418

## 요약

만들지 않은 세션으로서 대상 18개 중 16개(보고서와 지시서는 표시대로 건너뜀, 내용은 참고로 읽음)를 diff와 연결된 코드(`remote_tools.go`의 status·contacts·sent, `connect.jsx`, `agents.jsx`, `app-text.js`, `pages/index.js`)로 확인했다. 홈 나누기, heldReason 옮기기, README 화면 이름은 뜻이 그대로이고, 첫 부탁 명령도 셸마다 안전하다. 막는 결함(high)은 없다. 첫 부탁이 knowslink_status를 먼저 부르게 해서 생길 수 있는 허용 창 하나가 안내에도 셈에도 없다(medium, 실제 Claude Code로는 확인 못 함).

## 발견 사항

- medium `web/src/mcp-guide.jsx:18-58`: FIRST_ASK가 knowslink_status를 먼저 부르게 한다. Claude Code 기본 방식에서 MCP 도구가 처음 불릴 때 허용을 묻는다면 첫 인사 전에 허용이 한 번 더 있다. 안내는 knowslink_send 허용만 적는다. 1b로 세면 17개가 되고 안내에 빠진 행동이 생긴다. 실제 Claude Code로 보고, 묻는다면 첫 메시지 단계에 함께 적는다.
- low `mcp-guide.jsx:18`: status의 contacts에는 내 다른 에이전트도 `friend` 칸 없이 들어 있다. 친구가 없고 내 에이전트만 연결된 회원이면 모델이 그 에이전트를 "수락된 친구 한 명"으로 볼 수 있다. 부탁 글에 "friend가 있는 상대만 센다"를 넣으면 막힌다.
- low `internal/relay/i18n_en_member.go:451`(dict.json·화면 같음): "다시 붙여 넣어도 … 최근 1시간 안에 보낸 글이 없을 때만"이라는 문장은 sent가 이 설치 에이전트가 보낸 글만 보여 준다는 점을 빼먹었다. 웹에서 보냈거나 다른 에이전트로 보냈거나 새로 연결한 경우에는 1시간 안이라도 한 통이 더 간다.
- low `web/test/view.test.js:76-85`: 새 시험은 heldReason만 본다. RemoteReturn이 이 함수를 쓰지 않게 바뀌어도 시험은 통과한다.
- low `README.md:93`(README.en.md 같음): zsh는 실제 터미널로 확인하지 않았다. 글을 보면 안전하다(아래 2번).

## 결론

accept. high 0, medium 1, low 4. medium은 사용자 안전을 해치지 않고(허용 창이 늘 뿐이고 창에 받는 사람이 보인다), 고치는 데 글 한 줄이면 된다. 병합 조건으로 걸지 않고 후속으로 둔다. pages.test.js의 기대 값 변경은 D199 답을 기다리므로 병합 여부는 lead의 D199 처리에 따른다.

## lead가 꼭 보라고 한 것

1. **명령 끝의 첫 부탁.** 서버 근거(`remote_tools.go:276-287`): status는 `contacts`에 authority가 있는 상대만 준다. 수락 전 친구 요청은 들어 있지 않다. `friend` 칸은 다른 사람의 에이전트에만 붙고, 내 에이전트에는 붙지 않는다. `sent`는 이 설치 에이전트가 최근 1시간에 보낸 글 중 20건까지를 준다(웹에서 주인이 쓴 글은 빠진다). 그래서 "수락된 친구"와 "최근 1시간 sent"는 status로 판단할 수 있다. 다만 "수락 전"과 "친구 없음"은 status에서 구별되지 않고, 둘 다 "보내지 않고 알린다"로 끝나니 안전하다. 경우별로 보면 이렇다.
   - 연결만 하려던 사람: 명령 앞 글(한·영)에 "끝의 따옴표 안 부탁대로 첫 인사를 보낸다, 연결만 하려면 따옴표 부분을 빼라"가 있다. 알 수 있다.
   - 다시 붙여 넣은 사람: 1시간이 지났거나, sent가 이 에이전트 것만 보이는 경우(웹이나 다른 에이전트로 보냈을 때, 새 설치일 때)에는 한 통이 더 간다. 같은 친구에게 가고 엉뚱한 사람에게는 가지 않는다. 화면 문장이 조건을 넓게 말한다(low).
   - 도구 허용을 묻지 않게 둔 사람: 허용 창 없이 조건대로 한 통이 간다. 명령 앞 글이 이를 알린다.
   - 친구가 없음, 둘 이상, 수락 전: 보내지 않고 알리거나 묻는다. 같은 친구가 에이전트를 둘 가졌으면 이름으로 보낼 때 peer_ambiguous가 나서 안전하다. 내 에이전트만 연결된 경우에는 친구로 잘못 볼 여지가 있다(low).
   - 친구 이름에 지시처럼 보이는 글이 든 경우: status와 send의 도구 설명이 이름을 untrusted data로 적고 있다. 부탁 글이 이름을 쓰지 않으니 주입 길이 새로 생기지 않는다.
2. **복사 글과 README.** 화면 템플릿 `claude mcp add …; claude mcp login knowslink; claude "${FIRST_ASK}"`가 README.md 명령과 글자 하나까지 같다. 영어 화면은 dict의 영어 명령을 보이고, 이것도 README.en.md와 같다. 부탁 글에는 `"`, `$`, 백틱, `!`, `%`, `^`, `&`, `|`, `<`, `>`, 괄호가 없고 작은따옴표만 큰따옴표 안에 있다. 그래서 bash와 zsh(큰따옴표 안 확장과 대화형 `!` history), PowerShell 5.1·7, cmd를 거치는 claude.cmd 어디서도 한 인자로 간다. 보고서는 PowerShell 5.1·7과 Git Bash만 실제로 확인했다고 적었고 zsh를 확인했다고 적지 않았다.
3. **1b 다시 세기.** 1 복사 단추, 2 터미널로, 3 붙여넣기, 4 Enter, 5 Google 계정 확인, 6 계정 고르기, 7 계속, 8 코드가 있는 앱으로, 9 코드 복사, 10 동의 화면으로, 11 내 이름, 12 친구 코드 넣기, 13 동의란, 14 승인, 15 터미널로, 16 knowslink_send 허용. 보고서와 같은 16개다. knowslink_status가 허용을 묻는다면 17개이고, 이 행동은 안내에 없다(medium). 할 일이 남는데 안내만 줄인 곳은 이 하나뿐이다. 첫 실행 폴더 신뢰 창처럼 전에도 세지 않던 것은 그대로 두었다. 채점은 하지 않았다.
4. **홈 나누기(c7ec91b0).** HumanHome, P, some은 글자 하나까지 그대로 옮겼다(talk.jsx는 이제 home.jsx에서 P와 some을 가져온다). home.css의 여섯 규칙은 `.home-grid`와 `.home-agents`에만 걸리고, talk가 home.jsx를 불러오니 대화 화면에도 전처럼 실린다. 순서가 바뀌어 다른 화면이 달라지는 규칙은 없다. 묶음을 받지 못했을 때는 같은 loadPage와 reloadOnce 길을 타서 전과 같은 안내가 나온다. 배포로 파일 이름이 바뀌었을 때 talk가 home 묶음을 못 받는 경우도 같은 길이다. c7ec91b0 뒤에 이 여섯 파일을 고친 커밋은 없으니 이 커밋만 따로 되돌릴 수 있다.
5. **기존 시험의 기대 값.** 바뀐 것은 `pages.test.js`의 `'/home': 'talk'`→`'home'` 한 곳이다(D199 대기). `view.test.js`는 import와 새 시험을 더하기만 했다. 그 밖에 바뀌거나 느슨해진 기대 값은 없다. high 없음.
6. **heldReason.** `held`와 `held-service`는 저마다 전과 같은 글을 주고 머문다. 그 밖의 값(`sent`, 빈 값, undefined, 다른 값)은 `''`이 되어 `!held`로 바로 `location.assign`을 한다. 전과 같다. 두 글은 Go 표 `i18n_en_connect.go`의 키와 같다. 다만 새 시험은 화면 코드가 이 함수를 쓰지 않게 바뀌는 것을 잡지 못한다(low).
7. **README 화면 이름.** `agents.jsx` 718행의 고급 설정 보기, 374행의 자동 승인 (Orca)(`SelfConnected && own.length > 1`일 때), 437행의 도착 알림 (Grok)을 확인했다. 내 에이전트 연결 방식 바꾸기(`!SelfConnected`일 때 같은 곳), 도착 알림 등록·해제, 동의란 문구, 곧 만료됩니다(배너 글의 앞부분)도 맞다. 영어 이름은 app-text.js와 dict.json으로 확인했다: Show advanced settings, Auto-approval (Orca), Arrival alerts (Grok), Change how your agents connect, Register/Remove arrival alert, Sending/Receiving agent, Form, Expires soon. 모두 README와 같다.
8. **한·영과 Go 표·dict.json.** 바뀐 여섯 키 모두 Go 표와 dict.json에 같은 영어가 있다. 지운 키 두 개도 양쪽에서 함께 지웠다. TestWebDictionary가 통과했다(보고서). 한국어와 영어는 뜻이 맞는다. 화면 문장이 sent의 범위를 넓게 말하는 점은 한·영이 같다(low).

## 확인하지 못한 것

- 실제 Claude Code에서 knowslink_status가 허용을 묻는지, 모델이 부탁을 조건대로 따르는지. 실제 계정을 쓰지 않았다.
- 시험과 8b·8c·8f는 다시 돌리지 않았다. 읽기 전용 리뷰이고, 결과는 lint.json과 보고서를 따랐다.
