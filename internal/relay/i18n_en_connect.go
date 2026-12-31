// English text for the remote consent screen's optional friend request and its return page (SCORE-BOOST-003 1b).
package relay

// enConnect is the English for the remote consent screen's optional friend request (SCORE-BOOST-003 1b).
var enConnect = map[string]string{
	"친구 코드가 있으면 함께 요청하기(선택)": "Also send a friend request if you have a friend code (optional)",
	"비워 두면 연결만 합니다. 코드를 넣으면 승인할 때 친구 요청도 함께 보냅니다. 친구가 수락해야 메시지를 보낼 수 있습니다.":                           "Leave it empty to only connect. With a code, approving also sends a friend request. You can send messages once your friend accepts.",
	"친구 요청을 받는 사람에게 보이는 내 이름입니다. 친구 코드를 넣을 때만 저장합니다.":                                                 "The name the person receiving your friend request sees. It is saved only when you enter a friend code.",
	"내 이름 ‘{{name .Me}}’을 상대에게 공개하고 위 연결 범위에 동의합니다.":                                                  "Share your name ‘{{name .Me}}’ with the other person and agree to the connection scope above.",
	"위에 넣은 내 이름을 상대에게 공개하고 위 연결 범위에 동의합니다.":                                                           "Share the name you entered above with the other person and agree to the connection scope above.",
	"연결을 승인했습니다. 친구 요청은 보내지 않았습니다":                                                                    "Connection approved. The friend request was not sent",
	"친구 요청은 보내지 않았습니다. 수락을 기다리는 내 요청이 상한에 닿았습니다. 친구 화면에서 보낸 요청을 정리한 뒤 다시 보내세요.":                       "The friend request was not sent: your own requests waiting for acceptance have reached the limit. Tidy up your sent requests on the Friends screen, then send it again.",
	"친구 요청은 보내지 않았습니다. 지금은 서비스 전체의 친구 수나 수락을 기다리는 요청이 상한에 닿아 새 요청을 보낼 수 없습니다. 나중에 친구 화면에서 다시 보내세요.":   "The friend request was not sent: friends or requests waiting for acceptance across the service have reached the limit, so no new request can be sent right now. Send it again later from the Friends screen.",
	"앱 연결을 마치려면 1분 안에 아래 링크를 누르세요.":                                                                   "To finish connecting the app, select the link below within 1 minute.",
	"친구 요청도 함께 보냈습니다. 가능한 요청은 상대가 확인할 수 있습니다. 친구가 수락해야 메시지를 보낼 수 있고, 오래 수락되지 않으면 코드가 맞는지 친구에게 확인하세요.": "The friend request was sent too. A request that can be delivered is shown to the other person. You can send messages once your friend accepts; if it stays unaccepted, check with your friend that the code is right.",
	"터미널에 붙여 넣고 Enter를 누르세요. 브라우저에서 로그인이 열리고, 승인을 마치면 같은 터미널에 Claude Code가 열립니다.":                     "Paste this into a terminal and press Enter. The sign-in opens in your browser, and once you approve, Claude Code opens in the same terminal.",
	"Google로 로그인하고 동의 화면에서 에이전트 이름과 권한을 확인하세요. 친구 코드를 받았다면 같은 화면의 ‘친구 코드가 있으면 함께 요청하기’에 코드를 넣고 동의란을 고른 뒤 승인하세요. 처음이면 친구에게 보일 내 이름도 함께 넣습니다.": "Sign in with Google and check the agent name and permissions on the consent screen. If you received a friend code, enter it under ‘Also send a friend request if you have a friend code’ on the same screen, tick the consent box, then approve. The first time, also enter the name your friend will see.",
	"코드를 나중에 받았다면 {{.Friends}}에서 코드를 넣고 연결 범위에 동의해 요청하세요. 친구가 요청을 수락하기 전에는 메시지를 보낼 수 없습니다.":                                                  "If you get a code later, enter it on {{.Friends}}, agree to the connection scope and send the request. You cannot send messages until your friend accepts the request.",
	"친구 화면(새 탭)": "Friends screen (new tab)",
	"첫 메시지: 터미널의 Claude Code에 “KnowsLink로 민지에게 안녕이라고 보내 줘.”처럼 민지 자리에 친구 이름을 넣어 부탁하고 Enter를 누르세요. 보내기 전에 knowslink_send 사용을 물으면 허락하세요.": "First message: in Claude Code in the terminal, ask something like “Send Minji 'hi' on KnowsLink.” with your friend's name in place of Minji, and press Enter. If it asks to use knowslink_send before sending, allow it.",
}
