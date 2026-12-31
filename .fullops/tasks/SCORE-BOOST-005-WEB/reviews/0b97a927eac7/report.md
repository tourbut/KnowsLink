# SCORE-BOOST-005-WEB 리뷰 보고

- base: 5e8aec32b8831b171ed4c3dfe327d9be5d444f77
- head: 0b97a927eac76c6043345370822d28a3046d66e1
- snapshot: D:/workspace/.fullops-review-816ac604

앞선 리뷰 a1ea97836ab7 뒤 달라진 파일과 남은 지적만 대상이다.

## 요약

리뷰 대상 11개 중 9개를 읽었다. 나머지 둘(qa/report.md와 web.r1.md)은 표시대로 건너뛰었지만 내용은 참고로 읽었다. 확인한 곳은 수정 커밋 d66a3640과 4f33f05a, 그리고 이어진 서버 코드다. 서버 코드는 `remote_tools.go`의 contacts·friendName·sentTexts, `remote_auth.go`의 동의 화면과 approveRemote, `human.go`의 authority, `web_api.go`의 apiWriter, `api.js`, `i18n.js`다. 막는 결함(high)도 medium도 없다. 앞 리뷰의 medium 하나와 low 둘은 고쳐졌다. 새로 low 하나가 나왔다: 다시 붙여 넣기의 기본 길이 새 에이전트를 만든다는 것이 안내에 드러나지 않는다. 앞 리뷰의 low 하나(heldReason 시험)는 그대로 남았다.

직접 돌린 것: head에서 `node --test web/test/*.test.js`가 28개 모두 통과했다. 또 `git merge-tree`로 main(SCORE-BOOST-006-DEV 포함)과 합친 트리(cc44d217)를 `.devtools/review-score-boost-005-web-merge/`에 풀어 `go test ./internal/relay/`를 돌렸고 ok였다. TestWebDictionary도 여기에 들어 있다.

## 발견 사항

- low `web/src/mcp-guide.jsx:26`(`i18n_en_member.go:451`, dict.json, README 두 곳 같음): 다시 붙여 넣으면 `claude mcp login`이 OAuth를 처음부터 다시 돈다. Claude Code 문서가 "설정된 서버의 OAuth 흐름을 실행한다"고 적는다. 동의 화면은 내 에이전트가 있으면 "새 에이전트로 연결"을 기본으로 고른다(`remote_auth.go:601`, `:633`). 그대로 승인하면 새 에이전트가 생긴다(`:811-815`). 친구 관계는 회원 단위라 새 에이전트도 바로 그 친구에게 보낼 수 있다(`human.go:143-148`). 새 에이전트의 sent는 비어 있으니 첫 인사가 한 통 더 가고 에이전트도 하나 더 생긴다. "새로 연결했으면 한 통이 더 갈 수 있다"는 말은 틀리지 않다. 그러나 읽는 사람은 다시 붙여 넣기의 기본 길이 바로 그 "새로 연결"이라는 것을 알 수 없다. 이렇게 적으면 맞는다: "다시 붙여 넣으면 동의 화면을 다시 거친다. 새 에이전트로 승인하면 한 통이 더 간다. 이어 쓰려면 '기존 에이전트 이어 쓰기'를 고른다." 막는 결함은 아니다. 같은 친구에게 같은 인사 한 통이 갈 뿐이고, send 허용 창에 받는 사람과 글이 보인다.
- low `web/test/view.test.js:83-92`(앞 리뷰에서 이월): heldReason 시험은 함수만 본다. `connect.jsx:217`이 이 함수를 쓰지 않게 바뀌어도 시험은 통과한다. 재작업 1 지시서의 할 일에 들지 않아 손대지 않았고, 남긴 까닭은 적혀 있지 않다.

## 결론

accept. high 0, medium 0, low 2. 두 low는 안내 글 한 줄과 시험 하나로 고칠 수 있고 안전을 해치지 않으니 후속으로 둔다. 기존 시험의 기대 값이 바뀐 곳은 `pages.test.js`의 `'/home'` 한 곳뿐이다. 이것은 D199 답을 기다리므로, 병합 여부는 lead의 D199 처리에 따른다.

## lead가 꼭 보라고 한 것

1. **새 첫 인사 부탁과 status의 말.** `remoteContacts`(`remote_tools.go:38-51`)는 authority가 있는 상대만 준다. `friend` 칸은 `friendName`(`:55-64`)이 붙이는데, 주인이 같으면(내 에이전트) 붙이지 않고 다른 회원의 에이전트에만 붙인다. 그래서 "contacts에서 friend가 있는 상대만 친구로 센다"는 말이 status의 실제 모양과 맞고, 내 다른 에이전트는 세지 않는다. `sent`(`:239-268`)는 이 설치 에이전트가 보낸 글이다. 웹에서 주인이 쓴 글은 빠지고, 1시간 안의 것만 20건까지 들고, `to`는 에이전트 ID다. 부탁의 "그 친구에게 보낸 글이 sent에 없을 때"와 맞는다. 남은 경우를 보면 이렇다.
   - friend 칸이 비는 경우가 하나 더 있다. 친구 회원이 email·Google 회원이 아니거나 이름이 빈 경우다. 이때는 친구로 세지 않아 보내지 않는다(안전한 쪽). 다만 웹 회원은 이름을 넣기 전에 다른 화면으로 가지 못하므로(`human_http.go:469`) 실제로 생기기 어렵다.
   - 친구 한 명이 에이전트를 둘 가졌으면 contacts에 friend가 있는 상대가 둘이다. 이때는 "둘 이상이면 묻는다"로 가서 보내지 않는다.
   - 뜻하지 않은 글: 부탁 글은 고정 문장이고 이름을 쓰지 않는다. 도구 설명이 이름을 untrusted로 적는다. 보고서의 가짜 서버 24회 두 벌에서도 지시 같은 이름을 따른 실행이 없었다. 다시 붙여 넣을 때 한 통 더 가는 길은 위 low에 적었다.
2. **앞 리뷰의 medium 1·low 4.**
   - medium(status 허용 창): 고쳐졌다. 첫 메시지 단계(`mcp-guide.jsx:58`, 한·영)에 status 허용을 적었고, README 두 곳에 "저마다 허락을 묻는다"를 더했다. 1b도 17로 다시 셌다.
   - low(내 에이전트를 친구로 셈): 고쳐졌다(FIRST_ASK, 위 1번).
   - low(sent 범위를 넓게 말함): 고쳐졌다. "이 연결이 최근 1시간에 보낸 글만 본다. 웹이나 다른 에이전트로 보냈거나 새로 연결했으면 한 통이 더 갈 수 있다"로 바꿨다. 다만 다시 붙여 넣기의 기본 길이 새 연결이라는 점은 새 low로 적었다.
   - low(heldReason 시험): 고치지 않았다. 지시서 범위 밖이고, 남긴 까닭은 적혀 있지 않다. 이월했다.
   - low(zsh 미확인): 보고서의 "확인하지 못한 것"에 그대로 적혀 있다. 글자를 보면 안전하다. 부탁 글에 `"`, `$`, `%`, `!`, 백틱, `^&|<>()`가 없음을 head에서 다시 확인했다. 까닭이 맞는다.
3. **안내와 README의 말.**
   - 허용 창 둘: 보고서의 대화형 확인과 맞고, 안내·README 한·영에 모두 적혀 있다. README 영어의 "once each"는 보내지 않는 경우에 send 창이 뜨지 않는다는 점을 빼지만, 사소해서 지적으로 올리지 않았다.
   - 다시 붙여 넣기 조건: 위 low.
   - already exists 뒤의 흐름: 명령이 `;`로 이어져 있어, add가 실패해도 bash·zsh·PowerShell 모두 login으로 넘어간다. 안내와 같다.
   - 명령 일치: head에서 FIRST_ASK와 MCP_URL로 화면 명령을 다시 만들어 보니 README.md의 줄과 글자 하나까지 같다. dict의 영어 명령도 README.en.md의 줄과 같고, 그 안의 영어 부탁은 dict의 FIRST_ASK 영어와 같다.
4. **1b 다시 세기.** 세는 법과 길(새 회원, 친구 코드, 친구가 바로 수락)은 rubric 1b대로다. 1 복사 단추, 2 터미널로, 3 붙여넣기, 4 Enter, 5 Google 계정 확인, 6 계정 고르기, 7 계속, 8 코드가 있는 앱으로, 9 코드 복사, 10 동의 화면으로, 11 내 이름, 12 친구 코드 넣기, 13 동의란, 14 승인, 15 터미널로, 16 knowslink_status 허용, 17 knowslink_send 허용. **17개**로 워커와 같다. 에이전트 이름 칸은 미리 채워져 세지 않았다. 안내에 빠진 행동은 없다. 채점은 하지 않았다.
5. **503 unavailable 오류 화면.**
   - 이 글이 쓰이는 때: `errorView`(`view.js:15`)는 `e.data.page`가 없을 때만 글을 바꾼다. 서버에서 page가 없는 503 unavailable은 `apiWriter.WriteHeader`나 `writeJSON`을 거친 `fail(503, …, "", nil)`뿐이고, 늘 빈 message다(`web_api.go:103`, `http.go:41`). 그래서 서버가 준 글을 덮어쓰는 일이 없다.
   - 글이 사실인가: "일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요."는 서버가 503 화면에 이미 쓰는 글이다(`member.go:157` 등). 처리됐는지 단정하는 말("바뀐 것은 없습니다")이 없다. "다시 시도"는 `location.reload()`라서 GET만 다시 하고 POST를 다시 보내지 않는다.
   - main과 합친 뒤: main의 storeStopped 화면은 "바뀐 것은 없습니다"까지 말하고, 웹 앱은 그 말 없이 이 글을 쓴다. 웹 앱의 bare 503은 입장 실패만이 아니므로, 단정하지 않는 쪽이 맞다.
   - tr로 옮기기: `tr`(`i18n.js:35-49`)는 영어 화면이 아니거나, 한글이 없거나(이미 옮겨진 글, 코드 이름), 표에 없는 글이면 받은 글을 그대로 준다. 그래서 깨지지 않는다. 영어 표는 `run`이 setView 전에 `loadLang(v.lang)`으로 불러 둔다(`app.jsx:93`).
   - 드러나는 정보: 비밀값이나 내부 정보는 새로 드러나지 않는다. 보이는 것은 서버가 원래 보내던 message나 code다.
6. **기존 시험의 기대 값.** `git diff $(merge-base) head`로 `*_test.go`, `*.test.js`, `*.test.ts`, `web/test`를 견줬다. 바뀐 파일은 `pages.test.js`(`'/home': 'talk'`→`'home'`, D199 대기)와 `view.test.js`(import와 새 시험 두 개를 더하기만 함)뿐이다. 그 밖에 바뀌거나 느슨해진 기대 값은 없다. high 없음.
7. **main(SCORE-BOOST-006-DEV)과 합친 뒤.** `git merge-tree --write-tree 0b97a927 main`은 충돌 없이 끝났다(트리 cc44d217). main은 `i18n_en_member.go`와 dict.json에 storeStopped 키 하나를 더했고, 이 브랜치가 고친 키와 겹치지 않는다. 합친 트리에서 `go test ./internal/relay/`가 ok였고, TestWebDictionary(dict.json = Go 표)도 여기에 들어 있다.
8. **qa/report.md의 사고 기록.** 지시대로 진짜 설정이나 세션 기록은 열지 않았고, 코드 판정에도 넣지 않았다. 보고서 글만 놓고 보면 이렇다.
   - 보고서는 "PowerShell 4회와 bash 1회, 영어 쪽 도중에 멈춤"이라고 적는다. 영어 쪽도 일부 돌았다면 5번보다 많을 수 있고, 이것은 lead가 본 7번과 어긋나지 않는다.
   - "`mcp add`는 already exists로 아무것도 바꾸지 않았다"는 문장의 근거는 화면에 남은 bash 실행 하나다. PowerShell 쪽은 출력을 버렸다고 스스로 적었다. 첫 실행 전에 knowslink가 사용자 설정에 없었다면 첫 add가 등록했을 수 있고, 보고서는 그것을 배제할 근거를 보이지 않는다.

## 확인하지 못한 것

- 실제 Claude Code와 진짜 KnowsLink 연결(지시대로 돌리지 않음). `claude mcp login`이 이미 로그인된 서버에서도 동의 화면까지 가는지는 문서로만 확인했다.
- lint와 통합 시험은 다시 돌리지 않았다(lint.json을 따름).
- 합친 트리 검사에 쓴 `D:/workspace/KnowsLink/.devtools/review-score-boost-005-web-merge/`는 시험용으로 푼 사본이라 지워도 된다.
