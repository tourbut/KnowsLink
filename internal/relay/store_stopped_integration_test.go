//go:build integration

// A stopped state store over the real routes: admission fails first, a person's screen says why and what to do next,
// a connecting app reads the cause and next step, and every other address a machine or the web app reads keeps the JSON it had.
package relay

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"golang.org/x/oauth2"
)

func TestStoppedStoreAnswersHTTP(t *testing.T) {
	pool := messagePool(t)
	s, _ := identityService(t, pool)
	s.Google = &GoogleLogin{config: oauth2.Config{RedirectURL: "https://example.com/auth/google/callback"}}
	pool.Close() // the store is really gone: every admission transaction fails to begin
	b := &browser{t, s.Handler(), "192.0.2.79", map[string]string{}}
	en := []string{"Accept-Language", "en"}

	for _, page := range []struct{ method, path string }{
		{"GET", "/"}, {"GET", "/home"}, {"GET", "/home/agents"}, {"GET", "/connect/some-id"}, {"GET", "/remote/consent/some-id"},
		{"GET", "/privacy"}, {"GET", "/auth/verify"}, {"GET", "/auth/google/callback?state=x"}, {"POST", "/auth/start"}, {"POST", "/home/agents"},
	} {
		expect(t, b.do(page.method, page.path, nil), 503, storeStopped)
		expect(t, b.do(page.method, page.path, nil, en...), 503, "so the request was not processed. Nothing changed. Try again in a moment.")
	}
	// The app opens OAuth authorize in a person's browser: a page only when Accept names text/html, else the sign-in JSON (D217).
	html := []string{"Accept", "text/html,application/xhtml+xml"}
	expect(t, b.do("GET", "/remote/oauth/authorize", nil, html...), 503, storeStopped)
	expect(t, b.do("GET", "/remote/oauth/authorize", nil, append(html, en...)...), 503, "so the request was not processed. Nothing changed. Try again in a moment.")
	// The Google start keeps the next step its own failure page names for a device or remote connection.
	expect(t, b.do("POST", "/auth/google", url.Values{"connection": {"c"}}), 503, "앱이 보여 준 연결 링크를 다시 여세요.")
	expect(t, b.do("POST", "/auth/google", url.Values{"remote": {"r"}}), 503, "로그인을 시작하지 못했습니다", `href="/remote/consent/r"`)
	expect(t, b.do("POST", "/auth/google", url.Values{"connection": {"c"}}, en...), 503, "Open the connection link the app showed you again.")

	before := httptest.NewRecorder()
	respond(before, nil, fault("unavailable"))
	// A connecting app reads why and what to do next: both languages on /v1/connect/, ASCII on the OAuth sign-in endpoints.
	connect := `{"error":"unavailable","error_description":"` + connectNext["unavailable"] + `"}` + "\n"
	signIn := `{"error":"unavailable","error_description":"` + oauthNext["unavailable"] + `"}` + "\n"
	for _, machine := range []struct{ method, path, body string }{
		{"POST", "/v1/send", before.Body.String()},
		{"POST", "/v1/pull", before.Body.String()},
		{"POST", "/v1/connect/start", connect},
		{"POST", "/v1/connect/poll", connect},
		{"POST", "/v1/connect/info", connect},
		{"POST", "/v1/connect/prepare", connect},
		{"POST", "/v1/connect/complete", connect},
		{"POST", "/mcp", before.Body.String()},
		{"GET", "/owner", before.Body.String()},
		{"GET", "/install/v1/x", before.Body.String()},
		{"GET", "/.well-known/oauth-authorization-server", signIn},
		{"GET", "/.well-known/oauth-protected-resource", signIn},
		{"POST", "/remote/oauth/register", signIn},
		{"POST", "/remote/oauth/token", signIn},
		{"POST", "/remote/oauth/revoke", before.Body.String()},
		{"GET", "/web/api/home", `{"error":{"code":"unavailable","data":null,"message":""}}`},
		{"GET", "/web/api/", `{"error":{"code":"unavailable","data":null,"message":""}}`},
	} {
		w := b.do(machine.method, machine.path, nil, "Accept", "text/html")
		if w.Code != 503 || w.Body.String() != machine.body {
			t.Errorf("%s %s changed: %d %s", machine.method, machine.path, w.Code, w.Body)
		}
	}
	for _, accept := range [][]string{nil, {"Accept", "application/json"}} {
		if w := b.do("GET", "/remote/oauth/authorize", nil, accept...); w.Code != 503 || w.Body.String() != `{"error":"unavailable","error_description":"KnowsLink cannot answer right now, so this request was not handled. Wait a few minutes, then try again; if the app still shows this, connect KnowsLink again from the app."}`+"\n" {
			t.Errorf("authorize without text/html changed: %d %s", w.Code, w.Body)
		}
	}
}
