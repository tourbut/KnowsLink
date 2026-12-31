//go:build integration

// SCORE-BOOST-008: the consent data says SignedOut only when there is no session at all, so the app goes on to Google
// by itself for that person alone; a stale check, another account or a first look while signed in keeps the button.
package relay

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRemoteConsentSignedOutHTTP(t *testing.T) {
	if os.Getenv("TEST_SYNTHETIC_DATABASE") != "1" || os.Getenv("TEST_DATABASE_URL") == "" {
		t.Fatal("isolated database required")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s, _ := identityService(t, pool)
	var token, other, owner string
	s.mutateState(t, func(st *State) {
		now := time.Now()
		token = st.signIn(googleIssuer, "signed-out-a", "signed-out-a@example.test", "", "", now).Session
		owner = st.Members[st.Sessions[hashToken(token)].Member].Owner
		other = st.Members[st.Sessions[hashToken(st.signIn(googleIssuer, "signed-out-b", "signed-out-b@example.test", "", "", now).Session)].Member].Owner
		rs := st.remote()
		rs.Clients["so-client"] = &remoteClient{Name: "합성 앱", Redirects: []string{"https://app.invalid/cb"}, Exp: now.Add(time.Hour)}
		for id, a := range map[string]*remoteAttempt{"so-new": {}, "so-mine": {Owner: owner}, "so-other": {Owner: other}, "so-events": {Scope: eventsScope}} {
			a.Client, a.Redirect, a.State, a.Exp = "so-client", "https://app.invalid/cb", "synthetic", now.Add(5*time.Minute)
			rs.Attempts[id] = a
		}
	})
	consent := func(b *browser, id string) (login, signedOut bool) {
		t.Helper()
		w := b.do("GET", "/web/api/remote/consent/"+id, nil)
		var got struct {
			Page string `json:"page"`
			Data struct{ Login, SignedOut bool }
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Page != "remote" {
			t.Fatalf("%s: %d %s", id, w.Code, w.Body)
		}
		return got.Data.Login, got.Data.SignedOut
	}
	out := &browser{t, s.Handler(), "192.0.2.81", map[string]string{}}
	in := &browser{t, s.Handler(), "192.0.2.82", map[string]string{sessionCookie: token}}
	for _, c := range []struct {
		name, id         string
		b                *browser
		login, signedOut bool
	}{
		{"no session", "so-new", out, true, true},
		{"no session, arrival alerts", "so-events", out, true, true},
		{"no session, a request already tied to an owner", "so-mine", out, true, true},
		{"signed in, first look", "so-new", in, true, false},
		{"signed in, own request", "so-mine", in, false, false},
		{"signed in, another account's request", "so-other", in, true, false},
	} {
		if login, signedOut := consent(c.b, c.id); login != c.login || signedOut != c.signedOut {
			t.Fatalf("%s: Login %v SignedOut %v, want %v %v", c.name, login, signedOut, c.login, c.signedOut)
		}
	}
	// Signed in more than 5 minutes ago: the check is asked again, by the button.
	s.mutateState(t, func(st *State) { st.Sessions[hashToken(token)].Verified = time.Now().Add(-reauthWindow - time.Minute) })
	if login, signedOut := consent(in, "so-mine"); !login || signedOut {
		t.Fatalf("stale check: Login %v SignedOut %v", login, signedOut)
	}
	// The server-drawn page is unchanged: 200 with the button, nothing sent on by itself.
	expect(t, out.do("GET", "/remote/consent/so-new", nil), 200, "Google 계정 확인")
}
