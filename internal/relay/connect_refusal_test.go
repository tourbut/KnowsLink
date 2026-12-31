// A connection that stops must say why and what to do next, in both languages, on every screen of the connect flow.
package relay

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func refusalPages(t *testing.T, draw func(*httptest.ResponseRecorder)) (ko, en *httptest.ResponseRecorder) {
	t.Helper()
	ko, en = httptest.NewRecorder(), httptest.NewRecorder()
	en.Header().Set("Content-Language", "en")
	draw(ko)
	draw(en)
	if left := koreanLeft(en.Body.String()); len(left) > 0 {
		t.Fatal("Korean on the English page", left)
	}
	return ko, en
}

func TestConsentRefusalSaysCauseAndWayBack(t *testing.T) {
	seen := map[string]string{}
	for _, code := range []string{"invalid_auth", "reauth_required", "invalid_csrf", "invalid_schema", "sender_not_allowed", "unavailable"} {
		ko, _ := refusalPages(t, func(w *httptest.ResponseRecorder) { consentRefused(w, "att", 400, fault(code)) })
		body := ko.Body.String()
		problem := body[strings.Index(body, `id="problem"`):]
		problem = problem[:strings.Index(problem, "</p>")]
		if other, dup := seen[problem]; dup {
			t.Fatal(code, "reads the same as", other)
		}
		seen[problem] = code
		// An expired or used request cannot be reopened; every other one can.
		if back := strings.Contains(body, `href="/remote/consent/att"`); back != (code != "invalid_auth") {
			t.Fatal(code, "way back", back)
		}
		if !strings.Contains(body, "안내") || !strings.Contains(body, "세요.") {
			t.Fatal(code, "no next step", body)
		}
	}
}

func TestAuthorizeRefusalByClient(t *testing.T) {
	seen := map[string]bool{}
	for _, code := range []string{"invalid_schema", "invalid_auth", "capacity", "unavailable"} {
		r := httptest.NewRequest("GET", "/remote/oauth/authorize", nil)
		w := httptest.NewRecorder()
		authorizeRefused(w, r, fault(code))
		if w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"invalid_request"}` {
			t.Fatal("client answer changed", w.Code, w.Body)
		}
		r.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
		ko, _ := refusalPages(t, func(w *httptest.ResponseRecorder) { authorizeRefused(w, r, fault(code)) })
		body := ko.Body.String()
		if ko.Code != 400 || ko.Header().Get("Location") != "" || !strings.HasPrefix(ko.Header().Get("Content-Type"), "text/html") || seen[body] || !strings.Contains(body, "세요.") {
			t.Fatal(code, ko.Code, body)
		}
		seen[body] = true
	}
}

func TestReturnPageNamesTheCancel(t *testing.T) {
	for _, denied := range []bool{true, false} {
		ko, _ := refusalPages(t, func(w *httptest.ResponseRecorder) {
			render(w, 200, "remote-return", map[string]any{"Target": "https://app.invalid/cb", "Denied": denied})
		})
		if got := strings.Contains(ko.Body.String(), "연결을 취소했습니다."); got != denied {
			t.Fatal("cancel text", denied, got)
		}
	}
}

func TestSharedRefusalsNameTheNextStep(t *testing.T) {
	general := safeProblem(fault("no_such_code"))
	for _, code := range []string{"capacity", "invalid_auth", "invalid_schema", "sender_not_allowed", "routine_unavailable"} {
		text := safeProblem(fault(code))
		if text == general || !strings.Contains(text, "세요.") {
			t.Fatal(code, text)
		}
		if en := tr("en", text); en == text || hangul.MatchString(en) {
			t.Fatal("untranslated", code, en)
		}
	}
}

// An app shows the person what the sign-in endpoints answer, so each JSON refusal says the cause and the next step in
// the only characters RFC 6749 section 5.2 lets an error_description hold.
func TestOAuthRefusalSaysCauseAndNextStep(t *testing.T) {
	s := &Service{} // no public origin: nothing is served yet
	post := func(h func(w *httptest.ResponseRecorder)) string {
		w := httptest.NewRecorder()
		h(w)
		var v map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || len(v) != 2 || v["error_description"] == "" || v["error_description"] != oauthNext[v["error"]] {
			t.Error("no next step", w.Code, w.Body)
		}
		return v["error"]
	}
	if got := post(func(w *httptest.ResponseRecorder) {
		s.remoteRegister(w, httptest.NewRequest("POST", "/remote/oauth/register", strings.NewReader(`{}`)))
	}); got != "temporarily_unavailable" {
		t.Error("register", got)
	}
	if got := post(func(w *httptest.ResponseRecorder) {
		s.remoteToken(w, httptest.NewRequest("POST", "/remote/oauth/token", nil))
	}); got != "invalid_request" {
		t.Error("token", got)
	}
	guide, err := os.ReadFile("../../web/src/mcp-guide.jsx")
	if err != nil {
		t.Fatal(err)
	}
	for code, text := range oauthNext {
		if strings.ContainsFunc(text, func(r rune) bool { return r < ' ' || r > '~' || r == '"' || r == '\\' }) || strings.Count(text, ".") < 2 {
			t.Error(code, text)
		}
		if !strings.Contains(string(guide), code) {
			t.Error("the web guide does not explain", code)
		}
	}
}

// An app connecting a person shows these JSON refusals as they are, so each names the cause and the next step; the
// code stays as it was for clients that read only error.
func TestConnectJSONRefusalSaysCauseAndNextStep(t *testing.T) {
	for code, status := range map[string]int{"invalid_signature": 422, "key_exists": 409} {
		w := httptest.NewRecorder()
		connectionResponse(w, errorBody(fault(code)), nil)
		var v map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || w.Code != status || len(v) != 2 || v["error"] != code || v["error_description"] != connectNext[code] {
			t.Fatal(code, w.Code, w.Body)
		}
		if text := v["error_description"]; strings.ContainsFunc(text, func(r rune) bool { return r < ' ' || r > '~' || r == '"' || r == '\\' }) || !strings.Contains(text, "again") || strings.Count(text, ".") < 2 {
			t.Fatal(code, text)
		}
	}
	if v := errorBody(fault("invalid_auth")); len(v) != 1 {
		t.Fatal("other refusals gained a description", v)
	}
}

// The same codes outside the connect flow keep a bare error: "connect again" is wrong advice for a bad /v1/send
// signature or an agent ID the owner API already holds.
func TestNonConnectRefusalHasNoConnectAdvice(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	st := newState()
	st.Owners["a"] = &Owner{hashToken("owner-a"), true}
	st.Agents["agent_a"] = &Agent{Owner: "a", Keys: map[string]*Key{"key1": {Public: other}}}
	st.TestAgents = map[string]bool{"agent_a": true, "agent_b": true}
	e, err := Parse(wire(t, signer, firstID, "agent_a", "agent_b", "relay.test.message", "trial-idempotent-01", "", map[string]any{"text": "ping"}, now.Add(time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	_, sendErr := st.ingest("agent_a", e, "", now)
	_, agentErr := st.operateAs("agents", "a", "owner", command{Agent: "agent_a", Kid: "key2"}, now, false)
	for code, err := range map[string]error{"invalid_signature": sendErr, "key_exists": agentErr} {
		w := httptest.NewRecorder()
		respond(w, nil, err) // what /v1/send and /v1/agents write
		var v map[string]string
		if json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v) != 1 || v["error"] != code {
			t.Fatal(code, w.Code, w.Body)
		}
	}
}

// Another account and a server that could not answer each say why the connection stopped and how to go on (ko, en).
func TestConnectStopsSayWhyAndWayOn(t *testing.T) {
	ko, en := refusalPages(t, func(w *httptest.ResponseRecorder) { consentRefused(w, "att", 401, fault("remote_account")) })
	if body := ko.Body.String(); !strings.Contains(body, "계정과 다르거나") || !strings.Contains(body, "이 연결을 시작한 Google 계정으로 다시 시작하세요.") || !strings.Contains(body, "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.") {
		t.Fatal("remote_account ko", body)
	}
	if body := en.Body.String(); !strings.Contains(body, "different account") || !strings.Contains(body, "from the app that started it") {
		t.Fatal("remote_account en", body)
	}
	for _, v := range []refusal{{403, deviceOtherAccount, false, false}, {503, connectUnavailable, false, false}} {
		ko, en := refusalPages(t, func(w *httptest.ResponseRecorder) { refused(w, "클라이언트 연결", v) })
		want := map[int][2]string{403: {"계정과 다르거나", "different account"}, 503: {"서버가 응답하지 못해", "could not answer"}}[v.status]
		if !strings.Contains(ko.Body.String(), want[0]) || !strings.Contains(ko.Body.String(), "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.") || !strings.Contains(en.Body.String(), want[1]) || !strings.Contains(en.Body.String(), "from the app that started it") {
			t.Fatal(v.status, ko.Body, en.Body)
		}
	}
	if !strings.Contains(connectUnavailable, "잠시 뒤 다시 시도하세요.") || !strings.Contains(connectUnavailable, "링크를 다시 여세요.") || !strings.Contains(connectUnavailable, "만료") {
		t.Fatal("unavailable lost the retry, the reopen or the expired step", connectUnavailable)
	}
}
