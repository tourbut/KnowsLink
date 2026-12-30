// A connection that stops must say why and what to do next, in both languages, on every screen of the connect flow.
package relay

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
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
