//go:build integration && googlefixture

// Opt-in loopback fixture for SCORE-BOOST-008: the web app (WEB_DIST) on remote consent requests, a stand-in Google
// that only offers "cancel" (it counts each visit, so a repeat shows), and a synthetic Google sign-in. No real Google,
// mail, external account or production address is involved.
package relay

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestRemoteGoogleBrowserFixture(t *testing.T) {
	if os.Getenv("TEST_SYNTHETIC_DATABASE") != "1" || os.Getenv("GOOGLE_FIXTURE_MANIFEST") == "" || os.Getenv("WEB_DIST") == "" {
		t.Fatal("explicit isolated fixture configuration required")
	}
	const life = time.Hour
	s, _ := identityService(t, messagePool(t))
	s.WebUI = os.DirFS(os.Getenv("WEB_DIST"))
	var owner string
	s.mutateState(t, func(st *State) {
		now := time.Now()
		owner = st.Members[st.Sessions[hashToken(st.signIn(googleIssuer, "fixture-google", "fixture-google@example.test", "", "", now).Session)].Member].Owner
		rs := st.remote()
		rs.Clients["fx-client"] = &remoteClient{Name: "Synthetic Claude Code", Redirects: []string{"https://app.invalid/cb"}, Exp: now.Add(life)}
		for id, a := range map[string]*remoteAttempt{"fx-out": {}, "fx-cancel": {}, "fx-in": {}, "fx-stale": {Owner: owner}, "fx-events": {Scope: eventsScope}} {
			a.Client, a.Redirect, a.State, a.Exp = "fx-client", "https://app.invalid/cb", "synthetic", now.Add(life)
			rs.Attempts[id] = a
		}
	})
	var mu sync.Mutex
	visits := map[string]int{} // stand-in Google visits per consent request
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/fake-google/auth":
			state := r.URL.Query().Get("state")
			var remote string
			s.mutateState(t, func(st *State) {
				if a := st.GoogleAttempts[hashToken(state)]; a != nil {
					remote = a.Remote
				}
			})
			mu.Lock()
			visits[remote]++
			mu.Unlock()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<!doctype html><title>Stand-in Google</title><h1>Stand-in Google</h1><a id="cancel" href="/auth/google/callback?error=access_denied&amp;state=%s">Cancel</a>`, html.EscapeString(state))
			return
		case "/fixture/visits":
			mu.Lock()
			defer mu.Unlock()
			_ = json.NewEncoder(w).Encode(visits)
			return
		case "/fixture/signin": // a Google session, as after a sign-in; checked 10 minutes ago with ?stale=1
			if r.Method != "POST" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != server.URL) {
				http.Error(w, "fixture origin or method refused", 403)
				return
			}
			var token string
			s.mutateState(t, func(st *State) {
				token = st.signIn(googleIssuer, "fixture-google", "fixture-google@example.test", "", "", time.Now()).Session
				if r.URL.Query().Get("stale") == "1" {
					st.Sessions[hashToken(token)].Verified = time.Now().Add(-10 * time.Minute)
				}
			})
			setCookie(w, sessionCookie, token, int(sessionAbsolute/time.Second))
			w.WriteHeader(204)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/remote/consent/") && !strings.HasPrefix(r.URL.Path, webAPIPrefix+"/remote/consent/") &&
			!strings.HasPrefix(r.URL.Path, "/auth/google") && !strings.HasPrefix(r.URL.Path, webAPIPrefix+"/auth/google") && !strings.HasPrefix(r.URL.Path, "/assets/") {
			http.Error(w, "outside remote Google fixture scope", 403)
			return
		}
		s.Handler().ServeHTTP(w, r)
	}))
	defer server.Close()
	s.Google = &GoogleLogin{config: oauth2.Config{ClientID: "synthetic", RedirectURL: server.URL + "/auth/google/callback", Endpoint: oauth2.Endpoint{AuthURL: server.URL + "/fake-google/auth"}}}
	data, _ := json.Marshal(map[string]any{"origin": server.URL, "expires_at": time.Now().Add(life).UTC().Format(time.RFC3339)})
	if err := os.WriteFile(os.Getenv("GOOGLE_FIXTURE_MANIFEST"), data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Log("remote Google fixture ready; synthetic accounts only")
	<-time.After(life)
}
