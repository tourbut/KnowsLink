//go:build integration

// The web API runs the real session, re-check, cross-origin and form handlers behind each screen and answers in JSON.
package relay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// webDo sends one JSON request as the browser b, keeping its cookies, and returns the status and decoded body.
func webDo(b *browser, method, path, body string, header ...string) (*httptest.ResponseRecorder, map[string]any) {
	b.t.Helper()
	req := httptest.NewRequest(method, webAPIPrefix+path, strings.NewReader(body))
	req.RemoteAddr = b.ip + ":40000"
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	for name, value := range b.cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, req)
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c.Value
		}
	}
	out := map[string]any{}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Header().Get("Content-Type") != "application/json" {
		b.t.Fatalf("%s %s not JSON: %d %s", method, path, w.Code, w.Body)
	}
	return w, out
}

func TestWebAPIPostgres(t *testing.T) {
	if os.Getenv("TEST_SYNTHETIC_DATABASE") != "1" || os.Getenv("TEST_DATABASE_URL") == "" {
		t.Fatal("isolated database required")
	}
	pool, e := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	s, mail := identityService(t, pool)
	b := &browser{t, s.Handler(), "192.0.2.61", map[string]string{}}
	call := func(method, path, body string, status int, header ...string) map[string]any {
		t.Helper()
		w, out := webDo(b, method, path, body, header...)
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, status, w.Body)
		}
		return out
	}
	want := func(out map[string]any, key, value string) {
		t.Helper()
		if got := out[key]; got != value && errorCode(out) != value {
			t.Fatalf("want %s %q in %v", key, value, out)
		}
	}

	// The path refusal and the body parse run inside boundedHTTP: they spend admission and carry the shared headers.
	for _, c := range []struct{ method, path, body, code string }{{"GET", "/owner", "", "not_found"}, {"POST", "/home/profile", `{"name":1}`, "invalid_schema"}} {
		w, out := webDo(b, c.method, c.path, c.body)
		if errorCode(out) != c.code || w.Header().Get("Referrer-Policy") != "no-referrer" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
			t.Fatalf("%s %s: %d %v %v", c.method, c.path, w.Code, out, w.Header())
		}
	}

	// Landing and login: no session is 401, the OTP flow answers the next screen and sets the same session cookie.
	want(call("GET", "/", "", 200), "page", "start")
	want(call("GET", "/home/agents", "", 401), "code", "invalid_auth")
	want(call("POST", "/home/profile", `{"name":"웹 회원"}`, 401), "code", "invalid_auth")
	email := "web@webapi.invalid"
	want(call("POST", "/auth/start", `{"email":"`+email+`"}`, 200), "next", "/auth/verify")
	want(call("GET", "/auth/verify", "", 200), "page", "verify")
	want(call("POST", "/auth/verify", `{"code":"000000x"}`, 401), "code", "invalid_auth")
	want(call("POST", "/auth/verify", `{"code":"`+mail.code(email)+`"}`, 200), "next", "/home")
	want(call("GET", "/home", "", 200), "next", "/home/name")
	want(call("POST", "/home/profile", `{"name":"웹 회원"}`, 200), "next", "/home")
	for _, page := range []string{"", "/agents", "/friends", "/account", "/new", "/legacy", "/receipts"} {
		if out := call("GET", "/home"+page, "", 200); out["page"] == nil || out["data"] == nil {
			t.Fatalf("/home%s view: %v", page, out)
		}
	}

	// Writes keep the stdlib cross-origin check: a cross-site or foreign-origin browser write never runs.
	want(call("POST", "/home/agents", `{"name":"웹 도우미"}`, 403, "Sec-Fetch-Site", "cross-site"), "code", "forbidden")
	want(call("POST", "/home/agents", `{"name":"웹 도우미"}`, 403, "Origin", "https://foreign.invalid"), "code", "forbidden")

	// My agents: create, key rotation and a kept-input name refusal.
	created := call("POST", "/home/agents", `{"name":"웹 도우미","attempt":"web-api-create-0001"}`, 200)["next"].(string)
	agent := strings.TrimPrefix(created, "/home/agents#agent-")
	if agent == created || !agentPattern.MatchString(agent) {
		t.Fatalf("created agent %q", created)
	}
	want(call("POST", "/home/agents", `{"name":"웹 도우미","attempt":"web-api-create-0001"}`, 200), "next", created)
	rotate := call("POST", "/home/connect", `{"agent":"`+agent+`","client":"`+supportedClient+`","mode":"rotate"}`, 200)
	if data, _ := rotate["data"].(map[string]any); rotate["page"] != "connection" || data["Mode"] != "rotate" || data["Token"] == "" {
		t.Fatalf("rotate: %v", rotate)
	}
	named := call("POST", "/home/agent-name", `{"agent":"`+agent+`","name":"  "}`, 422)
	if named["error"].(map[string]any)["message"] == "" {
		t.Fatalf("name refusal without problem: %v", named)
	}

	// Friends and conversations, pre-approval and arrival alerts keep their handler refusals.
	want(call("POST", "/home/friends/request", `{"code":"","consent":"yes"}`, 422), "code", "invalid_input")
	want(call("POST", "/home/friends/request", `{"code":"no-such-code","consent":"yes"}`, 200), "next", "/home/friends?n=requested")
	want(call("POST", "/home/conversation/send", `{"from":"`+agent+`","to":"agent_none","text":"웹","attempt":"web-api-send-000001"}`, 403), "code", "forbidden")
	want(call("POST", "/home/grant-create", `{"from":"`+agent+`","to":"agent_none","kind":"orca.task.v1"}`, 422), "code", "grant_consent")
	want(call("POST", "/home/routine-set", `{"agent":"`+agent+`","consent":"yes","url":"x","key":"y"}`, 422), "code", "routine_unavailable")
	want(call("GET", "/connect/no-such-attempt", "", 401), "code", "invalid_auth")

	// Past the 5-minute re-check, the same reason code comes back and nothing changes.
	s.mutateState(t, func(st *State) {
		st.Sessions[hashToken(b.cookies[sessionCookie])].Verified = time.Now().Add(-reauthWindow - time.Minute)
		st.Rates = map[string][]time.Time{}
	})
	// Statuses stay those of the forms: person actions answer 403, agent-key actions 422 (statusFor).
	for _, c := range []struct {
		path, body string
		status     int
	}{
		{"/home/grant-create", `{"from":"` + agent + `","to":"agent_none","kind":"orca.task.v1","consent":"yes"}`, 403},
		{"/home/routine-set", `{"agent":"` + agent + `","consent":"yes","url":"x","key":"y"}`, 403},
		{"/home/agents", `{"name":"웹 도우미 2"}`, 422},
		{"/home/agent-revoke", `{"agent":"` + agent + `"}`, 422},
		{"/auth/logout-all", `{}`, 403},
	} {
		want(call("POST", c.path, c.body, c.status), "code", "reauth_required")
	}

	// Language and logout answer like the form: the saved locale drives later views, logout ends the session.
	want(call("POST", "/home/language", `{"lang":"en"}`, 200), "next", "/home/account?n=language#language")
	if data := call("GET", "/home/account", "", 200)["data"].(map[string]any); data["Title"] != "Settings" {
		t.Fatalf("english view: %v", data["Title"])
	}
	want(call("POST", "/auth/logout", `{}`, 200), "next", "/?n=logout")
	want(call("GET", "/home/agents", "", 401), "code", "invalid_auth")
}
