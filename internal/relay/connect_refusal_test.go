// A connection that stops must say why and what to do next, in both languages, on every screen of the connect flow.
package relay

import (
	"net/http/httptest"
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
