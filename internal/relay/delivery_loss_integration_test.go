//go:build integration

// Ways a text could be lost without its sender knowing, on real Postgres, Redis and HTTP: a takeover before the
// acknowledgement, a save that fails, two relays saving at once, and one text that cannot be verified.
package relay

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// takeOver moves agent to a new connection as the owner's approved consent does, and returns its access token.
func (f *memoryFixture) takeOver(owner, agent string) (token string) {
	f.t.Helper()
	f.s.mutateState(f.t, func(st *State) {
		var err error
		if token, _, err = remoteAttach(f.t, st, owner, agent, time.Now().UTC(), time.Now().UTC()); err != nil {
			f.t.Fatal("takeover", err)
		}
	})
	return token
}

// TestTakeoverKeepsUnacknowledgedTexts: a text the old connection received but never acknowledged reaches the connection
// that takes its agent over, and only that one; what was acknowledged or answered stays done.
func TestTakeoverKeepsUnacknowledgedTexts(t *testing.T) {
	f := newFileFixture(t)
	send := func(n int, body string) string {
		t.Helper()
		receipt, reason := f.text(f.a, f.agentB, fmt.Sprintf("takeover-key-%03d", n), body, "")
		if reason != "" {
			t.Fatal("send", reason)
		}
		return receipt["id"].(string)
	}
	acked, answered, open := send(1, "acknowledged"), send(2, "answered"), send(3, "never acknowledged 🙂")
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 3 {
		t.Fatal("first connection", got)
	}
	f.named(f.b, "knowslink_ack", `{"id":"`+acked+`"}`)
	if _, reason := f.text(f.b, f.agentA, "takeover-reply-01", "the answer", answered); reason != "" {
		t.Fatal("reply", reason)
	}
	late := send(4, "not received yet")

	next := f.takeOver(f.owner, f.agentB)
	want := map[string]string{acked: "read", answered: "read", open: "waiting", late: "waiting"}
	if got := f.sentStates(f.a); string(mustJSON(got)) != string(mustJSON(want)) {
		t.Fatal("the sender sees", got, "want", want)
	}
	f.post(f.b, receiveCall).plain(t, 401, `{"error":"invalid_token"}`)
	got := received(t, f.post(next, receiveCall))
	if len(got) != 2 || got[open] != "never acknowledged 🙂" || got[late] != "not received yet" {
		t.Fatal("the new connection receives", got)
	}
	f.post(f.b, receiveCall).plain(t, 401, `{"error":"invalid_token"}`)
	want[open], want[late] = "read", "read"
	if got := f.sentStates(f.a); string(mustJSON(got)) != string(mustJSON(want)) {
		t.Fatal("after the receive the sender sees", got)
	}
	// It is an ordinary text again: it can be answered once and ends with its acknowledgement.
	if _, reason := f.text(next, f.agentA, "takeover-reply-02", "answered by the new app", open); reason != "" {
		t.Fatal("reply from the new connection", reason)
	}
	for _, id := range []string{open, late} {
		f.named(next, "knowslink_ack", `{"id":"`+id+`"}`)
	}
	if got := received(t, f.post(next, receiveCall)); len(got) != 0 {
		t.Fatal("received twice", got)
	}
}

// TestTakeoverNobodyFinishes: the consent ends the old connection even when the new app never comes for its token, so the
// text must read as expired to its sender, never as read.
func TestTakeoverNobodyFinishes(t *testing.T) {
	f := newFileFixture(t)
	receipt, reason := f.text(f.a, f.agentB, "takeover-lost-001", "nobody comes", "")
	if reason != "" {
		t.Fatal("send", reason)
	}
	id := receipt["id"].(string)
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 1 {
		t.Fatal("first connection", got)
	}
	f.takeOver(f.owner, f.agentB)
	f.s.mutateState(t, func(st *State) { st.Messages[id].Receipt.Exp = f.now() })
	if got := f.sentStates(f.a); got[id] != "expired" {
		t.Fatal("the sender sees", got)
	}
}

// refuseSaves makes Postgres refuse event (such as "INSERT ON memories") when the condition holds: at the statement, or
// only at COMMIT when late.
func (f *memoryFixture) refuseSaves(event, when string, late bool) (stop func()) {
	f.t.Helper()
	exec := func(sql string) {
		f.t.Helper()
		if _, err := f.s.Pool.Exec(context.Background(), sql); err != nil {
			f.t.Fatal(err)
		}
	}
	exec(`CREATE OR REPLACE FUNCTION refuse_save() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`)
	kind := "TRIGGER refuse_save BEFORE " + event
	if late {
		kind = "CONSTRAINT TRIGGER refuse_save AFTER " + event + " DEFERRABLE INITIALLY DEFERRED"
	}
	exec("CREATE " + kind + " FOR EACH ROW WHEN (" + when + ") EXECUTE FUNCTION refuse_save()")
	stop = sync.OnceFunc(func() { exec("DROP FUNCTION refuse_save() CASCADE") })
	f.t.Cleanup(stop)
	return stop
}

// TestFailedSaveIsNeverSent: a send whose save fails says so and delivers nothing, and the same key then sends it once.
func TestFailedSaveIsNeverSent(t *testing.T) {
	f := newFileFixture(t)
	for i, late := range []bool{false, true} {
		key, body := fmt.Sprintf("failed-save-key-%d", i), fmt.Sprintf("saved the second time %d", i)
		// Only a commit that stores or drops message records changes this name, so the token check before it still commits.
		stop := f.refuseSaves("UPDATE ON relay_state", "NEW.state->>'Ephemeral' IS DISTINCT FROM OLD.state->>'Ephemeral'", late)
		receipt, reason := f.text(f.a, f.agentB, key, body, "")
		stop()
		if receipt != nil || reason != "unavailable" {
			t.Fatal("a failed save answers", receipt, reason, "at commit", late)
		}
		if got := received(t, f.post(f.b, receiveCall)); len(got) != 0 {
			t.Fatal("a text whose save failed arrived", got)
		}
		if got := f.sentStates(f.a); len(got) != i {
			t.Fatal("a text whose save failed is listed", got)
		}
		receipt, reason = f.text(f.a, f.agentB, key, body, "")
		if reason != "" {
			t.Fatal("sending again", reason)
		}
		id := receipt["id"].(string)
		if got := received(t, f.post(f.b, receiveCall)); len(got) != 1 || got[id] != body {
			t.Fatal("after sending again", got)
		}
		f.named(f.b, "knowslink_ack", `{"id":"`+id+`"}`)
	}
}

// TestTwoRelaysKeepEachOthersTexts: texts saved through two relays at the same moment all stay.
func TestTwoRelaysKeepEachOthersTexts(t *testing.T) {
	f := newFileFixture(t)
	second := httptest.NewServer(secondRelay(t, f.s).Handler())
	defer second.Close()
	type sent struct{ id, body, problem string }
	got, start := make(chan sent, raceMessages), make(chan struct{})
	var wg sync.WaitGroup
	for n := range raceMessages {
		wg.Go(func() {
			<-start
			body := fmt.Sprintf("text %02d through relay %d", n, n%2)
			call := string(mustJSON(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "knowslink_send", "arguments": map[string]string{"to": f.agentB, "text": body, "idempotency_key": fmt.Sprintf("two-relays-key-%02d", n)}}}))
			r := f.do("POST", []string{f.mcp, second.URL + "/mcp"}[n%2], f.a, call)
			result, _ := r.body["result"].(map[string]any)
			value, _ := result["structuredContent"].(map[string]any)
			receipt, _ := value["receipt"].(map[string]any)
			id, _ := receipt["id"].(string)
			if id == "" {
				got <- sent{problem: r.raw}
				return
			}
			got <- sent{id: id, body: body}
		})
	}
	close(start)
	wg.Wait()
	close(got)
	want := map[string]string{}
	for v := range got {
		if v.problem != "" {
			t.Fatal("send", v.problem)
		}
		want[v.id] = v.body
	}
	if len(want) != raceMessages {
		t.Fatal("two texts share an ID", len(want))
	}
	if arrived := received(t, f.post(f.b, receiveCall)); string(mustJSON(arrived)) != string(mustJSON(want)) {
		t.Fatalf("%d of %d texts arrived: %v", len(arrived), len(want), arrived)
	}
}

// TestUnverifiableTextBlocksNoOther: a stored text whose signature no longer verifies is shown to nobody and reads as
// failed to its sender, and the texts sent after it arrive in the same receive.
func TestUnverifiableTextBlocksNoOther(t *testing.T) {
	f := newFileFixture(t)
	ids := []string{}
	for n, body := range []string{"broken", "second", "third"} {
		receipt, reason := f.text(f.a, f.agentB, fmt.Sprintf("unverifiable-key-%d", n), body, "")
		if reason != "" {
			t.Fatal("send", reason)
		}
		ids = append(ids, receipt["id"].(string))
	}
	f.s.mutateState(t, func(st *State) {
		e, err := parsePublicText(st.Messages[ids[0]].Envelope)
		if err != nil {
			t.Fatal(err)
		}
		e.Text = "changed after signing"
		st.Messages[ids[0]].Envelope = mustJSON(e)
	})
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 2 || got[ids[1]] != "second" || got[ids[2]] != "third" {
		t.Fatal("received", got)
	}
	if got := f.sentStates(f.a); got[ids[0]] != "failed" || got[ids[1]] != "read" || got[ids[2]] != "read" {
		t.Fatal("the sender sees", got)
	}
}

// emptyRedis is a Redis that restarted: production keeps nothing on disk (compose.yaml: --save "", --appendonly no).
func emptyRedis(t *testing.T) {
	t.Helper()
	if err := testRedis().FlushDB(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
}

// TestReadTextComesOnceAcrossRedisRestart: after Redis alone restarts empty, repeating a send whose text was already
// received answers with that text's receipt instead of delivering it a second time, and nothing else is lost.
func TestReadTextComesOnceAcrossRedisRestart(t *testing.T) {
	f := newFileFixture(t)
	send := func(token, to, key, body, reply string) string {
		t.Helper()
		receipt, reason := f.text(token, to, key, body, reply)
		if reason != "" {
			t.Fatal("send", reason)
		}
		return receipt["id"].(string)
	}
	read, open := send(f.a, f.agentB, "restart-read-001", "already read", ""), send(f.a, f.agentB, "restart-open-001", "received, not acknowledged", "")
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 2 {
		t.Fatal("before the restart", got)
	}
	f.named(f.b, "knowslink_ack", `{"id":"`+read+`"}`)
	answer := send(f.b, f.agentA, "restart-reply-01", "an answer nobody received yet", read)
	raw := []byte("a file that waits across the restart")
	file := f.sendSmall(f.a, f.agentB, "waits.txt", raw)

	emptyRedis(t)
	if again := send(f.a, f.agentB, "restart-read-001", "already read", ""); again != read {
		t.Fatal("the same key made a second text", again)
	}
	if again := send(f.b, f.agentA, "restart-reply-01", "an answer nobody received yet", read); again != answer {
		t.Fatal("the same key made a second answer", again)
	}
	if got := received(t, f.post(f.a, receiveCall)); len(got) != 1 || got[answer] == "" {
		t.Fatal("the answer after the restart", got)
	}
	got := received(t, f.post(f.b, receiveCall))
	if _, twice := got[read]; twice || got[open] != "received, not acknowledged" {
		t.Fatal("after the restart", got)
	}
	if states := f.sentStates(f.a); states[read] != "read" || states[open] != "read" {
		t.Fatal("the sender sees", states)
	}
	if list := f.waiting(f.b); len(list) != 1 || list[0] != file {
		t.Fatal("waiting files", list)
	}
	f.downloads(file, raw, "after the restart")

	// Even a request that changes nothing puts the records back in Redis, where a relay that never saw them finds them.
	emptyRedis(t)
	f.sentStates(f.a)
	if states := f.restarted().sentStates(f.a); states[read] != "read" {
		t.Fatal("not in Redis again", states)
	}
}

// TestRedisRestartRevivesOnlyWhatLives: what had ended before Redis restarted does not come back with the rest: an
// acknowledged text, one past its hour, one from a friend since disconnected and one from an agent since revoked.
func TestRedisRestartRevivesOnlyWhatLives(t *testing.T) {
	f := newFileFixture(t)
	friend := f.befriend()
	var gone, goneAgent string
	f.s.mutateState(t, func(st *State) {
		_, i, token, _ := remoteFixture(t, st, f.owner, time.Now().UTC())
		gone, goneAgent = token, i.Agent
	})
	send := func(token, key, body string) string {
		t.Helper()
		receipt, reason := f.text(token, f.agentB, key, body, "")
		if reason != "" {
			t.Fatal("send", key, reason)
		}
		return receipt["id"].(string)
	}
	acked := send(f.a, "revive-acked-001", "acknowledged")
	dropped := f.sendSmall(f.a, f.agentB, "acked.txt", []byte("acknowledged"))
	got := received(t, f.post(f.b, receiveCall))
	if len(got) != 2 {
		t.Fatal("before the restart", got)
	}
	for id := range got {
		f.named(f.b, "knowslink_ack", `{"id":"`+id+`"}`)
	}
	f.file(f.b, "ack", `{"id":"`+dropped+`"}`)
	old, live := send(f.a, "revive-old-00001", "an hour old"), send(f.a, "revive-live-0001", "still waiting")
	send(f.other, "revive-friend-01", "from a former friend")
	send(gone, "revive-agent-001", "from a revoked agent")
	kept := f.sendSmall(f.a, f.agentB, "kept.txt", []byte("kept"))
	f.sendSmall(f.other, f.agentB, "friend.txt", []byte("from a former friend"))
	// The commit that ends them is the last before the restart, so its own records still hold their text.
	f.s.mutateState(t, func(st *State) {
		m := st.Messages[old]
		m.Receipt.Accepted = m.Receipt.Accepted.Add(-messageRetention)
		st.Friends[pairID(friend.A, friend.B)].State = "ended"
		a := st.Agents[goneAgent]
		a.Revoked = true
		revokeKeys(a, time.Now())
	})
	emptyRedis(t)
	f.s.mutateState(t, func(st *State) { // the very first use of the revived records
		if st.Messages[old] != nil || st.Messages[live] == nil {
			t.Error("revived before the sweep", st.Messages[old], st.Messages[live])
		}
	})
	got = received(t, f.post(f.b, receiveCall))
	for id, body := range got {
		if id != live && !strings.Contains(body, kept) {
			t.Error("came back", body)
		}
	}
	if len(got) != 2 || got[live] != "still waiting" {
		t.Fatal("received after the restart", got)
	}
	if list := f.waiting(f.b); len(list) != 1 || list[0] != kept {
		t.Fatal("files after the restart", list, "want", kept)
	}
	if states := f.sentStates(f.a); states[acked] != "read" || states[live] != "read" || states[old] != "" {
		t.Fatal("the sender sees", states)
	}
	f.post(gone, receiveCall).plain(t, 401, `{"error":"invalid_token"}`)
}

// TestRedisRestartNeverRevivesAnOlderState: a relay whose memory is behind another's commit does not put its older
// records over the newer ones: neither while Redis has them, nor once Redis is empty.
func TestRedisRestartNeverRevivesAnOlderState(t *testing.T) {
	f := newFileFixture(t)
	receipt, reason := f.text(f.a, f.agentB, "older-state-0001", "read through the other relay", "")
	if reason != "" {
		t.Fatal("send", reason)
	}
	id, next := receipt["id"].(string), f.restarted()
	if got := received(t, next.post(f.b, receiveCall)); len(got) != 1 {
		t.Fatal("the other relay", got)
	}
	next.named(f.b, "knowslink_ack", `{"id":"`+id+`"}`)
	receipt, reason = next.text(f.a, f.agentB, "newer-state-0001", "sent through the other relay", "")
	if reason != "" {
		t.Fatal("send", reason)
	}
	older := f.s.live.Load()
	if m := older.st.Messages[id]; m == nil || m.Receipt.State != "queued" {
		t.Fatal("this relay's memory is not behind", m)
	}
	if got := f.sentStates(f.a); len(got) != 2 || got[id] != "read" || got[receipt["id"].(string)] != "waiting" {
		t.Fatal("with Redis", got)
	}
	f.s.live.Store(older) // behind again, when Redis comes back empty
	emptyRedis(t)
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 0 {
		t.Fatal("an older state came back", got)
	}
	if got := f.sentStates(f.a); len(got) != 0 {
		t.Fatal("an older state is reported", got)
	}
}
