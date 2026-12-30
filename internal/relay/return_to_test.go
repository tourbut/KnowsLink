// The re-check leads back only to the listed screens of ours; every other address goes home.
package relay

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestReturnTo(t *testing.T) {
	ask := func(next string) string {
		r := httptest.NewRequest("POST", "/auth/reauth", strings.NewReader(url.Values{"next": {next}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return returnTo(r)
	}
	for _, ours := range []string{"/home/agents", "/home/agents#add-agent", "/home/agents#grants", "/home/agents#routines", "/home/agents#claude-routines", "/home/agents#revoke-agent_0a1b", "/home/memory", "/home/memory?agent=agent_0a1b", "/home/account#security"} {
		if got := ask(ours); got != ours {
			t.Errorf("returnTo(%q) = %q", ours, got)
		}
	}
	for _, other := range []string{
		"", "friends", "/", "/home", "home/agents", "/home/legacy", "/home/legacy#agents", "/home/agents/", "/home/agents?n=revoked", "/home/agents#other",
		"https://evil.test/home/agents", "//evil.test/home/agents", "///evil.test", "/\\evil.test", "\\/evil.test", "javascript:alert(1)", "https:/home/agents",
		"%2Fhome%2Fagents", "/home/agents%23routines", "%2F%2Fevil.test", "/home/%61gents", "/home/memory?agent=%2F%2Fevil.test", "/home/memory?agent=a&next=//evil.test",
		"/home/agents\n", "/home/agents\r\nLocation: //evil.test", " /home/agents", "/home/agents#revoke-", "/home/agents#revoke-a/../b", "/home/../agents", "/home/agents@evil.test",
		"/home/agents#revoke-" + strings.Repeat("a", 200), "/auth/logout",
	} {
		if got := ask(other); got != "" {
			t.Errorf("returnTo(%q) = %q, want none", other, got)
		}
	}
}

// Every re-check form on the member screens names a listed screen, so a typo cannot silently send someone home.
func TestReauthFormsReturnToTheirScreen(t *testing.T) {
	st, ids, _, now := humanFixture(t)
	view, err := st.humanView(ids["a"], &Session{}, "agents", httptest.NewRequest("GET", "/home/agents", nil), now)
	if err != nil {
		t.Fatal(err)
	}
	own := view["Own"].([]humanAgent)
	view["SelfConnected"] = true
	view["Routines"] = []routineView{{Agent: own[0]}}
	view["ClaudeRoutines"] = []claudeView{{Agent: own[0]}}
	pages := map[string]map[string]any{
		"human-agents":  view,
		"human-account": {"Section": "account", "Title": "설정", "Lang": "ko"},
		"human-memory":  {"Section": "memory", "Title": "내 메모리", "Scope": "agent_a"},
	}
	form := regexp.MustCompile(`action="/auth/reauth"><input type="hidden" name="next" value="([^"]*)"`)
	for name, data := range pages {
		body := renderHumanPage(t, name, data)
		found := form.FindAllStringSubmatch(body, -1)
		if len(found) == 0 || len(found) != strings.Count(body, `action="/auth/reauth"`) {
			t.Errorf("%s: %d of %d re-check forms say where to return", name, len(found), strings.Count(body, `action="/auth/reauth"`))
		}
		for _, m := range found {
			if !reauthScreens.MatchString(m[1]) {
				t.Errorf("%s returns to unlisted %q", name, m[1])
			}
		}
	}
}
