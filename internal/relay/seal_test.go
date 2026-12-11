// SAR-EVENTS-SECRET-001: stored secrets round-trip only under the same key and record, and Events stay metadata-only.
package relay

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func testSealer(t *testing.T, fill byte) *Sealer {
	t.Helper()
	s, err := NewSealer(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{fill}, 32)))
	if err != nil || s == nil {
		t.Fatal("sealer", err)
	}
	return s
}

func TestSealerRoundTripAndRefusals(t *testing.T) {
	if s, err := NewSealer(""); s != nil || err != nil {
		t.Fatal("absent key must turn the feature off, not fail startup")
	}
	for _, bad := range []string{"not base64!", base64.StdEncoding.EncodeToString(make([]byte, 16))} {
		if _, err := NewSealer(bad); err == nil || strings.Contains(err.Error(), bad) {
			t.Fatal("malformed key accepted or echoed", bad)
		}
	}
	s, other := testSealer(t, 1), testSealer(t, 2)
	secret := "whsec_" + base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	sealed := s.Seal(secret, "sub_a")
	if !strings.HasPrefix(sealed, sealPrefix) || strings.Contains(sealed, secret) || sealed == s.Seal(secret, "sub_a") {
		t.Fatal("sealed form leaks plaintext or reuses a nonce")
	}
	if got, err := s.Open(sealed, "sub_a"); err != nil || got != secret {
		t.Fatal("round trip", err)
	}
	tampered := sealed[:len(sealed)-2] + "AA"
	var none *Sealer
	for name, open := range map[string]func() (string, error){
		"other record": func() (string, error) { return s.Open(sealed, "sub_b") },
		"other key":    func() (string, error) { return other.Open(sealed, "sub_a") },
		"tampered":     func() (string, error) { return s.Open(tampered, "sub_a") },
		"no key":       func() (string, error) { return none.Open(sealed, "sub_a") },
		"plain text":   func() (string, error) { return s.Open(secret, "sub_a") },
	} {
		if got, err := open(); err == nil || got != "" {
			t.Fatal("opened under", name)
		}
	}
}

func TestRemoteSecretMigrationReadsPlainTextUntilResealed(t *testing.T) {
	s := &Service{Sealer: testSealer(t, 1)}
	legacy := "whsec_" + base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32))
	// A pre-sealing record still signs and matches its refresh; the refresh then writes Sealer.Seal.
	if got, err := s.remoteStoredSecret(legacy, "sub_a"); err != nil || got != legacy || !s.remoteSecretIs(legacy, "sub_a", legacy) {
		t.Fatal("legacy plain-text read fallback", err)
	}
	sealed := s.Sealer.Seal(legacy, "sub_a")
	if !s.remoteSecretIs(sealed, "sub_a", legacy) || s.remoteSecretIs(sealed, "sub_b", legacy) || s.remoteSecretIs(sealed, "sub_a", legacy+"x") {
		t.Fatal("sealed comparison")
	}
	// Losing the key keeps legacy records readable but never opens sealed ones; delivery then drops the subscription.
	lost := &Service{}
	if _, err := lost.remoteStoredSecret(sealed, "sub_a"); err == nil || lost.remoteSecretIs("", "sub_a", "") {
		t.Fatal("sealed secret opened without key")
	}
}

func TestRemoteSubscribeRefusedWithoutSealKey(t *testing.T) {
	s := &Service{}
	params := `{"name":"knowslink.text.arrived","arguments":{},"delivery":{"mode":"webhook","url":"https://callback.example/e","secret":"whsec_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}}`
	// Refused before any transaction, so a nil Pool proves no state (and no plain-text secret) is written.
	v, err := s.remoteSubscription(httptest.NewRequest("POST", "/mcp", nil), "install", remoteRequest{ID: json.RawMessage(`1`), Method: "events/subscribe", Params: json.RawMessage(params)}, false)
	if v != nil || err == nil || err.Error() != "events_webhook_unavailable" {
		t.Fatal("subscribe without seal key", v, err)
	}
}

func TestRemoteEventsDualShapeAndMetadataOnlyBody(t *testing.T) {
	// Dots regression: an undeclared client keeps the OpenAI webhook-only definition and webhook-id = eventId.
	if d := remoteEventDefinition(false, true, false)["delivery"].([]string); !slices.Equal(d, []string{"webhook"}) {
		t.Fatal("legacy delivery list changed", d)
	}
	if d := remoteEventDefinition(true, true, false)["delivery"].([]string); !slices.Equal(d, []string{"webhook", "poll"}) {
		t.Fatal("beta delivery list", d)
	}
	if d := remoteEventDefinition(true, false, false)["delivery"].([]string); !slices.Equal(d, []string{"poll"}) {
		t.Fatal("beta without seal key must not offer webhook", d)
	}
	// Push is listed only where events/stream is served (the Rust /mcp), and never to an undeclared client.
	if d := remoteEventDefinition(true, true, true)["delivery"].([]string); !slices.Equal(d, []string{"webhook", "poll", "push"}) {
		t.Fatal("beta push delivery list", d)
	}
	if d := remoteEventDefinition(false, true, true)["delivery"].([]string); !slices.Equal(d, []string{"webhook"}) {
		t.Fatal("undeclared client learned push", d)
	}
	sub := remoteSubscription{EventID: "evt_1", Message: "msg_1", EventAt: time.Unix(0, 0)}
	if remoteHookID(sub) != "evt_1" {
		t.Fatal("OpenAI webhook-id must equal eventId")
	}
	sub.Beta = true
	if remoteHookID(sub) != "msg_1" {
		t.Fatal("Beta webhook-id derived from eventId")
	}
	modern := `{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/events":{}}}}}`
	if !remoteDeclaresEvents(json.RawMessage(modern)) || remoteDeclaresEvents(json.RawMessage(`{"_meta":{"io.modelcontextprotocol/clientCapabilities":{}}}`)) {
		t.Fatal("per-request Events declaration")
	}
	var body map[string]any
	if err := json.Unmarshal(remoteEventBody(sub), &body); err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for k := range body {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	data, _ := json.Marshal(body["data"])
	if !slices.Equal(keys, []string{"cursor", "data", "eventId", "name", "timestamp"}) || string(data) != `{"arrival":true}` {
		t.Fatal("event body carries more than arrival metadata", keys, string(data))
	}
}

func TestRemotePollIsStatelessAndMetadataOnly(t *testing.T) {
	st, keys, now := textFixture()
	id, install, _, _ := remoteFixture(t, st, "agent_b", now)
	st.Pairs[pairID("agent_a", install.Agent)] = &Pair{A: "agent_a", B: install.Agent, State: "active", Generation: 1}
	poll := func(params string) map[string]any {
		t.Helper()
		v, err := st.remotePoll(id, install, json.RawMessage(params), now)
		if err != nil {
			t.Fatal(err)
		}
		return v.(map[string]any)
	}
	start := poll(`{"name":"knowslink.text.arrived","arguments":{},"cursor":null}`)
	cursor := start["cursor"].(string)
	if len(start["events"].([]any)) != 0 || poll(`{"name":"knowslink.text.arrived"}`)["cursor"] != cursor {
		t.Fatal("null or absent cursor must start from now with no events")
	}
	text := signedText(firstID, "agent_a", install.Agent, "remote-poll-key-01", "", "secret body never polled", now.Add(180*time.Second), keys["agent_a"])
	if _, err := st.ingestPublicText("agent_a", text, now); err != nil {
		t.Fatal(err)
	}
	got := poll(`{"name":"knowslink.text.arrived","cursor":"` + cursor + `","maxEvents":10}`)
	events := got["events"].([]any)
	raw, _ := json.Marshal(got)
	if len(events) != 1 || got["cursor"] == cursor || strings.Contains(string(raw), "secret body") || strings.Contains(string(raw), "agent_a") || strings.Contains(string(raw), firstID) {
		t.Fatal("poll arrival", string(raw))
	}
	if len(poll(`{"name":"knowslink.text.arrived","cursor":"` + got["cursor"].(string) + `"}`)["events"].([]any)) != 0 {
		t.Fatal("same waiting set repeated an event")
	}
	for _, bad := range []string{`{"name":"other"}`, `{"name":"knowslink.text.arrived","arguments":{"x":1}}`, `{"name":"knowslink.text.arrived","maxEvents":0}`, `{"name":"knowslink.text.arrived","extra":1}`} {
		if _, err := st.remotePoll(id, install, json.RawMessage(bad), now); err == nil {
			t.Fatal("invalid poll accepted", bad)
		}
	}
}

// SAR-MEMORY-001: a numbered key names itself in what it seals, and replacing it never makes an older value unreadable.
func TestRemoteMCPNeedsSealKey(t *testing.T) {
	remote := &GoogleLogin{config: oauth2.Config{RedirectURL: "https://relay.example/auth/google/callback"}}
	if (&Service{Google: remote}).CheckSealKey() == nil {
		t.Fatal("remote MCP starts without a seal key")
	}
	if (&Service{Google: remote, Sealer: testSealer(t, 1)}).CheckSealKey() != nil || (&Service{}).CheckSealKey() != nil {
		t.Fatal("refused a relay with a seal key or without remote MCP")
	}
}

func TestSealerKeyReplacement(t *testing.T) {
	key := func(fill byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{fill}, 32)) }
	open := func(keys string) *Sealer {
		t.Helper()
		s, err := NewSealer(keys)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, bad := range []string{"1:" + key(1) + ",1:" + key(2), key(1) + "," + key(2), "0:" + key(1), "x:" + key(1), ":" + key(1), "1:" + key(1) + ",", "1:short"} {
		if s, err := NewSealer(bad); err == nil || s != nil || strings.Contains(err.Error(), key(1)) {
			t.Fatal("bad key list accepted or echoed", bad)
		}
	}
	legacy, first := open(key(1)), open("1:"+key(2))
	v1, v2 := legacy.Seal("old", "id"), first.Seal("new", "id")
	if legacy.Numbered() || !strings.HasPrefix(v1, "sealed:v1:") || !first.Numbered() || !strings.HasPrefix(v2, "sealed:v2:a256gcm:1:") {
		t.Fatal("sealed forms", v1, v2)
	}
	both := open("2:" + key(3) + ",1:" + key(2) + "," + key(1))
	last := open("2:" + key(3))
	for sealed, plain := range map[string]string{v1: "old", v2: "new"} {
		if got, err := both.Open(sealed, "id"); err != nil || got != plain {
			t.Fatal("older value unreadable during replacement", err)
		}
		moved, changed, err := both.Reseal(sealed, "id")
		if err != nil || !changed || !strings.HasPrefix(moved, "sealed:v2:a256gcm:2:") {
			t.Fatal("reseal", moved, changed, err)
		}
		if _, again, err := both.Reseal(moved, "id"); again || err != nil {
			t.Fatal("resealed twice", err)
		}
		if got, err := last.Open(moved, "id"); err != nil || got != plain {
			t.Fatal("resealed value needs the old key", err)
		}
		if _, err := last.Open(sealed, "id"); err == nil {
			t.Fatal("dropped key still opens")
		}
		if _, err := last.Open(moved, "other"); err == nil {
			t.Fatal("resealed value opens on another record")
		}
		// A value claiming another number never falls back to a key that could open it.
		if _, err := both.Open(strings.Replace(moved, ":2:", ":1:", 1), "id"); err == nil {
			t.Fatal("key number ignored")
		}
	}
}

// SAR-REMOTE-KEY-SEAL-001: a sealed installation key works as a plain one did, only for its own installation, and one that
// does not open refuses its use without ending the installation.
func TestSealedInstallKey(t *testing.T) {
	st, _, now := textFixture()
	id, i, _, form := remoteFixture(t, st, "agent_a", now)
	otherID, _, _, _ := remoteFixture(t, st, "agent_a", now)
	const resource = "https://relay.example/mcp"
	refresh := func(st *State, token string) (any, error) {
		return st.exchangeRemote(url.Values{"grant_type": {"refresh_token"}, "client_id": {"client"}, "refresh_token": {token}, "resource": {resource}}, resource, now)
	}
	plain := []byte(i.Private)
	var before struct{ Private []byte } // how a relay from before sealing reads an installation
	if err := json.Unmarshal(mustJSON(i), &before); err != nil || !bytes.Equal(before.Private, plain) {
		t.Fatal("plain encoding changed", err)
	}
	sealer := testSealer(t, 1)
	seal := func(target, aad string) *State {
		st.Remote.Installs[target].Private = installKey(sealer.Seal(string(plain), aad))
		next := restart(t, st)
		next.Sealer = sealer
		next.sweep(now)
		if next.Remote.Installs[target] == nil || next.Agents[next.Remote.Installs[target].Agent].Revoked {
			t.Fatal("the sweep ended a sealed installation")
		}
		return next
	}
	sealed := seal(id, id)
	raw := mustJSON(sealed.Remote.Installs[id])
	if !bytes.Contains(raw, []byte(`"Private":"sealed:v1:`)) || json.Unmarshal(raw, &before) == nil {
		t.Fatal("sealed encoding must make an older relay refuse the state")
	}
	if key, err := sealed.signingKey(sealed.Remote.Installs[id]); err != nil || !bytes.Equal(key, plain) {
		t.Fatal("sealed key does not open", err)
	}
	locked := restart(t, sealed) // no seal key; the failed calls roll back with their transaction
	if _, err := locked.remoteText(locked.Remote.Installs[id], "agent_b", "x", "sealed-install-key-01", "", "", now); err == nil || statusFor(err) != 503 {
		t.Fatal("send without the key", err)
	}
	if _, err := refresh(locked, form.Get("refresh_token")); err == nil || statusFor(err) != 503 {
		t.Fatal("refresh without the key must ask for a retry", err)
	}
	// A sealed key copied to another installation does not open there.
	copied := seal(otherID, id)
	if _, err := copied.signingKey(copied.Remote.Installs[otherID]); err == nil {
		t.Fatal("a key opened under another installation")
	}
	// Refresh rotates, and replaying the old token still ends the family.
	v, err := refresh(sealed, form.Get("refresh_token"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = refresh(sealed, v.(map[string]any)["refresh_token"].(string)); err != nil {
		t.Fatal(err)
	}
	sealed.Sealer = nil
	if _, err = refresh(sealed, form.Get("refresh_token")); err == nil || statusFor(err) != 503 {
		t.Fatal("replay without the key", err)
	}
	sealed.Sealer = sealer
	if refused, err := refresh(sealed, form.Get("refresh_token")); err != nil || refused != (remoteGrantRefusal{}) || sealed.Remote.Installs[id] != nil {
		t.Fatal("replay kept the family", refused, err)
	}
}
