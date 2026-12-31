//go:build integration

// Privilege-escalation attempts over a real socket: every request below crosses TCP to an httptest.NewServer listener
// (newBlackbox's public listener), and each test checks both the refusal and that its target is unchanged afterwards.
package relay

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

const authzDiscover = `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`

// overSocket points a browser at the fixture's real listener: its handler only forwards each request across TCP.
func overSocket(b *browser, public string) *browser {
	u, _ := url.Parse(public)
	b.h = httputil.NewSingleHostReverseProxy(u)
	return b
}

// authzToken posts a form to the token endpoint with a real http.Client.
func authzToken(t *testing.T, b *blackbox, form url.Values) (int, map[string]any) {
	t.Helper()
	res, err := http.PostForm(b.public+"/remote/oauth/token", form)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

// authzGrant approves a fresh installation; form is its (spent) code exchange plus its refresh token, and code is a
// second, unspent code for another installation of the same owner, bound to the same verifier.
func authzGrant(b *blackbox) (access string, form url.Values, code string) {
	b.t.Helper()
	b.s.mutateState(b.t, func(st *State) {
		now := time.Now().UTC()
		owner := "owner_" + randomToken()[:12]
		st.Owners[owner] = &Owner{Active: true}
		st.Members[owner] = &Member{Owner: owner, Active: true}
		_, _, access, form = remoteFixture(b.t, st, owner, now)
		a := &remoteAttempt{Client: "client", Redirect: form.Get("redirect_uri"), Challenge: oauth2.S256ChallengeFromVerifier(form.Get("code_verifier")), Resource: form.Get("resource"), Owner: owner, Exp: now.Add(codeTTL)}
		var e error
		if code, e = st.approveRemote(a, "Dots", "", now, now); e != nil {
			b.t.Fatal(e)
		}
	})
	return access, form, code
}

// Attempt #3: agent X acknowledges a message that sits in agent Y's Inbox; Y must still receive it.
func TestAuthzHTTPAckOfAnotherInbox(t *testing.T) {
	f := newFileFixture(t)
	receipt, reason := f.text(f.a, f.agentB, "authz-ack-key-0001", "only for b", "")
	if reason != "" {
		t.Fatal("send", reason)
	}
	id := receipt["id"].(string)
	if got := received(t, f.post(f.b, receiveCall)); got[id] != "only for b" {
		t.Fatal("y did not receive", got)
	}
	// A stranger's agent and the sender itself both try to remove it from b's Inbox.
	for _, x := range []string{f.other, f.a} {
		res := f.post(x, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_ack","arguments":{"id":"`+id+`"}}}`).result(t, nil)
		v, _ := res["structuredContent"].(map[string]any)
		if res["isError"] == true || v["state"] == "acknowledged" {
			t.Fatal("foreign ack claimed a removal", res)
		}
		if next, _ := v["next"].(string); v["state"] != "nothing_removed" || next == "" {
			t.Fatal("foreign ack answer", v)
		}
	}
	if got := received(t, f.post(f.b, receiveCall)); got[id] != "only for b" {
		t.Fatal("a foreign ack removed y's message", got)
	}
}

// Attempt #8: tokens for another audience or resource: an /mcp token on another relay's /mcp and on /v1/text/pull, and
// an arrival grant on /mcp, are all 401, and the inbox they aimed at still delivers to its own connection.
func TestAuthzHTTPTokenForAnotherAudience(t *testing.T) {
	f := newFileFixture(t)
	receipt, reason := f.text(f.a, f.agentB, "authz-aud-key-0001", "still waiting", "")
	if reason != "" {
		t.Fatal("send", reason)
	}
	var events string
	f.s.mutateState(t, func(st *State) { events, _ = eventsGrant(t, st, f.owner, f.agentB, time.Now().UTC()) })
	// The same database behind another origin: a token minted for https://relay.example/mcp is foreign there.
	foreign := httptest.NewServer((&Service{Redis: testRedis(), Pool: f.s.Pool, Sealer: f.s.Sealer, Google: &GoogleLogin{config: oauth2.Config{RedirectURL: "https://foreign.example/auth/google/callback"}}}).Handler())
	defer foreign.Close()
	for name, r := range map[string]mcpReply{
		"foreign /mcp":         f.do("POST", foreign.URL+"/mcp", f.b, authzDiscover),
		"/v1/text/pull":        f.do("POST", f.public+"/v1/text/pull", f.b, `{}`),
		"arrival grant on mcp": f.post(events, authzDiscover),
	} {
		if r.status != 401 {
			r.fail(t, name)
		}
	}
	if got := received(t, f.post(f.b, receiveCall)); got[receipt["id"].(string)] != "still waiting" {
		t.Fatal("a refused token touched the inbox", got)
	}
	// Control: the other origin is a working relay, so its 401 above is the audience check: its own token passes.
	var own string
	f.s.mutateState(t, func(st *State) {
		now := time.Now().UTC()
		owner := "owner_" + randomToken()[:12]
		st.Owners[owner] = &Owner{Active: true}
		st.Members[owner] = &Member{Owner: owner, Active: true}
		verifier := strings.Repeat("A", 43)
		a := &remoteAttempt{Client: "client", Redirect: "https://chatgpt.com/callback", Challenge: oauth2.S256ChallengeFromVerifier(verifier), Resource: "https://foreign.example/mcp", Owner: owner, Exp: now.Add(codeTTL)}
		code, e := st.approveRemote(a, "Dots", "", now, now)
		if e != nil {
			t.Fatal(e)
		}
		v, e := st.exchangeRemote(url.Values{"grant_type": {"authorization_code"}, "client_id": {"client"}, "code": {code}, "redirect_uri": {a.Redirect}, "resource": {a.Resource}, "code_verifier": {verifier}}, a.Resource, now)
		if e != nil {
			t.Fatal(e)
		}
		own = v.(map[string]any)["access_token"].(string)
	})
	if r := f.do("POST", foreign.URL+"/mcp", own, authzDiscover); r.status != 200 {
		r.fail(t, "the other origin's own token")
	}
}

// Attempt #10: a spent refresh token replayed is 400 invalid_grant, mints nothing, and ends its own family only.
func TestAuthzHTTPReplayedRefreshToken(t *testing.T) {
	b := newBlackbox(t)
	access, form, _ := authzGrant(b)
	bystander := b.mint()
	rf := url.Values{"grant_type": {"refresh_token"}, "client_id": {"client"}, "resource": {form.Get("resource")}, "refresh_token": {form.Get("refresh_token")}}
	status, rotated := authzToken(t, b, rf)
	if status != 200 || rotated["access_token"] == nil {
		t.Fatal("rotation", status, rotated)
	}
	status, replay := authzToken(t, b, rf)
	if status != 400 || replay["error"] != "invalid_grant" || replay["access_token"] != nil {
		t.Fatal("replay", status, replay)
	}
	for _, token := range []string{access, rotated["access_token"].(string)} {
		if r := b.post(token, authzDiscover); r.status != 401 {
			r.fail(t, "family token after replay")
		}
	}
	if r := b.post(bystander, authzDiscover); r.status != 200 {
		r.fail(t, "replay ended another installation")
	}
}

// Attempt #14: a wrong PKCE verifier is refused and leaves the code usable; the spent code is then refused and the
// token pair it issued keeps working.
func TestAuthzHTTPSpentCodeAndWrongPKCE(t *testing.T) {
	b := newBlackbox(t)
	_, form, code := authzGrant(b)
	form.Del("refresh_token")
	form.Set("code", code)
	wrong := url.Values{}
	for k, v := range form {
		wrong[k] = v
	}
	wrong.Set("code_verifier", strings.Repeat("B", 43))
	if status, out := authzToken(t, b, wrong); status != 400 || out["error"] != "invalid_grant" || out["access_token"] != nil {
		t.Fatal("wrong verifier", status, out)
	}
	status, tokens := authzToken(t, b, form)
	if status != 200 || tokens["access_token"] == nil {
		t.Fatal("the right verifier after a wrong one", status, tokens)
	}
	if status, out := authzToken(t, b, form); status != 400 || out["error"] != "invalid_grant" || out["access_token"] != nil {
		t.Fatal("spent code", status, out)
	}
	if r := b.post(tokens["access_token"].(string), authzDiscover); r.status != 200 {
		r.fail(t, "the code's token after the replay")
	}
}

// Attempt #15: a consent approval with a wrong csrf or from a cross-site page is 403 and the request stays pending.
func TestAuthzHTTPCSRFApproval(t *testing.T) {
	f := newFileFixture(t)
	id := randomToken()
	codes := 0
	f.s.mutateState(t, func(st *State) {
		rs := st.remote()
		rs.Attempts[id] = &remoteAttempt{Client: "client", Redirect: "https://chatgpt.com/callback", Challenge: oauth2.S256ChallengeFromVerifier(strings.Repeat("A", 43)), State: "s", Resource: blackboxOrigin + "/mcp", Owner: f.owner, Exp: time.Now().Add(codeTTL)}
		codes = len(rs.Codes)
	})
	me := overSocket(f.session(f.owner, "192.0.2.91"), f.public)
	approve := url.Values{"decision": {"approve"}, "name": {"합성"}, "csrf": {csrf(me.cookies[sessionCookie], id)}}
	expect(t, me.do("POST", "/remote/consent/"+id, url.Values{"decision": {"approve"}, "name": {"합성"}, "csrf": {"wrong"}}), 403)
	expect(t, me.do("POST", "/remote/consent/"+id, approve, "Sec-Fetch-Site", "cross-site"), 403)
	expect(t, me.do("POST", "/remote/consent/"+id, approve, "Origin", "https://foreign.invalid"), 403)
	f.s.mutateState(t, func(st *State) {
		if rs := st.remote(); rs.Attempts[id] == nil || len(rs.Codes) != codes {
			t.Fatal("a refused approval consumed the request or issued a code")
		}
	})
	// Control: the same session, csrf and same-site request goes through, so the 403s above came from the checks.
	expect(t, me.do("POST", "/remote/consent/"+id, approve, "Sec-Fetch-Site", "same-origin"), 200, "앱으로 돌아가는 중")
	f.s.mutateState(t, func(st *State) {
		if rs := st.remote(); rs.Attempts[id] != nil || len(rs.Codes) != codes+1 {
			t.Fatal("the right approval did not consume the request and issue one code")
		}
	})
}

// Attempt #18: a friend request from a to b is accepted by neither a third member c nor the sender a; it stays pending.
func TestAuthzHTTPAcceptForeignFriendRequest(t *testing.T) {
	f := newFileFixture(t)
	c := "owner_" + randomToken()[:12]
	f.s.mutateState(t, func(st *State) {
		st.Owners[c] = &Owner{Active: true}
		st.Members[c] = &Member{Owner: c, Active: true, Issuer: googleIssuer}
	})
	a, b := overSocket(f.session(f.owner, "192.0.2.92"), f.public), overSocket(f.session(f.otherOwner, "192.0.2.93"), f.public)
	third := overSocket(f.session(c, "192.0.2.94"), f.public)
	code := "authz-" + randomToken()
	f.s.mutateState(t, func(st *State) { st.Members[f.otherOwner].FriendCode = code })
	expect(t, a.do("POST", "/home/friends/request", url.Values{"code": {code}, "consent": {"yes"}}), 303, "n=requested")
	var friend Friend
	f.s.mutateState(t, func(st *State) { friend = *st.Friends[pairID(f.owner, f.otherOwner)] })
	decision := url.Values{"friend": {friend.ID}, "generation": {fmt.Sprint(friend.Generation)}, "decision": {"accept"}, "consent": {"yes"}}
	expect(t, third.do("POST", "/home/friends/decision", decision), 403)
	expect(t, a.do("POST", "/home/friends/decision", decision), 403)
	f.s.mutateState(t, func(st *State) {
		if got := st.Friends[pairID(f.owner, f.otherOwner)]; got.State != "pending" || got.Generation != friend.Generation {
			t.Fatal("a refused accept changed the request", got.State)
		}
	})
	// The addressee's own accept works, so the refusals above are about who asked.
	expect(t, b.do("POST", "/home/friends/decision", decision), 303)
}
