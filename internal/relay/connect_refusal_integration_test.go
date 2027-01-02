//go:build integration

// The connect refusals over the real routes and Postgres: the request survives every cause but expiry, and the same
// person can go back and finish.
package relay

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestConnectRefusalRecoveryHTTP(t *testing.T) {
	s, mail := identityService(t, messagePool(t))
	s.Google, s.Sealer = &GoogleLogin{config: oauth2.Config{RedirectURL: "https://example.com/auth/google/callback"}}, testSealer(t, 9)
	b := &browser{t, s.Handler(), "192.0.2.77", map[string]string{}}
	member := login(t, b, mail, "refusal@connect.invalid")
	// A connect body over 8 KB is refused by admission itself, with the cause and next step (capacity.go's bodyUnread).
	var unread map[string]string
	if w := b.do("POST", "/v1/connect/start", url.Values{"pad": {strings.Repeat("a", 8192)}}); json.Unmarshal(w.Body.Bytes(), &unread) != nil || unread["error"] != "invalid_json" || unread["error_description"] != connectNext["invalid_json"] {
		t.Fatal("an oversized connect body", w.Code, w.Body)
	}
	html := []string{"Accept", "text/html"}
	expect(t, b.do("GET", "/remote/oauth/authorize?client_id=gone", nil, html...), 400, "받을 수 없습니다")
	q := url.Values{"response_type": {"code"}, "client_id": {"gone"}, "redirect_uri": {"https://app.invalid/cb"}, "resource": {"https://example.com/mcp"}, "code_challenge": {oauth2.S256ChallengeFromVerifier(oauth2.GenerateVerifier())}, "code_challenge_method": {"S256"}}
	expect(t, b.do("GET", "/remote/oauth/authorize?"+q.Encode(), nil, html...), 400, "등록이 없거나 만료")
	expect(t, b.do("GET", "/remote/oauth/authorize?"+q.Encode(), nil), 400, `{"error":"invalid_request","error_description":"KnowsLink cannot start this sign-in now: the app may have sent a request this server cannot accept, its registration may be missing or expired, or the server may be busy or unable to answer. Wait 10 minutes, then connect KnowsLink again from the app. If it still fails, update the app, remove KnowsLink from it and add it again as the KnowsLink web page shows."}`)

	path := "/remote/consent/refusal-attempt"
	var owner string
	verified := func(age time.Duration) {
		s.mutateState(t, func(st *State) {
			for _, ss := range st.Sessions {
				if ss.Member == member {
					ss.Verified = time.Now().Add(-age)
				}
			}
		})
	}
	s.mutateState(t, func(st *State) {
		st.Members[member].Issuer = googleIssuer
		owner = st.Members[member].Owner
		rs := st.remote()
		rs.Clients["refusal-client"] = &remoteClient{Name: "합성 앱", Redirects: []string{"https://app.invalid/cb"}, Exp: time.Now().Add(time.Hour)}
		rs.Attempts["refusal-attempt"] = &remoteAttempt{Client: "refusal-client", Redirect: "https://app.invalid/cb", Owner: owner, Exp: time.Now().Add(8 * time.Minute)}
	})
	form := func(kv ...string) url.Values {
		v := url.Values{"csrf": {csrf(b.cookies[sessionCookie], "refusal-attempt")}, "decision": {"approve"}, "name": {"거절 시험"}}
		for i := 0; i+1 < len(kv); i += 2 {
			v.Set(kv[i], kv[i+1])
		}
		return v
	}
	back := `href="` + path + `"`
	before := credentials(t, s)
	verified(reauthWindow + time.Minute)
	expect(t, b.do("POST", path, form()), 401, "5분이 지났거나", back)
	expect(t, b.do("GET", path, nil), 200, "Google 계정 확인")
	// A Google login cancelled during this connection leads back to it, not to the landing page.
	state := randomToken()
	s.mutateState(t, func(st *State) {
		st.GoogleAttempts = map[string]*googleAttempt{hashToken(state): {Remote: "refusal-attempt", Exp: time.Now().Add(time.Minute)}}
	})
	b.cookies[googleCookie] = state
	expect(t, b.do("GET", "/auth/google/callback?error=access_denied&state="+state, nil), 401, "로그인이 취소되었거나", back)
	verified(0)
	expect(t, b.do("POST", path, form("csrf", "wrong")), 403, "로그인이 바뀌어", back)
	expect(t, b.do("POST", path, form("decision", "later")), 422, "확인하지 못했습니다", back)
	expect(t, b.do("POST", path, form("reattach", "agent_absent")), 403, "철회되었거나", back)
	if after := credentials(t, s); after != before {
		t.Fatalf("a refused consent left something behind\nbefore %s\nafter  %s", before, after)
	}
	// The request outlived every refusal: the same person finishes it.
	expect(t, b.do("POST", path, form()), 200, "https://app.invalid/cb?code=")
	if w := b.do("POST", path, form()); w.Code != 401 || strings.Contains(w.Body.String(), back) {
		t.Fatal("used request offers a way back", w.Code)
	}
}

// The same codes outside the connect flow keep a bare error: "connect again" is wrong advice for a bad /v1/send
// signature or an agent ID the owner API already holds.
func TestNonConnectRefusalHasNoConnectAdvice(t *testing.T) {
	f := setup(t, messagePool(t))
	badSig := wire(t, f.private["agent_b"], firstID, "agent_a", "agent_b", "schedule.query", "idempotency-key-01", "", queryBody(), time.Now().Add(180*time.Second))
	taken, _ := json.Marshal(map[string]any{"agent": "agent_a", "kid": "key2"})
	for code, w := range map[string]*httptest.ResponseRecorder{
		"invalid_signature": f.request("POST", "/v1/send", f.tokens["agent_a"], badSig, ""),
		"key_exists":        f.request("POST", "/v1/agents", f.tokens["agent_a_owner"], taken, ""),
	} {
		var v map[string]string
		if json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v) != 1 || v["error"] != code || w.Code != statusFor(fault(code)) {
			t.Error(code, w.Code, w.Body)
		}
	}
}

// An expired, a missing and another account's device connection refuse the Google start with the same status and page,
// so the answer does not tell whether a connection exists or whose it is.
func TestGoogleStartConnectionRefusalsMatch(t *testing.T) {
	s, mail := identityService(t, messagePool(t))
	s.Google = &GoogleLogin{config: oauth2.Config{RedirectURL: "https://example.com/auth/google/callback"}}
	b := &browser{t, s.Handler(), "192.0.2.78", map[string]string{}}
	login(t, b, mail, "start@connect.invalid")
	s.mutateState(t, func(st *State) {
		st.Connections["start-expired"] = &Connection{Client: supportedClient, Device: true, State: "requested", Exp: time.Now().Add(time.Second)}
		st.Connections["start-foreign"] = &Connection{Owner: "other-owner", Client: supportedClient, Device: true, State: "prepared", Exp: time.Now().Add(connectionTTL)}
	})
	time.Sleep(1100 * time.Millisecond) // past start-expired's Exp: the sweep in the start's own transaction marks it expired, and the start refuses it like the others
	first := ""
	for _, id := range []string{"start-expired", "start-missing", "start-foreign"} {
		w := b.do("POST", "/auth/google", url.Values{"connection": {id}})
		expect(t, w, 401, "기한이 지났거나 이미 쓰였거나", "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.")
		if first == "" {
			first = w.Body.String()
		} else if w.Body.String() != first {
			t.Fatal(id, "reads differently from start-expired", w.Body)
		}
	}
}

// credentials reads what a refused connection must not create or change from the committed state row: sessions, members,
// owners, agents, keys, grants, codes, tokens and installs.
func credentials(t *testing.T, s *Service) (out string) {
	t.Helper()
	s.mutateState(t, func(st *State) {
		rs := st.remote()
		raw, err := json.Marshal([]any{slices.Sorted(maps.Keys(st.Sessions)), st.Members, st.Identities, st.Owners, st.Agents, st.Connections, st.Grants, rs.Codes, rs.Tokens, rs.Installs, rs.Subscriptions})
		if err != nil {
			t.Fatal(err)
		}
		out = string(raw)
	})
	return out
}

func TestGoogleRefusalDuringRemoteConnectHTTP(t *testing.T) {
	s, _ := identityService(t, messagePool(t))
	g, sign := googleFixture(t)
	s.Google, s.Sealer = g, testSealer(t, 9)
	var during func(*State) // what happens to the request while Google answers
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if during != nil {
			s.mutateState(t, during)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":"unused","token_type":"Bearer","id_token":%q}`, sign(googleClaims(time.Now(), "nonce")))
	}))
	defer google.Close()
	g.client = google.Client()
	g.config = oauth2.Config{ClientID: "client", RedirectURL: "https://example.com/auth/google/callback", Endpoint: oauth2.Endpoint{AuthURL: googleIssuer + "/auth", TokenURL: google.URL, AuthStyle: oauth2.AuthStyleInParams}}
	b := &browser{t, s.Handler(), "192.0.2.78", map[string]string{}}
	const path = "/remote/consent/google-attempt"
	open := func(st *State) {
		rs := st.remote()
		rs.Clients["google-client"] = &remoteClient{Name: "합성 앱", Redirects: []string{"https://app.invalid/cb"}, Exp: time.Now().Add(time.Hour)}
		rs.Attempts["google-attempt"] = &remoteAttempt{Client: "google-client", Redirect: "https://app.invalid/cb", Exp: time.Now().Add(8 * time.Minute)}
	}
	expire := func(st *State) { st.remote().Attempts["google-attempt"].Exp = time.Now().Add(-time.Second) }
	use := func(st *State) { delete(st.remote().Attempts, "google-attempt") }
	// back is a Google answer for a login this browser started from the consent screen.
	back := func(query string) *httptest.ResponseRecorder {
		state := randomToken()
		s.mutateState(t, func(st *State) {
			st.GoogleAttempts = map[string]*googleAttempt{hashToken(state): {Remote: "google-attempt", Nonce: "nonce", Created: time.Now(), Exp: time.Now().Add(time.Minute)}}
		})
		b.cookies[googleCookie] = state
		return b.do("GET", "/auth/google/callback?"+query+"&state="+state, nil)
	}
	const reopen, over = `href="` + path + `"`, "연결 요청이 만료되었거나 이미 처리되었습니다"
	gone := func(t *testing.T, name string, w *httptest.ResponseRecorder, status int) {
		t.Helper()
		expect(t, w, status, over, "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.")
		if strings.Contains(w.Body.String(), reopen) {
			t.Error(name, "links to a request that is gone")
		}
	}
	start := func() *httptest.ResponseRecorder {
		return b.do("POST", "/auth/google", url.Values{"remote": {"google-attempt"}})
	}
	s.mutateState(t, open)
	before := credentials(t, s)

	for name, end := range map[string]func(*State){"expired": expire, "used": use} {
		t.Run("ended during the exchange/"+name, func(t *testing.T) {
			s.mutateState(t, open)
			during = end
			defer func() { during = nil }()
			gone(t, "exchange", back("code=one"), 403)
		})
		t.Run("ended before the answer/"+name, func(t *testing.T) {
			s.mutateState(t, open)
			s.mutateState(t, end)
			gone(t, "cancel", back("error=access_denied"), 401)
			gone(t, "answer", back("code=one"), 401)
		})
		t.Run("ended before the login/"+name, func(t *testing.T) {
			s.mutateState(t, open)
			s.mutateState(t, end)
			gone(t, "login start", start(), 401)
		})
	}
	s.mutateState(t, open)
	t.Run("language keeps the way back", func(t *testing.T) {
		expect(t, back("error=access_denied"), 401, reopen, "/lang/en?back=%2fremote%2fconsent%2fgoogle-attempt")
		expect(t, b.do("GET", "/lang/en?back="+url.QueryEscape(path), nil), 303, path+"?lang=en")
		delete(b.cookies, langCookie)
	})
	// Nothing looked up the request in the path, so the page must not offer it.
	for name, w := range map[string]*httptest.ResponseRecorder{"query": b.do("GET", "/remote/consent/no-such-request?a=%zz", nil), "form": b.do("POST", path+"?a=%zz", url.Values{"decision": {"approve"}})} {
		t.Run("unreadable "+name, func(t *testing.T) {
			expect(t, w, 400, "확인하지 못했습니다")
			if strings.Contains(w.Body.String(), `href="/remote/consent/`) {
				t.Error("links to a request nobody checked")
			}
			expect(t, w, 400, "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.")
		})
	}
	t.Run("another account", func(t *testing.T) {
		s.mutateState(t, func(st *State) { st.remote().Attempts["google-attempt"].Owner = "owner_other" })
		w := start()
		expect(t, w, 401, "이 연결을 시작한 Google 계정으로 다시 시작하세요.", "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.")
		if strings.Contains(w.Body.String(), reopen) {
			t.Error("the consent screen would only send the person back here")
		}
		expect(t, back("code=one"), 403, reopen)
	})

	if after := credentials(t, s); after != before || b.cookies[sessionCookie] != "" {
		t.Fatalf("a refused connection left something behind\nbefore %s\nafter  %s", before, after)
	}
	// The same login on an open request does change that state, so the comparison above can fail.
	s.mutateState(t, open)
	expect(t, back("code=one"), 200, path)
	if credentials(t, s) == before || b.cookies[sessionCookie] == "" {
		t.Fatal("a finished login changed nothing")
	}
}
