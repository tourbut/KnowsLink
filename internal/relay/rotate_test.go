// SAR-REMOTE-ROTATE-001: a local key rotation ends only local keys; the remote connection and the agent stay.
package relay

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net/url"
	"slices"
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
