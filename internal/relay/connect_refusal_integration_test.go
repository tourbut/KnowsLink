//go:build integration

// The connect refusals over the real routes and Postgres: the request survives every cause but expiry, and the same
// person can go back and finish.
package relay

import (
	"net/url"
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
	html := []string{"Accept", "text/html"}
	expect(t, b.do("GET", "/remote/oauth/authorize?client_id=gone", nil, html...), 400, "받을 수 없습니다")
	q := url.Values{"response_type": {"code"}, "client_id": {"gone"}, "redirect_uri": {"https://app.invalid/cb"}, "resource": {"https://example.com/mcp"}, "code_challenge": {oauth2.S256ChallengeFromVerifier(oauth2.GenerateVerifier())}, "code_challenge_method": {"S256"}}
	expect(t, b.do("GET", "/remote/oauth/authorize?"+q.Encode(), nil, html...), 400, "등록이 없거나 만료")
	expect(t, b.do("GET", "/remote/oauth/authorize?"+q.Encode(), nil), 400, `{"error":"invalid_request"}`)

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
	// The request outlived every refusal: the same person finishes it.
	expect(t, b.do("POST", path, form()), 200, "https://app.invalid/cb?code=")
	if w := b.do("POST", path, form()); w.Code != 401 || strings.Contains(w.Body.String(), back) {
		t.Fatal("used request offers a way back", w.Code)
	}
}
