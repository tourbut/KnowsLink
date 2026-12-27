// Where an agent's own texts stand, as knowslink_status shows it to the sender.
package relay

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestRemoteStatusShowsSentState(t *testing.T) {
	st, keys, now := textFixture()
	_, i, _, _ := remoteFixture(t, st, "agent_b", now)
	st.Pairs[pairID("agent_a", i.Agent)] = &Pair{A: "agent_a", B: i.Agent, State: "active", Generation: 1}
	send := func(n int, from, to string, at time.Time) string {
		t.Helper()
		id := fmt.Sprintf("019b0000-0000-7000-8000-%012d", n)
		e := signedText(id, from, to, fmt.Sprintf("sent-state-key-%04d", n), "", "MARKER text", at.Add(180*time.Second), keys[from])
		if _, err := st.ingestPublicText(from, e, at); err != nil {
			t.Fatal(err)
		}
		return id
	}
	// The sender is asked about as an installation of its own; status reads only its agent ID.
	sender := &remoteInstall{Agent: "agent_a"}
	sent := func(at time.Time) []map[string]any {
		t.Helper()
		st.sweep(at)
		v, err := st.remoteTool(sender, "knowslink_status", nil, at)
		if err != nil {
			t.Fatal(err)
		}
		if raw := mustJSON(v); bytes.Contains(raw, []byte("MARKER")) || bytes.Contains(raw, []byte("sent-state-key")) {
			t.Fatal("status holds text or a key", string(raw))
		}
		return v.(map[string]any)["sent"].([]map[string]any)
	}
	is := func(got []map[string]any, want ...string) {
		t.Helper()
		if len(got) != len(want)/2 {
			t.Fatal("entries", got, want)
		}
		for n, m := range got {
			if m["id"] != want[2*n] || m["state"] != want[2*n+1] || m["to"] != i.Agent {
				t.Fatal("entry", n, m, want)
			}
		}
	}
	is(sent(now))
	first := send(1, "agent_a", i.Agent, now)
	is(sent(now), first, "waiting")
	if _, err := st.remoteTool(i, "knowslink_receive", nil, now); err != nil {
		t.Fatal(err)
	}
	is(sent(now), first, "read")

	// A local client's ACK proves storage only; its session report proves reading.
	later := now.Add(time.Minute)
	second := send(2, "agent_a", i.Agent, later)
	st.Messages[second].Receipt.State = "delivered"
	is(sent(later), second, "delivered", first, "read")
	st.Messages[second].SessionSeen = later
	is(sent(later), second, "read", first, "read")

	// Unread past its time: expired, also before a sweep marks it. The record then goes at the retention it always had.
	third := send(3, "agent_a", i.Agent, later)
	exp := st.Messages[third].Receipt.Exp
	if got := st.sentTexts("agent_a", exp)[0]; got["id"] != third || got["state"] != "expired" {
		t.Fatal("before the sweep", got)
	}
	is(sent(exp), third, "expired", second, "read", first, "read")
	is(sent(now.Add(messageRetention)), third, "expired", second, "read")
	is(sent(later.Add(messageRetention)))

	// The owner's own web text in this agent's name is not the agent's.
	st.Messages["web"] = &Message{Conversation: &ConversationCopy{Authorship: "owner"}, Receipt: Receipt{ID: "web", From: "agent_a", To: i.Agent, Intent: publicTextIntent, Accepted: now, Exp: now.Add(time.Hour), State: "queued"}}
	is(st.sentTexts("agent_a", now))

	// Only the sender's own messages, newest first, at most sentLimit.
	if v := st.sentTexts(i.Agent, now); len(v) != 0 {
		t.Fatal("recipient sees another agent's sends", v)
	}
	for n := range sentLimit + 2 {
		id := fmt.Sprintf("019b0000-0000-7000-8000-%012d", 100+n)
		st.Messages[id] = &Message{Receipt: Receipt{ID: id, From: "agent_a", To: i.Agent, Intent: publicTextIntent, Accepted: now.Add(time.Duration(n) * time.Second), Exp: now.Add(time.Hour), State: "failed:revoked"}}
	}
	v := st.sentTexts("agent_a", now)
	if len(v) != sentLimit || v[0]["id"] != fmt.Sprintf("019b0000-0000-7000-8000-%012d", 101+sentLimit) || v[0]["state"] != "failed" {
		t.Fatal("limit and order", len(v), v[0])
	}
}
