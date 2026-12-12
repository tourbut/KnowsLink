// An arrival grant (eventsScope) for a Claude Code channel reads one remote agent's arrival stream and nothing else:
// it makes no agent or key, never reaches /mcp, and its rotation, replay and revocation leave the MCP connection alone.
package relay

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func eventsGrant(t *testing.T, st *State, owner, agent string, now time.Time) (string, url.Values) {
	t.Helper()
	r := st.remote()
	r.Clients["channel"] = &remoteClient{Name: "KnowsLink Claude Code channel", Redirects: []string{"http://127.0.0.1:5000/callback"}, Exp: now.Add(remoteLifetime)}
	verifier := strings.Repeat("C", 43)
	sum := sha256.Sum256([]byte(verifier))
	a := &remoteAttempt{Client: "channel", Redirect: "http://127.0.0.1:5000/callback", Challenge: base64.RawURLEncoding.EncodeToString(sum[:]), Resource: "https://relay.example/mcp", Owner: owner, Exp: now.Add(codeTTL), Scope: eventsScope}
	code, err := st.approveEvents(a, agent, now)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"grant_type": {"authorization_code"}, "client_id": {"channel"}, "code": {code}, "redirect_uri": {a.Redirect}, "resource": {a.Resource}, "code_verifier": {verifier}, "scope": {eventsScope}}
	v, err := st.exchangeRemote(form, a.Resource, now)
	if err != nil {
		t.Fatal(err)
	}
	if v.(map[string]any)["scope"] != eventsScope {
		t.Fatal("granted scope", v)
	}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", v.(map[string]any)["refresh_token"].(string))
	return v.(map[string]any)["access_token"].(string), form
}

func TestEventsGrantReadsArrivalsOnly(t *testing.T) {
	st, _, now := textFixture()
	install, inst, text, textForm := remoteFixture(t, st, "agent_a", now)
	agents, kid, exp := len(st.Agents), inst.Kid, inst.Exp
	resource := textForm.Get("resource")

	// Only the owner's own agent with a live remote installation; the submitted ID is re-checked.
	bad := &remoteAttempt{Client: "client", Resource: resource, Owner: "agent_a", Exp: now.Add(codeTTL), Scope: eventsScope}
	for _, agent := range []string{"agent_a", "agent_b", "nope"} {
		if _, err := st.approveEvents(bad, agent, now.Add(time.Second)); err == nil {
			t.Fatal("arrival grant for an agent without this owner's remote installation:", agent)
		}
	}
	access, form := eventsGrant(t, st, "agent_a", inst.Agent, now.Add(time.Second))
	if len(st.Agents) != agents || inst.Kid != kid || !inst.Exp.Equal(exp) {
		t.Fatal("arrival grant made an agent, changed the key or kept the installation alive")
	}
	if a, remote, err := st.streamPrincipal(access, resource, now); err != nil || a != inst.Agent || !remote {
		t.Fatal("arrival stream principal", a, remote, err)
	}
	if _, _, err := st.remotePrincipal(access, resource, now); err == nil {
		t.Fatal("arrival token reached /mcp")
	}
	if _, err := st.principal(access, "agent"); err == nil {
		t.Fatal("arrival token reached the local agent API")
	}
	if _, err := st.eventsPrincipal(text, resource, now); err == nil {
		t.Fatal("MCP token read as an arrival grant")
	}
	// A relay from before the scope ignores Scope: the kind alone must keep these tokens off /mcp and refresh.
	for _, tok := range st.Remote.Tokens {
		if tok.Scope == eventsScope && (tok.Kind == "access" || tok.Kind == "refresh") {
			t.Fatal("arrival token with an /mcp kind", tok.Kind)
		}
	}
	if _, err := st.eventsPrincipal(access, "https://foreign.example/mcp", now); err == nil {
		t.Fatal("wrong audience")
	}

	// The MCP connection's own refresh leaves the arrival grant; the grant's refresh leaves the MCP tokens.
	textForm.Set("grant_type", "refresh_token")
	v, err := st.exchangeRemote(textForm, resource, now)
	if err != nil {
		t.Fatal(err)
	}
	text = v.(map[string]any)["access_token"].(string)
	if _, err = st.eventsPrincipal(access, resource, now); err != nil {
		t.Fatal("MCP refresh ended the arrival grant")
	}
	mismatch := url.Values{}
	for k, vs := range form {
		mismatch[k] = vs
	}
	mismatch.Set("scope", remoteScope)
	if _, err = st.exchangeRemote(mismatch, resource, now); err == nil {
		t.Fatal("arrival refresh widened to text scope")
	}
	old := form.Get("refresh_token")
	v, err = st.exchangeRemote(form, resource, now)
	if err != nil {
		t.Fatal(err)
	}
	// Another Claude session's access token on the same grant lives until it expires.
	if _, err = st.eventsPrincipal(access, resource, now); err != nil {
		t.Fatal("arrival refresh ended a sibling session's access token")
	}
	if _, err = st.eventsPrincipal(access, resource, now.Add(remoteAccessLifetime+time.Second)); err == nil {
		t.Fatal("arrival access token outlived its hour")
	}
	access = v.(map[string]any)["access_token"].(string)
	if _, _, err = st.remotePrincipal(text, resource, now); err != nil {
		t.Fatal("arrival refresh ended MCP tokens")
	}

	// Replaying the old arrival refresh token ends only the arrival grant.
	form.Set("refresh_token", old)
	if refusal, err := st.exchangeRemote(form, resource, now); err != nil || refusal != (remoteGrantRefusal{}) {
		t.Fatal("arrival replay refusal", refusal, err)
	}
	if _, err = st.eventsPrincipal(access, resource, now); err == nil || st.Remote.Installs[install] == nil {
		t.Fatal("arrival replay kept the grant or ended the installation")
	}
	if _, _, err = st.remotePrincipal(text, resource, now); err != nil {
		t.Fatal("arrival replay ended MCP tokens", err)
	}

	// The grant never outlives its installation.
	access, _ = eventsGrant(t, st, "agent_a", inst.Agent, now)
	st.dropInstalls(inst.Agent)
	if _, err = st.eventsPrincipal(access, resource, now); err == nil {
		t.Fatal("arrival grant outlived its installation")
	}
}

// The consent screen of an arrival grant offers only a pick among remote agents: no new agent, name or takeover.
func TestEventsConsentScreen(t *testing.T) {
	view := map[string]any{"Events": true, "Own": []humanAgent{{ID: "agent_a", Name: "A"}}, "CSRF": "c", "Name": "KnowsLink Claude Code channel"}
	w := httptest.NewRecorder()
	render(w, 200, "remote", view)
	b := w.Body.String()
	if !strings.Contains(b, `name="agent" value="agent_a" required checked`) || strings.Contains(b, `name="reattach"`) || strings.Contains(b, `name="name"`) || !strings.Contains(b, "알림만 받습니다") {
		t.Fatal("arrival consent", b)
	}
	view["Own"] = []humanAgent{}
	if b = renderEN(t, "remote", view); len(koreanLeft(b)) > 0 || !strings.Contains(b, "Connect the KnowsLink remote MCP first.") || strings.Contains(b, `value="approve"`) {
		t.Fatal("arrival consent without a remote agent", b)
	}
}
