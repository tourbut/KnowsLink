//go:build integration

// `claude mcp login` registers and authorizes with both advertised scopes; the consent is the ordinary text one.
package relay

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

func TestRemoteBothScopesHTTP(t *testing.T) {
	if os.Getenv("TEST_SYNTHETIC_DATABASE") != "1" || os.Getenv("TEST_DATABASE_URL") == "" {
		t.Fatal("isolated database required")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s, _ := identityService(t, pool)
	s.Google = &GoogleLogin{config: oauth2.Config{ClientID: "synthetic", RedirectURL: "https://example.com/auth/google/callback"}}
	b := &browser{t, s.Handler(), "192.0.2.41", map[string]string{}}
	both, redirect := remoteScope+" "+eventsScope, "http://localhost:3118/callback"
	req := httptest.NewRequest("POST", "/remote/oauth/register", strings.NewReader(`{"client_name":"Claude Code (knowslink)","redirect_uris":["`+redirect+`"],"token_endpoint_auth_method":"none","application_type":"native","scope":"`+both+`"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, req)
	expect(t, w, 201)
	var client struct {
		ID    string `json:"client_id"`
		Scope string `json:"scope"`
	}
	if json.Unmarshal(w.Body.Bytes(), &client) != nil || client.ID == "" || client.Scope != remoteScope {
		t.Fatal("register", w.Body)
	}
	q := url.Values{"response_type": {"code"}, "client_id": {client.ID}, "redirect_uri": {redirect}, "resource": {"https://example.com/mcp"}, "scope": {both}, "state": {"s"}, "code_challenge": {oauth2.S256ChallengeFromVerifier(oauth2.GenerateVerifier())}, "code_challenge_method": {"S256"}}
	res := b.do("GET", "/remote/oauth/authorize?"+q.Encode(), nil)
	expect(t, res, 303)
	id := strings.TrimPrefix(res.Header().Get("Location"), "/remote/consent/")
	s.mutateState(t, func(st *State) {
		if a := st.remote().Attempts[id]; a == nil || a.Scope != "" {
			t.Fatal("not the ordinary text consent", a)
		}
	})
	// Before sign-in too, each consent tells what it opens: arrival-only says nothing of messages, files or memories.
	expect(t, b.do("GET", "/remote/consent/"+id, nil), 200, "Google 계정 확인", "메시지와 파일을 주고받습니다", "메모리를 저장하고")
	q.Set("scope", eventsScope)
	res = b.do("GET", "/remote/oauth/authorize?"+q.Encode(), nil)
	expect(t, res, 303)
	res = b.do("GET", res.Header().Get("Location"), nil)
	expect(t, res, 200, "Google 계정 확인", "도착했다는 알림만 받습니다")
	if body := res.Body.String(); strings.Contains(body, "메모리를 저장하고") || strings.Contains(body, "메시지와 파일을") {
		t.Fatal("an arrival-only consent tells about more than arrivals")
	}
}
