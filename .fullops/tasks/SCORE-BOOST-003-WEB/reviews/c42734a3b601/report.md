# SCORE-BOOST-003-WEB 리뷰 보고

- base: 774beede1f3537aabe6b0d5222b4f3f9db4fbd74
- head: c42734a3b601549e1cc164569fa8986b8e96230e
- snapshot: D:/workspace/.fullops-review-214b41ec

## 요약

base 774beede..head c42734a3의 코드 29개 파일을 읽었다(증거 4개는 규칙대로 건너뜀). 원격 동의 화면의 선택 친구 요청(1b), 연결 거절 문구와 어댑터의 `[code] 글`(1c), 기기 동의의 새 에이전트 기본값(8e, D192)이다. 보안 조건 1~7은 코드와 시험 모두 지킨다. 서버 거절 문구의 범위, 서비스 전체 상한에서 나오는 held 문구, 한 줄 명령의 실패 안내에서 low 3건이 나왔고 nit은 2건이다. high는 없다. 시험은 다시 돌리지 않았다(읽기 전용 사본, lint.json의 product-lint·product-test 통과 기록을 봤다).

## 발견 사항

1. low `internal/relay/device.go:134-139`: connectNext가 모든 /v1 JSON 거절에 붙는다. 그래서 /v1/send의 서명 실패(store.go:525,528)와 owner API의 agent ID 중복(http.go:314)도 연결용 안내를 받는다. 새로 드러나는 정보는 없다.
2. low `internal/relay/remote_auth.go:716-719`: 서비스 전체 상한(active>=400·pending>=200, human.go:259)에 걸려 held가 나면 '보낸 요청을 정리하라'고 하는데, 정리해도 풀리지 않는다. 같은 상태에서 친구 화면은 '요청함'으로 답해 두 화면의 답이 다르다. 남의 정보는 드러나지 않는다.
3. low `web/src/mcp-guide.jsx:19`: knowslink를 이미 등록한 사람이 보는 add 오류를 안내가 설명하지 않는다. 로그인 창을 닫거나 실패한 사람에게는 맞는 대체 안내가 없다('열리지 않았을 때만'). bash에서 login 중 Ctrl+C를 누르면 `claude`도 열리지 않는다.
4. nit `adapters/src/core.ts:117`: \p{Cf}(양방향 덮어쓰기 등)는 지나간다.
5. nit `internal/relay/remote_friend_ask_integration_test.go:170-180`: 동의 화면에서 내 코드와 나를 막은 사람의 코드를 답 비교에 넣지 않았다.

## 결론

accept. high 0, low 3, nit 2. 막는 코드를 지우면 실패하는 시험이 있는지는 항목마다 아래에 적었다.

## lead가 더한 확인 항목

리뷰어는 항목마다 답과 근거(파일:줄)를 이 아래에 적는다. 1~7은 주인과 쿠어의 보안 조건이다. 시험이 있다는 것만 보지 말고, 막는 코드를 지우면 그 시험이 실패하는지까지 본다.

1. 친구 코드, 동의란, 내 이름을 주소(쿼리), 앱이 보낸 값, 클라이언트 이름으로 미리 채울 수 없는가. 서버 틀과 웹 앱(connect.jsx) 양쪽에서 본다. 422로 다시 그릴 때는 사람이 방금 넣은 값만 되돌리는가.
2. 친구 요청이 실패해도 연결은 되고 사람이 읽을 수 있게 알리는가. 연결이 거절되거나 취소되면 친구 요청도, 내 이름 저장도 일어나지 않는가. 요청이 가지 않았을 때 화면이 저절로 넘어가지 않는가.
3. 없는 코드, 있는 코드, 나를 막은 사람의 코드, 내 코드의 답이 같은가. `friendsFull`의 held 답이 남의 코드나 남의 상태를 드러내지 않는가. `requestFriend`가 조용히 돌아가는 다른 길(친구 20,000 상한 등)에서 "보냈습니다"라고 답하는데, 친구 화면의 답과 같은 수준인가.
4. 친구 화면(`/home/friends`)의 POST에 걸리는 횟수 제한, 로그인 확인 시간, CSRF, Origin 검사가 동의 화면의 친구 요청에도 똑같이 걸리는가. 새 길로 횟수 제한을 피할 수 있는가.
5. 상대의 수락이 여전히 필요한가. 승인만으로 메시지나 파일이 오가지 않는가.
6. 동의란이 없거나 이름이 틀리면 422이고 아무것도 승인되지 않는가. 이어 쓰기를 고른 경우와 도착 알림(events) 범위에서도 맞는가.
7. "연결 승인"과 "친구 동의"가 사람에게 서로 다른 동의로 보이는가. 코드를 비운 사람은 전처럼 연결만 되는가.
8. 1b의 수. 보고서는 22에서 15(엄하게 16)이다. `.fullops/rsi/rubric.toml`의 1b 세는 법과 `.fullops/docs/evaluations/RSI-SCORE-2026-12-31/`의 confirm.md, evidence.md의 22개 목록으로 새로 센다. 새 칸, 동의란, 붙여넣기까지 센다. 빠진 행동이 있으면 적는다. 채점은 하지 않는다.
9. 한 줄 명령 `claude mcp add …; claude mcp login knowslink; claude`. 이미 knowslink를 등록한 사람, 로그인에 실패하거나 닫은 사람에게 막히거나 헷갈리는 곳이 있는가. 안내의 다른 문장과 맞는가.
10. 기존 시험의 기대 값. 허락된 것은 D192의 reattach_test.go 단언 셋, D193의 member_forms.golden remote-consent 줄의 칸 셋, 쿠어가 그대로 두라고 한 human_pages_test.go의 더 엄해진 확인, 뜻이 그대로이고 말만 친절해진 문구뿐이다. 그 밖에 바뀌거나 느슨해진 것이 있으면 high로 적는다.
11. 8e. 로컬 기기 동의 화면이 새 에이전트를 기본으로 하고, 서버 틀과 웹 앱이 같은가. 새 단언이 정말 기본값을 지키는가.
12. 1c. `connectNext`의 error_description이 새로 드러내는 것이 있는가(남의 키가 등록돼 있는지 등, 전에도 드러났는지 견준다). 어댑터 core.ts가 relay가 준 글을 사람에게 보일 때 길이와 제어 문자를 막는가.

1. 미리 채우기는 없다. 서버는 GET에서 `AgentName`(defaultName)과 본인 저장 이름 `Me`만 넣고(remote_auth.go:633,639-644), FriendCode·MemberName·FriendConsent는 POST 때 `r.PostForm`에서만 읽는다(remote_auth.go:681-683). 클라이언트 이름에 코드를 넣은 픽스처(`합성 앱 fixture-code-ask-peer`)와 주소의 friend_code·member_name·friend_consent=yes를 GET과 POST에 함께 넣어도 비어 있고 요청이 가지 않는 것을 단언한다(remote_friend_ask_integration_test.go '…nothing prefilled', 'address values are not read'). `r.PostForm`을 `r.FormValue`로 바꾸면 'address values…'가 실패한다. 웹 앱은 location.search를 읽지 않고, 서버가 되돌려 준 `data.FriendCode`·`data.MemberName`·`data.FriendConsent`만 쓴다(connect.jsx:72-73,153). 422로 다시 그릴 때는 방금 POST한 값만 돌린다(remote_auth.go:683,693).
2. 연결은 친구 요청보다 먼저, 같은 트랜잭션에서 끝난다(remote_auth.go:703-722). 요청이 가지 않은 held이면 meta refresh를 빼고 까닭과 앱 링크를 보인다(remote_auth.go 'remote-return' 틀, connect.jsx:216-235). 'full requests still connect and say so'가 refresh가 없는 것을 단언한다. 취소(660), CSRF·재확인 거절(650-655), approveRemote 거절(704-711)은 모두 `me.Name = myName`(714)보다 앞에서 돌아간다. 'cancel sends nothing', 'wrong csrf…', 'a refused approval…'가 요청 0과 이름 ""를 단언한다. 남는 점: held여도 이름은 저장된다(714가 717보다 앞). 안내 글('친구 코드를 넣을 때만 저장')과는 맞는다. 조용히 버리는 다른 길(20,000 상한, 열린 legacy 행, 이미 보낸 요청)은 sent로 답하고 저절로 넘어간다. 친구 화면도 같은 수준으로 '요청함'이라 답한다.
3. 코드에 따른 결과는 requestFriend가 그대로 처리하고, 동의 화면은 그 답만 쓴다(sent). held는 friendsFull만 보는데, friendsFull은 코드와 무관하다(요청자의 열린 요청 수와 서비스 전체 수, human.go:259-273). 대상의 수신 수(theirs>=10)는 blocked-pending으로 sent다. 그러니 네 경우의 답은 같고 남의 상태도 드러나지 않는다. 시험은 있는 코드와 없는 코드만 견준다(nit 5). 서비스 전체 상한의 held 문구는 low 2.
4. 친구 화면 POST(human_http.go:652-669)는 세션, crossOrigin(http.go:225), 회원 버킷 40/분(capacity.go:26, identity.go:128)만 건다. 그 화면에는 CSRF 토큰과 5분 재확인이 없다. 동의 화면은 같은 버킷과 crossOrigin(/remote/consent/ 접두어가 capacity.go:26에 있다)에 더해 CSRF(653)와 5분 재확인(628,650)을 건다. 요청 한 번마다 새 원격 시도와 에이전트 생성(agentLimit)도 필요하다. 횟수 제한을 피하는 새 길은 없다. requestFriend 안의 상한(mine>=10 등)도 같다.
5. 그렇다. requestFriend는 pending이나 blocked-pending 행만 만든다(human.go:244-256). 'sent with code' 시험이 상대 행이 pending인 것을 단언한다. 친구 관계는 decideFriend accept로만 active가 된다. 승인만으로 메시지·파일 권한(authority)이 생기지 않는다.
6. 동의란이 없으면 422(699-702)이고, 이름이 틀려도 422(690-697)이다. 둘 다 approveRemote(703)보다 앞이라 이어 쓰기를 골라도 같다(reattach는 이름 칸 검사만 건너뛴다, 687). 시험은 이어 쓰기와 동의란 누락을 함께 넣은 경우를 따로 돌리지 않는다. events 범위는 669에서 먼저 갈라져 친구 칸을 읽지도 그리지도 않는다('events scope has no friend request'). 'missing consent…', 'invalid own name…'은 상태가 그대로이고 시도가 남는 것을 단언한다. 699의 검사를 지우면 'missing consent'가 실패한다.
7. 친구 요청은 '(선택)' legend가 붙은 별도 fieldset에, 동의란과 공개할 이름 문구를 따로 둔다(remote_auth.go friend-ask 틀, connect.jsx:68-122). 연결 범위 글(scope 목록)과도 떨어져 있다. 승인 단추는 하나이고, 도움말이 '코드를 넣으면 승인할 때 친구 요청도 함께 보냅니다'라고 말한다. 코드를 비우면 연결만 한다('no code connects only': 요청 0, 이름 "", 친구 문구 없음).
8. 다시 셌다. 15개이고, 엄하게 세면 16개다. 1 복사 단추, 2 터미널로, 3 붙여넣기, 4 Enter, 5 'Google 계정 확인', 6 계정 고르기, 7 Google 계속, 8 내 이름 넣기, 9 친구 코드 넣기, 10 동의란, 11 '이 설치 연결 승인'(에이전트 이름은 채워져 있다, remote_auth.go:644), 12 터미널로, 13 부탁 글 넣기(친구 이름 포함), 14 Enter, 15 knowslink_send 허락. 엄하게 세면 13을 '부탁 글'과 '친구 이름 바꾸기'로 나눠 16이다. 보고서와 같다. 안내에 빠진 행동은 없다. 단, Claude Code를 처음 연 폴더의 '이 폴더를 믿는가' 확인(Enter 1)은 Claude Code 화면에 나오는 것이라 빠진 행동이 아니다. 예전 22개도 이것을 세지 않았으니 견주기는 그대로다. 친구 코드를 메신저에서 옮기는 일은 evidence.md:38처럼 '글 넣기 1'로만 셌다.
9. low 3에 적었다. 막히지는 않지만 헷갈리는 곳이 둘이다(이미 등록한 사람의 add 오류, 로그인을 실패하거나 닫은 사람의 대체 안내). 나머지 문장과는 맞는다. firstMessage(mcp-guide.jsx:49)는 이미 열린 Claude Code에 친다고 말하고, README 두 곳(README.md:96, README.en.md:92)도 같은 명령이다.
10. 바뀐 시험 기대 값: reattach_test.go의 세 단언(reattachDefault 단언 삭제, device 렌더 기대를 새 에이전트 기본으로 바꿈, 같은 이름 둘 단언 삭제)은 D192 허용 범위다. member_forms.golden의 remote-consent 줄은 friend_code·member_name·friend_consent 세 칸으로 D193 허용 범위다. human_pages_test.go는 더 엄해지기만 했다(문자열 Contains가 앞 문장까지 요구, 친구 없음 확인 추가). connect_refusal_test.go와 failure-reasons.test.ts는 추가만 있다. 기존 503·403 문구는 옛 문장을 그대로 품고 까닭을 더했다(device.go:170-176). 그 밖에 느슨해진 기대 값은 없다. high 없음.
11. 서버 devicePage는 `maps.Copy(v, st.deviceChoice(c.Owner))`(device.go:202)이고 deviceChoice는 늘 `Reattach: ""`다(member_agents.go:203). 웹 앱 Device는 `useField(data.Reattach ?? '')`(connect.jsx:257)라 같은 값을 쓴다. 새 단언은 deviceChoice의 출력을 그대로 그려 `value="" checked`이고 grok이 골라지지 않았음을 본다(reattach_test.go:263-271). deviceChoice가 기본 에이전트를 고르게 되돌리면 실패한다. devicePage가 Copy 뒤에 Reattach를 따로 덮어쓰는 변경까지는 잡지 못한다(낮은 위험).
12. 새로 드러나는 것은 없다. error 코드(invalid_signature, key_exists)는 전에도 JSON에 있었고, description은 고정 영어 글이다. 다만 연결 밖의 /v1 거절에도 붙는 범위 문제가 있다(low 1). 어댑터는 알려진 코드일 때만 1~400자, \p{Cc}가 없는 글을 `[code] 글`로 실패 글 뒤에 붙인다(core.ts:114-129, reasons.ts:125-128). ESC를 넣은 글은 빠지는 것을 시험이 단언한다. \p{Cf}는 지나간다(nit 4).
