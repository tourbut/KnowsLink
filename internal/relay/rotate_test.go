// SAR-REMOTE-ROTATE-001: a local key rotation ends only local keys; the remote connection and the agent stay.
package relay

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// rotateKey completes one approved rotate connection for agent with private and returns its credential.
func rotateKey(t *testing.T, st *State, agent, kid string, private ed25519.PrivateKey, now time.Time) string {
	t.Helper()
	token, err := st.beginConnection("owner_1", agent, supportedClient, "rotate", now)
	if err != nil {
		t.Fatal(err)
	}
	c := *st.Connections[hashToken(token)]
	c.Kid, c.Public = kid, base64.RawURLEncoding.EncodeToString(private.Public().(ed25519.PublicKey))
	proof := base64.RawURLEncoding.EncodeToString(ed25519.Sign(private, connectionBytes(token, &c)))
	if _, err := st.prepareConnection(token, supportedClient, kid, c.Public, proof, now); err != nil {
		t.Fatal(err)
	}
	st.Connections[hashToken(token)].State = "approved"
	v, err := st.completeConnection(token, supportedClient, proof, now)
	if err != nil {
		t.Fatal(err)
	}
	return v.(map[string]string)["credential"]
}

func TestRotateKeepsRemoteConnectionAndAgent(t *testing.T) {
	st, _, now := grantFixture(t)
	const resource = "https://relay.example/mcp"
	access, refresh, err := remoteAttach(t, st, "owner_1", "", now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, install, _ := st.remotePrincipal(access, resource, now)
	agent := install.Agent
	st.remote().Routines[agent] = &routineWake{URL: "https://api2.cursor.sh/automations/webhook/x"}
	// Remote only: rotate adds the first local key and leaves the remote key alone.
	_, local, _ := ed25519.GenerateKey(rand.Reader)
	old := rotateKey(t, st, agent, "key1", local, now)
	if activeKeys(st.Agents[agent]) != 2 {
		t.Fatal("remote-only rotate", st.Agents[agent].Keys)
	}
	if err := st.createGrant("owner_1", agent, "orca", "orca.answer.v1", now); err != nil {
		t.Fatal(err)
	}
	// Remote and local: rotate ends the old local key only.
	_, fresh, _ := ed25519.GenerateKey(rand.Reader)
	credential := rotateKey(t, st, agent, "key2", fresh, now)
	for _, at := range []time.Time{now, now.Add(time.Minute)} {
		st.sweep(at)
	}
	if a := st.Agents[agent]; a == nil || a.Revoked || st.Remote.Routines[agent] == nil {
		t.Fatal("rotate ended the agent or its routine", a)
	}
	if _, i, err := st.remotePrincipal(access, resource, now); err != nil || i.Agent != agent {
		t.Fatal("access token ended", err)
	}
	if _, err := st.exchangeRemote(url.Values{"grant_type": {"refresh_token"}, "client_id": {"client"}, "refresh_token": {refresh}, "resource": {resource}}, resource, now); err != nil {
		t.Fatal("refresh token ended", err)
	}
	if _, err := st.principal(old, "agent"); err == nil {
		t.Fatal("old local credential still accepted")
	}
	if id, err := st.principal(credential, "agent"); err != nil || id != agent {
		t.Fatal("new local credential", id, err)
	}
	if _, err := st.ingestPublicText(agent, kindText(t, 1, agent, "orca", "orca.answer.v1", answerBody, now, local), now); err == nil || err.Error() != "invalid_auth" {
		t.Fatal("old local key signature still accepted", err)
	}
	if g := onlyGrant(t, st); !slices.Equal(g.FromKeys, []string{install.Kid, "key2"}) || !st.grantLive(g, now) {
		t.Fatal("grant after rotate", g)
	}
	// Local only: every old key ends and the grant follows the new key.
	_, orca, _ := ed25519.GenerateKey(rand.Reader)
	rotateKey(t, st, "orca", "key2", orca, now)
	if g := onlyGrant(t, st); activeKeys(st.Agents["orca"]) != 1 || !slices.Equal(g.ToKeys, []string{"key2"}) || !st.grantLive(g, now) {
		t.Fatal("local-only rotate", g)
	}
}

// oldInstallKey gives installation i the key ID a relay from before rotateInstalls wrote.
func oldInstallKey(st *State, i *remoteInstall) {
	a, old := st.Agents[i.Agent], "remote_"+strings.TrimPrefix(i.Kid, remoteKid)
	a.Keys[old] = a.Keys[i.Kid]
	delete(a.Keys, i.Kid)
	i.Kid = old
}

// SAR-REMOTE-KEY-ROTATE-001: the old key ends, while tokens, the grant, a file and messages under way go on.
func TestRotateInstallsEndsOldKeyOnly(t *testing.T) {
	st, _, now := grantFixture(t)
	const resource = "https://relay.example/mcp"
	access, refresh, err := remoteAttach(t, st, "owner_1", "", now, now)
	if err != nil {
		t.Fatal(err)
	}
	id, i, _ := st.remotePrincipal(access, resource, now)
	oldInstallKey(st, i)
	old, stolen := i.Kid, ed25519.PrivateKey(slices.Clone(i.Private))
	exchange := func(token string) (any, error) {
		return st.exchangeRemote(url.Values{"grant_type": {"refresh_token"}, "client_id": {"client"}, "refresh_token": {token}, "resource": {resource}}, resource, now)
	}
	send := func(to, key, kind, text string) Receipt {
		t.Helper()
		v, err := st.remoteText(i, to, text, key, "", kind, now)
		if err != nil {
			t.Fatal(key, err)
		}
		return v.(Receipt)
	}
	verified := func(m *Message, from string) bool {
		e, err := parsePublicText(m.Envelope)
		if err != nil || m.Kid != e.Sig.Kid || st.Agents[from].Keys[m.Kid].Revoked {
			return false
		}
		sig, _ := base64.RawURLEncoding.DecodeString(e.Sig.Value)
		return ed25519.Verify(st.Agents[from].Keys[m.Kid].Public, e.signingBytes(), sig)
	}
	if err := st.createGrant("owner_1", i.Agent, "orca", "orca.answer.v1", now); err != nil {
		t.Fatal(err)
	}
	if err := st.createGrant("owner_1", "orca", i.Agent, "orca.task.v1", now); err != nil {
		t.Fatal(err)
	}
	st.remote().Routines[i.Agent] = &routineWake{URL: "https://api2.cursor.sh/automations/webhook/x"}
	read := send("orca", "rotate-read-key-01", "", "read before")
	if leased, err := st.leaseMatching("orca", now, false, true); err != nil {
		t.Fatal(err)
	} else {
		c := command{ID: read.ID, Token: leased.(map[string]any)["lease_token"].(string)}
		for _, op := range []string{"persist", "ack"} {
			if _, err := st.operateAs(op, "orca", "agent", c, now, false); err != nil {
				t.Fatal(op, err)
			}
		}
	}
	self, form := send("orca", "rotate-self-key-01", "", "waiting"), send("orca", "rotate-form-key-01", "orca.answer.v1", answerBody)
	friend := send("peer", "rotate-peer-key-01", "", "to a friend")
	f := &File{ID: remoteUUID(now), From: i.Agent, To: "orca", Kid: old, Exp: now.Add(time.Hour), Ready: true}
	if err := st.admitFile(f); err != nil {
		t.Fatal(err)
	}
	st.Files = map[string]*File{f.ID: f}

	st.rotateInstalls(now)
	if i.Kid != old {
		t.Fatal("replaced without a seal key")
	}
	// A sealed key that does not open waits.
	private := i.Private
	i.Private, st.Sealer = installKey(testSealer(t, 2).Seal(string(private), id)), testSealer(t, 1)
	if st.rotateInstalls(now); i.Kid != old {
		t.Fatal("replaced a key that does not open")
	}
	i.Private = private
	st.rotateInstalls(now)
	kid := i.Kid
	if !strings.HasPrefix(kid, remoteKid) || !i.Private.sealed() || !st.Agents[i.Agent].Keys[old].Revoked || activeKeys(st.Agents[i.Agent]) != 1 {
		t.Fatal("not replaced", kid, st.Agents[i.Agent].Keys)
	}
	st = restart(t, st)
	st.Sealer = testSealer(t, 1)
	st.rotateInstalls(now)
	st.sweep(now)
	if i = st.Remote.Installs[id]; i == nil || i.Kid != kid || len(st.Agents[i.Agent].Keys) != 2 {
		t.Fatal("replaced twice", i)
	}

	// What was under way goes on under the new key.
	for _, r := range []Receipt{self, form, friend} {
		if m := st.Messages[r.ID]; m.Receipt.State != "queued" || !verified(m, i.Agent) || m.Receipt.Digest != r.Digest {
			t.Fatal("message under way", m.Receipt.State)
		}
	}
	if m := st.Messages[read.ID]; m.Receipt.State != "delivered" || !st.current(m) {
		t.Fatal("received message", m.Receipt.State)
	}
	if again := send("orca", "rotate-self-key-01", "", "waiting"); again.ID != self.ID {
		t.Fatal("a resend made a second message")
	}
	if len(st.Grants) != 2 || st.Remote.Routines[i.Agent] == nil || st.Files[f.ID] == nil {
		t.Fatal("grants, routine or file ended", len(st.Grants), st.Files)
	}
	send("orca", "rotate-form-key-02", "orca.answer.v1", answerBody)
	if _, p, err := st.remotePrincipal(access, resource, now); err != nil || p.Agent != i.Agent {
		t.Fatal("access token ended", err)
	}

	// The old private key neither signs nor makes a refresh token, and a made-up one does not end the family.
	e := &PublicText{V: "knowslink.text.v1", ID: remoteUUID(now), From: i.Agent, To: "orca", Text: "forged", Exp: now.Add(time.Minute).Format("2006-01-02T15:04:05Z"), Key: "rotate-forged-key-01"}
	for _, as := range []string{old, kid} {
		e.sign(as, stolen)
		if _, err := st.ingestPublicText(i.Agent, e, now); err == nil || err.Error() != map[string]string{old: "invalid_auth", kid: "invalid_signature"}[as] {
			t.Fatal("old private key signed as", as, err)
		}
	}
	if v, err := exchange(remoteRefreshToken(id, "client", resource, randomToken(), stolen)); v != nil || err == nil || st.Remote.Installs[id] == nil {
		t.Fatal("refresh token from the old private key", v, err)
	}

	// The token the host holds refreshes once, and its replay still ends the family.
	v, err := exchange(refresh)
	if err != nil {
		t.Fatal("sign in again", err)
	}
	if v, err = exchange(v.(map[string]any)["refresh_token"].(string)); err != nil {
		t.Fatal(err)
	}
	if refused, err := exchange(refresh); err != nil || refused != (remoteGrantRefusal{}) || st.Remote.Installs[id] != nil {
		t.Fatal("replay kept the family", refused, err)
	}
}

// A dead grant stays dead, and an installation that ended gets no new key.
func TestRotateInstallsRevivesNothing(t *testing.T) {
	st, _, now := grantFixture(t)
	st.Sealer = testSealer(t, 1)
	access, _, err := remoteAttach(t, st, "owner_1", "", now, now)
	if err != nil {
		t.Fatal(err)
	}
	id, i, _ := st.remotePrincipal(access, "https://relay.example/mcp", now)
	oldInstallKey(st, i)
	if err := st.createGrant("owner_1", i.Agent, "orca", "orca.answer.v1", now); err != nil {
		t.Fatal(err)
	}
	st.Agents["orca"].Keys["key1"].Revoked = true
	g, state := onlyGrant(t, st), mustJSON(st)
	st.rotateInstalls(now)
	if st.grantLive(g, now) || !strings.HasPrefix(i.Kid, remoteKid) {
		t.Fatal("dead grant revived")
	}
	ended := newState()
	if err := json.Unmarshal(state, ended); err != nil {
		t.Fatal(err)
	}
	ended.Sealer = st.Sealer
	ended.Remote.Installs[id].Exp = now
	if ended.rotateInstalls(now); len(ended.Agents[i.Agent].Keys) != 1 {
		t.Fatal("ended installation got a key")
	}
}
