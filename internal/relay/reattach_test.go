// SAR-AGENT-REATTACH-001: a reconnect can take over the owner's live agent; only the key changes and the old ones end.
package relay

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// remoteAttach runs one remote consent for owner (taking over agent when set) and returns the token pair.
func remoteAttach(t *testing.T, st *State, owner, agent string, verified, now time.Time) (access, refresh string, err error) {
	t.Helper()
	st.remote().Clients["client"] = &remoteClient{Name: "Grok", Redirects: []string{"https://grok.com/cb"}, Exp: now.Add(remoteLifetime)}
	verifier := strings.Repeat("C", 43)
	sum := sha256.Sum256([]byte(verifier))
	a := &remoteAttempt{Client: "client", Redirect: "https://grok.com/cb", Challenge: base64.RawURLEncoding.EncodeToString(sum[:]), Resource: "https://relay.example/mcp", Owner: owner, Exp: now.Add(codeTTL)}
	code, err := st.approveRemote(a, "새 원격", agent, verified, now)
	if err != nil {
		return "", "", err
	}
	v, err := st.exchangeRemote(url.Values{"grant_type": {"authorization_code"}, "client_id": {"client"}, "code": {code}, "redirect_uri": {a.Redirect}, "resource": {a.Resource}, "code_verifier": {verifier}}, a.Resource, now)
	if err != nil {
		t.Fatal(err)
	}
	return v.(map[string]any)["access_token"].(string), v.(map[string]any)["refresh_token"].(string), nil
}

// localAttach approves one client attempt as a takeover of agent and, when approved, saves its key.
func localAttach(t *testing.T, st *State, owner, agent string, verified, now time.Time) (string, error) {
	t.Helper()
	token, c, private := deviceFixture(t, st, now)
	c.Owner, c.State = owner, "prepared"
	if err := st.reattachDevice(hashToken(token), owner, agent, verified, now); err != nil {
		if c.State != "prepared" || c.Agent != "" {
			t.Fatal("a refused takeover changed the attempt", c)
		}
		return "", err
	}
	v, err := st.completeConnection(token, supportedClient, base64.RawURLEncoding.EncodeToString(ed25519.Sign(private, connectionBytes(token, c))), now)
	if err != nil {
		t.Fatal(err)
	}
	return v.(map[string]string)["credential"], nil
}

func onlyGrant(t *testing.T, st *State) *Grant {
	t.Helper()
	if len(st.Grants) != 1 {
		t.Fatal("grants", st.Grants)
	}
	for _, g := range st.Grants {
		return g
	}
	return nil
}

func TestReattachRemoteKeepsAgentAndEndsOldCredentials(t *testing.T) {
	st, keys, now := grantFixture(t)
	if err := st.createGrant("owner_1", "grok", "orca", "orca.answer.v1", now); err != nil {
		t.Fatal(err)
	}
	agents := len(st.Agents)
	// Local to remote: the old local key, its credential and signature end; ID, name and grant stay.
	first, firstRefresh, err := remoteAttach(t, st, "owner_1", "grok", now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, install, err := st.remotePrincipal(first, "https://relay.example/mcp", now)
	if err != nil || install.Agent != "grok" || st.Agents["grok"].Name != "grok" || len(st.Agents) != agents {
		t.Fatal("takeover made or renamed an agent", install, err)
	}
	if _, err := st.principal("grok", "agent"); err == nil {
		t.Fatal("old local credential still accepted")
	}
	if _, err := st.ingestPublicText("grok", kindText(t, 1, "grok", "orca", "orca.answer.v1", answerBody, now, keys["grok"]), now); err == nil || err.Error() != "invalid_auth" {
		t.Fatal("old local key signature still accepted")
	}
	if g := onlyGrant(t, st); !slices.Equal(g.FromKeys, []string{install.Kid}) || !st.grantLive(g, now) {
		t.Fatal("grant did not follow the new key", g)
	}
	st.remote().Routines["grok"] = &routineWake{URL: "https://api2.cursor.sh/automations/webhook/x"}
	// Remote to remote: the earlier installation's access and refresh tokens end; the routine stays.
	second, _, err := remoteAttach(t, st, "owner_1", "grok", now, now)
	if err != nil {
		t.Fatal(err)
	}
	st.sweep(now)
	if _, _, err := st.remotePrincipal(first, "https://relay.example/mcp", now); err == nil {
		t.Fatal("old access token still accepted")
	}
	refresh := url.Values{"grant_type": {"refresh_token"}, "client_id": {"client"}, "refresh_token": {firstRefresh}, "resource": {"https://relay.example/mcp"}}
	if v, err := st.exchangeRemote(refresh, "https://relay.example/mcp", now); err == nil {
		t.Fatal("old refresh token still accepted", v)
	}
	_, install, err = st.remotePrincipal(second, "https://relay.example/mcp", now)
	if err != nil || install.Agent != "grok" || len(st.Remote.Installs) != 1 || st.Remote.Routines["grok"] == nil {
		t.Fatal("second takeover", install, err, st.Remote.Routines)
	}
	if g := onlyGrant(t, st); !slices.Equal(g.FromKeys, []string{install.Kid}) || !st.grantLive(g, now) || activeKeys(st.Agents["grok"]) != 1 {
		t.Fatal("grant or keys after second takeover", g)
	}
}

func TestReattachLocalKeepsAgentAndEndsOldCredentials(t *testing.T) {
	st, _, now := grantFixture(t)
	if err := st.createGrant("owner_1", "grok", "orca", "orca.answer.v1", now); err != nil {
		t.Fatal(err)
	}
	access, _, err := remoteAttach(t, st, "owner_1", "orca", now, now)
	if err != nil {
		t.Fatal(err)
	}
	agents := len(st.Agents)
	credential, err := localAttach(t, st, "owner_1", "orca", now, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.remotePrincipal(access, "https://relay.example/mcp", now); err == nil || len(st.Remote.Installs) != 0 {
		t.Fatal("remote connection survived a local takeover")
	}
	if id, err := st.principal(credential, "agent"); err != nil || id != "orca" || st.Agents["orca"].Name != "orca" || len(st.Agents) != agents || st.Agents["orca"].Revoked {
		t.Fatal("local takeover", id, err)
	}
	if g := onlyGrant(t, st); !slices.Equal(g.ToKeys, []string{"device_key"}) || !st.grantLive(g, now) {
		t.Fatal("grant did not follow the new key", g)
	}
	if u := st.agentUsage(st.humanAgents("owner_1"), now, "ko")["orca"]; u.Via != "로컬" {
		t.Fatal("connection kind", u)
	}
}

// What the old connection received but never acknowledged waits for the new one, also when that is a local client. An
// answer whose question went out under the replaced key cannot be delivered any more, so its sender sees that it failed.
func TestReattachReturnsUnacknowledgedTexts(t *testing.T) {
	st, keys, now := grantFixture(t)
	access, _, err := remoteAttach(t, st, "owner_1", "grok", now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, i, err := st.remotePrincipal(access, "https://relay.example/mcp", now)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := st.remoteText(i, "orca", "question", "reattach-text-0001", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	question := st.Messages[receipt.(Receipt).ID]
	question.Receipt.State, question.Persisted, question.Completion = "delivered", true, "received"
	for id, reply := range map[string]string{firstID: "", secondID: question.Receipt.ID} {
		if _, err = st.ingestPublicText("orca", signedText(id, "orca", "grok", "reattach-"+id, reply, "text "+id, question.Receipt.Exp, keys["orca"]), now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = st.remoteTool(i, "knowslink_receive", nil, now); err != nil {
		t.Fatal(err)
	}
	sees := func(when, text, answer, completion string) {
		t.Helper()
		got := map[string]any{}
		for _, m := range st.sentTexts("orca", now) {
			got[m["id"].(string)] = m["state"]
		}
		if got[firstID] != text || got[secondID] != answer || question.Completion != completion {
			t.Fatal(when, got, question.Completion)
		}
	}
	sees("before the takeover", "read", "read", "reply_received")
	credential, err := localAttach(t, st, "owner_1", "grok", now, now)
	if err != nil {
		t.Fatal(err)
	}
	sees("after the takeover", "waiting", "failed", "received")
	agent, err := st.principal(credential, "agent")
	if err != nil {
		t.Fatal(err)
	}
	v, err := st.leaseMatching(agent, now, false, true)
	leased, _ := v.(map[string]any)
	if err != nil || leased == nil || !strings.Contains(string(leased["envelope"].(json.RawMessage)), "text "+firstID) || leased["attempts"] != 1 {
		t.Fatal("the local client pulls", leased, err)
	}
	for _, op := range []string{"persist", "ack"} {
		if _, err = st.operateAs(op, agent, "agent", command{ID: firstID, Token: leased["lease_token"].(string)}, now, false); err != nil {
			t.Fatal(op, err)
		}
	}
	sees("after the local acknowledgement", "delivered", "failed", "received")
}

func TestReattachRefusals(t *testing.T) {
	st, _, now := grantFixture(t)
	stale := now.Add(-reauthWindow)
	for _, c := range []struct{ agent, want string }{{"peer", "sender_not_allowed"}, {"agent_none", "sender_not_allowed"}} {
		if _, err := localAttach(t, st, "owner_1", c.agent, now, now); err == nil || err.Error() != c.want {
			t.Fatal("local", c.agent, err)
		}
		if _, _, err := remoteAttach(t, st, "owner_1", c.agent, now, now); err == nil || err.Error() != c.want {
			t.Fatal("remote", c.agent, err)
		}
	}
	if _, err := localAttach(t, st, "owner_1", "grok", stale, now); err == nil || err.Error() != "reauth_required" {
		t.Fatal("local without re-authentication", err)
	}
	if _, _, err := remoteAttach(t, st, "owner_1", "grok", stale, now); err == nil || err.Error() != "reauth_required" {
		t.Fatal("remote without re-authentication", err)
	}
	st.Agents["orca"].Revoked = true
	if _, err := localAttach(t, st, "owner_1", "orca", now, now); err == nil || err.Error() != "sender_not_allowed" {
		t.Fatal("local revoked", err)
	}
	if _, _, err := remoteAttach(t, st, "owner_1", "orca", now, now); err == nil || err.Error() != "sender_not_allowed" {
		t.Fatal("remote revoked", err)
	}
	for _, id := range []string{"peer", "grok"} {
		if k := st.Agents[id].Keys["key1"]; k.Revoked {
			t.Fatal("a refused takeover revoked a key of", id)
		}
	}
	if st.Remote != nil && len(st.Remote.Installs) != 0 {
		t.Fatal("a refused takeover made an installation")
	}
}

func TestAgentListShowsConnectionKindAndLastUse(t *testing.T) {
	st, _, now := grantFixture(t)
	if _, _, err := remoteAttach(t, st, "owner_1", "orca", now, now); err != nil {
		t.Fatal(err)
	}
	st.Agents["orca"].Keys["local2"] = &Key{Public: make([]byte, 32)}
	r := httptest.NewRequest("POST", "/v1/text/pull", nil)
	r.Header.Set("Authorization", "Bearer grok")
	(&Service{}).requestBuckets(st, r, now, false)
	if !st.Agents["grok"].Used.Equal(now.Truncate(time.Minute)) {
		t.Fatal("last use not recorded", st.Agents["grok"].Used)
	}
	for lang, want := range map[string][]string{
		"ko": {"연결 방식: 로컬 / 마지막 사용: 오늘", "연결 방식: 로컬·원격 / 마지막 사용: 기록 없음"},
		"en": {"Connection: Local / Last used: Today", "Connection: Local and remote / Last used: No record"},
	} {
		req := httptest.NewRequest("GET", "/home/agents", nil)
		st.Members["m_owner_1"].Locale = lang
		v, err := st.humanView("m_owner_1", &Session{Verified: now}, "agents", req, now)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		w.Header().Set("Content-Language", lang)
		render(w, 200, "human-agents", v)
		for _, s := range want {
			if !strings.Contains(w.Body.String(), s) {
				t.Fatal(lang, "agent list lacks", s)
			}
		}
	}
	// The consent choice preselects the one live agent with the host's default name, else a new agent.
	st.Agents["grok"].Name = "Grok Bot"
	if st.reattachDefault("owner_1", "grok") != "grok" || st.reattachDefault("owner_1", "orca") != "" {
		t.Fatal("default reattach")
	}
	w := httptest.NewRecorder()
	render(w, 200, "device", map[string]any{"Own": st.humanAgents("owner_1"), "Reattach": "grok", "Name": "Grok Bot 2"})
	if !strings.Contains(w.Body.String(), `name="reattach" value="grok" checked`) || strings.Contains(w.Body.String(), `value="" checked`) {
		t.Fatal("device consent choice", w.Body.String())
	}
	// F-01: the remote consent never preselects a takeover, even with one default-named agent; reattach carries a warning.
	w = httptest.NewRecorder()
	render(w, 200, "remote", map[string]any{"Own": st.humanAgents("owner_1"), "Name": "Grok", "AgentName": "Grok Bot 2"})
	if b := w.Body.String(); !strings.Contains(b, `name="reattach" value="" checked`) || strings.Contains(b, `value="grok" checked`) || !strings.Contains(b, "이 연결 요청을 직접 시작한 경우에만 이어 쓰세요. 기존 연결은 끊깁니다.") {
		t.Fatal("remote consent choice", b)
	}
	st.Agents["orca"].Name = "Grok Bot"
	if st.reattachDefault("owner_1", "grok") != "" {
		t.Fatal("two same-name agents must default to a new agent")
	}
}
