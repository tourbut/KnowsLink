// A client that asks for every scope the metadata lists connects for text only, and that request never widens an
// arrival grant.
package relay

import "testing"

func TestBothScopesMeanText(t *testing.T) {
	both := remoteScope + " " + eventsScope
	for raw, ok := range map[string]bool{"": true, remoteScope: true, eventsScope: true, both: true, eventsScope + " " + remoteScope: true,
		"other": false, remoteScope + " other": false, both + " other": false, remoteScope + " " + remoteScope: false, " ": false} {
		if knownScope(raw) != ok {
			t.Fatalf("scope %q known: %v", raw, !ok)
		}
	}
	st, _, now := textFixture()
	_, inst, _, form := remoteFixture(t, st, "agent_a", now)
	form.Set("grant_type", "refresh_token")
	form.Set("scope", both)
	v, err := st.exchangeRemote(form, form.Get("resource"), now)
	if err != nil || v.(map[string]any)["scope"] != remoteScope {
		t.Fatal("both scopes on a text grant", v, err)
	}
	_, events := eventsGrant(t, st, "agent_a", inst.Agent, now)
	events.Set("scope", both)
	if v, err := st.exchangeRemote(events, events.Get("resource"), now); err == nil {
		t.Fatal("both scopes widened an arrival grant", v)
	}
}
