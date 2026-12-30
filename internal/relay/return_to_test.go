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

// A refusal that asks for the re-check names the refused action's own screen. An outside, unlisted, unknown or empty
// one sends no next, so that re-check goes home.
func TestRefusalReauthReturnsToTheActionScreen(t *testing.T) {
	const field = `<input type="hidden" name="next"`
	page := func(reauth bool, screen string) string {
		w := httptest.NewRecorder()
		refusedAt(w, "내 에이전트", refusal{422, safeProblem(fault("reauth_required")), reauth, false}, "/home/agents", screen)
		return w.Body.String()
	}
	for _, c := range []struct{ path, agent, want string }{
		{"create", "", "/home/agents#add-agent"},
		{"agent-revoke", "agent_0a1b", "/home/agents#revoke-agent_0a1b"},
	} {
		if body := page(true, memberScreen(c.path, c.agent)); !strings.Contains(body, `action="/auth/reauth">`+field+` value="`+c.want+`">`) {
			t.Errorf("%s does not return to %s", c.path, c.want)
		}
	}
	for _, screen := range []string{
		"", "/home", "/home/legacy#agents", "/home/agents#other", "https://evil.test/home/agents", "//evil.test/home/agents", "javascript:alert(1)",
		memberScreen("agent-revoke", ""), memberScreen("agent-revoke", "//evil.test"), memberScreen("agent-revoke", `a"><script>`),
		memberScreen("key-revoke", "agent_0a1b"), memberScreen("connect", "agent_0a1b"), memberScreen("confirm", ""), memberScreen("device-confirm", ""),
	} {
		if body := page(true, screen); strings.Contains(body, field) || !strings.Contains(body, `action="/auth/reauth"`) {
			t.Errorf("%q is not left to go home", screen)
		}
	}
	if body := page(false, "/home/agents"); strings.Contains(body, field) {
		t.Error("a refusal without a re-check carries a return screen")
	}

	for agent, want := range map[string]string{"": "/home/memory", "agent_0a1b": "/home/memory?agent=agent_0a1b", "//evil.test": "", "a&next=//evil.test": ""} {
		form := url.Values{"agent": {agent}, "next": {"//evil.test"}}
		r := httptest.NewRequest("POST", "/home/memory/delete", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Referer", "https://evil.test/home/memory")
		w := httptest.NewRecorder()
		memoryRefused(w, r, fault("reauth_required"))
		body := w.Body.String()
		if want == "" && strings.Contains(body, field) || want != "" && !strings.Contains(body, field+` value="`+want+`"`) || strings.Contains(body, "evil") {
			t.Errorf("memory of %q does not return to %q", agent, want)
		}
	}
}
