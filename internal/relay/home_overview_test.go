package relay

import (
	"net/http/httptest"
	"testing"
)

// The home overview shows each own agent's connection state and last use, from the same rows as the agent screen;
// the other member screens do not carry them.
func TestHomeOverviewCarriesResumeAndUsage(t *testing.T) {
	st, ids, _, now := humanFixture(t)
	view := func(path string) map[string]any {
		t.Helper()
		v, e := st.humanView(ids["a"], &Session{Verified: now}, path, httptest.NewRequest("GET", "/home", nil), now)
		if e != nil {
			t.Fatal(path, e)
		}
		return v
	}
	home, agents := view("home"), view("agents")
	own := home["Own"].([]humanAgent)
	if len(own) != 2 {
		t.Fatalf("fixture has %d own agents", len(own))
	}
	resume, ok := home["Resume"].(map[string]agentResume)
	if !ok || len(resume) != len(own) {
		t.Fatalf("home resume %#v", home["Resume"])
	}
	for _, a := range own {
		if r := resume[a.ID]; r.State == "" || r != agents["Resume"].(map[string]agentResume)[a.ID] {
			t.Fatalf("home resume of %s = %+v, agents screen %+v", a.ID, r, agents["Resume"])
		}
	}
	if _, ok := home["Usage"]; !ok {
		t.Fatal("home has no Usage")
	}
	for _, path := range []string{"friends", "account", "new"} {
		v := view(path)
		if _, has := v["Resume"]; has {
			t.Fatal(path, "carries Resume")
		}
		if _, has := v["Usage"]; has {
			t.Fatal(path, "carries Usage")
		}
	}
}
