//go:build integration

// Delivery at its edges on real Postgres and Redis: a reply at the deadline, competing receivers, a Redis restart.
package relay

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// sleepUntil waits for at on the DB clock, the one that expires records; the test host's clock may differ.
func (f *memoryFixture) sleepUntil(at time.Time) {
	f.t.Helper()
	for now := f.now(); now.Before(at); now = f.now() {
		time.Sleep(at.Sub(now))
	}
}

func (f *memoryFixture) now() (now time.Time) {
	f.t.Helper()
	if err := f.s.Pool.QueryRow(context.Background(), "SELECT clock_timestamp()").Scan(&now); err != nil {
		f.t.Fatal(err)
	}
	return now
}

// text sends body to agent to over /mcp; reply may be "".
func (f *memoryFixture) text(token, to, key, body, reply string) (receipt map[string]any, reason string) {
	f.t.Helper()
	args := map[string]string{"to": to, "text": body, "idempotency_key": key}
	if reply != "" {
		args["reply_to"] = reply
	}
	v, _, reason := f.named(token, "knowslink_send", string(mustJSON(args)))
	receipt, _ = v["receipt"].(map[string]any)
	return receipt, reason
}

// received reads one knowslink_receive answer as text by message ID and refuses a message shown twice in it.
func received(t *testing.T, r mcpReply) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, m := range r.result(t, []string{`"isError":false`})["structuredContent"].(map[string]any)["messages"].([]any) {
		e := m.(map[string]any)
		id := e["id"].(string)
		if _, twice := out[id]; twice {
			t.Fatal("one answer shows a message twice", id)
		}
		out[id] = e["text"].(string)
	}
	return out
}

const receiveCall = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_receive","arguments":{}}}`

func (f *memoryFixture) sentStates(token string) map[string]string {
	f.t.Helper()
	v, _, reason := f.named(token, "knowslink_status", `{}`)
	if reason != "" {
		f.t.Fatal("status", reason)
	}
	out := map[string]string{}
	for _, m := range v["sent"].([]any) {
		e := m.(map[string]any)
		out[e["id"].(string)] = e["state"].(string)
	}
	return out
}

func TestReplyAtTheDeadline(t *testing.T) {
	f := newFileFixture(t)
	// Only a local agent signs its own, shorter deadline, so no stored time has to be changed here.
	public, private, _ := ed25519.GenerateKey(rand.Reader)
	token, local := randomToken(), "agent_local_edge"
	f.s.mutateState(t, func(st *State) {
		st.Agents[local] = &Agent{Owner: f.owner, Keys: map[string]*Key{"key1": {Public: public, Credential: hashToken(token)}}}
	})
	call := func(op string, body any) mcpReply {
		t.Helper()
		r := f.do("POST", f.public+"/v1/text/"+op, token, string(mustJSON(body)))
		if r.status != 200 {
			r.fail(t, op)
		}
		return r
	}
	exp := f.now().Truncate(time.Second).Add(8 * time.Second)
	for i, id := range []string{firstID, secondID} {
		call("send", signedText(id, local, f.agentB, fmt.Sprintf("deadline-key-%04d", i), "", "question", exp, private))
	}
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 2 {
		t.Fatal("questions", got)
	}

	f.sleepUntil(exp.Add(-3 * time.Second))
	receipt, reason := f.text(f.b, local, "deadline-reply-01", "in time", firstID)
	if reason != "" {
		t.Fatal("a reply before the deadline is refused", reason)
	}
	if until, err := time.Parse(time.RFC3339, receipt["exp"].(string)); err != nil || until.After(exp) || !until.After(f.now()) {
		t.Fatal("reply deadline", receipt["exp"], "question deadline", exp, err)
	}
	lease := call("pull", map[string]string{})
	envelope, _ := lease.body["envelope"].(map[string]any)
	if envelope["id"] != receipt["id"] || envelope["text"] != "in time" || envelope["reply_to"] != firstID {
		lease.fail(t, "the reply did not arrive in time")
	}
	for _, op := range []string{"persist", "ack"} {
		call(op, map[string]any{"id": receipt["id"], "token": lease.body["lease_token"]})
	}

	f.sleepUntil(exp)
	late := func(want string) {
		t.Helper()
		if v, reason := f.text(f.b, local, "deadline-reply-02", "too late", secondID); reason != want {
			t.Fatalf("late reply: %v %q, want %q", v, reason, want)
		}
		if r := call("pull", map[string]string{}); strings.TrimSpace(r.raw) != "null" {
			r.fail(t, "a refused reply was delivered")
		}
		f.s.mutateState(t, func(st *State) {
			for _, m := range st.Messages {
				if m.Parent == secondID {
					t.Error("a refused reply is stored", m.Receipt)
				}
			}
		})
	}
	late("expired")
	// Past its hour the question itself is gone, which is how a one-hour text ends; the refusal has another code then.
	f.s.mutateState(t, func(st *State) {
		m := st.Messages[secondID]
		m.Receipt.Accepted = m.Receipt.Accepted.Add(-messageRetention)
	})
	late("sender_not_allowed")
}

// secondRelay is another relay process on the same stores: its own connections and no shared memory.
func secondRelay(t *testing.T, s *Service) *Service {
	rdb := redis.NewClient(testRedis().Options())
	t.Cleanup(func() { _ = rdb.Close() })
	return &Service{Redis: rdb, Pool: messagePool(t), Google: s.Google, Sealer: s.Sealer}
}

const raceMessages = 12 // within one owner's queue share and one agent's requests a minute

func TestConcurrentPullsTakeEachMessageOnce(t *testing.T) {
	f := setup(t, messagePool(t))
	other := *f
	other.s = secondRelay(t, f.s)
	other.handler = other.s.Handler()
	for i := range raceMessages {
		f.send(f.message(remoteUUID(time.Now()), fmt.Sprintf("race-key-%08d", i)), "agent_a", "", 200)
	}
	type taken struct{ relay, id, token, problem string }
	got, start := make(chan taken, 8*raceMessages), make(chan struct{})
	var wg sync.WaitGroup
	for n, relay := range []*fixture{f, &other, f, &other} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range raceMessages + 1 { // bounded, so a message handed out again and again ends
				w := relay.request("POST", "/v1/pull", f.tokens["agent_b"], []byte("{}"), "")
				var lease struct {
					Envelope struct {
						ID string `json:"id"`
					} `json:"envelope"`
					Token string `json:"lease_token"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &lease); w.Code != 200 || err != nil {
					got <- taken{problem: fmt.Sprintf("pull %d %s", w.Code, w.Body)}
					return
				}
				if lease.Token == "" {
					return
				}
				got <- taken{relay: fmt.Sprint("relay ", n%2, " puller ", n), id: lease.Envelope.ID, token: lease.Token}
			}
		}()
	}
	close(start)
	wg.Wait()
	close(got)
	by, share := map[string]taken{}, map[string]int{}
	for v := range got {
		if v.problem != "" {
			t.Fatal(v.problem)
		}
		if first, twice := by[v.id]; twice {
			t.Fatalf("%s went to %s and %s", v.id, first.relay, v.relay)
		}
		by[v.id] = v
		share[v.relay]++
	}
	t.Log("shares", share)
	if len(by) != raceMessages {
		t.Fatalf("%d of %d messages arrived", len(by), raceMessages)
	}
	// Every taker still holds its message: nobody else's pull replaced its lease.
	for id, v := range by {
		for _, op := range []string{"persist", "ack"} {
			other.call("POST", "/v1/"+op, f.tokens["agent_b"], map[string]any{"id": id, "token": v.token}, 200)
		}
	}
	f.mutate(func(st *State) {
		for id := range by {
			if m := st.Messages[id]; m == nil || m.Receipt.State != "delivered" || m.Attempts != 1 {
				t.Errorf("%s ended as %+v", id, m)
			}
		}
	})
}

func TestConcurrentReceivesLoseNothing(t *testing.T) {
	f := newFileFixture(t)
	second := httptest.NewServer(secondRelay(t, f.s).Handler())
	defer second.Close()
	// Together over inboxBytes, so no single answer can hold them all.
	sent := map[string]string{}
	for i := range raceMessages {
		body := fmt.Sprintf("%02d%s", i, strings.Repeat("x", 4000))
		receipt, reason := f.text(f.a, f.agentB, fmt.Sprintf("receive-key-%05d", i), body, "")
		if reason != "" {
			t.Fatal("send", reason)
		}
		sent[receipt["id"].(string)] = body
	}
	replies := make([]mcpReply, 4)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for n := range replies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			replies[n] = f.do("POST", []string{f.mcp, second.URL + "/mcp"}[n%2], f.b, receiveCall)
		}()
	}
	close(start)
	wg.Wait()
	// Until its acknowledgement a message may show in several answers; after it, never again.
	seen, acked := map[string]string{}, map[string]bool{}
	merge := func(r mcpReply) (shown int) {
		t.Helper()
		for id, body := range received(t, r) {
			if acked[id] {
				t.Fatal("an acknowledged message came again", id)
			}
			if body != sent[id] {
				t.Fatal("a message changed or was never sent", id)
			}
			seen[id] = body
			shown++
		}
		return shown
	}
	for _, r := range replies {
		if merge(r) == 0 {
			t.Fatal("a concurrent receive came back empty while messages waited")
		}
	}
	first := len(seen)
	for {
		for id := range seen {
			if !acked[id] {
				if _, _, reason := f.named(f.b, "knowslink_ack", `{"id":"`+id+`"}`); reason != "" {
					t.Fatal("ack", reason)
				}
				acked[id] = true
			}
		}
		if merge(f.post(f.b, receiveCall)) == 0 {
			break
		}
	}
	t.Logf("%d of %d in the concurrent answers", first, len(sent))
	if len(seen) != len(sent) {
		t.Fatalf("%d of %d messages arrived", len(seen), len(sent))
	}
	for id, state := range f.sentStates(f.a) {
		if sent[id] == "" || state != "read" {
			t.Error("sender sees", id, state)
		}
	}
}

func TestRedisRestartLosesNoTruth(t *testing.T) {
	f, ctx := newFileFixture(t), context.Background()
	const key, body = "restart-key-0001", "waiting while Redis restarts"
	receipt, reason := f.text(f.a, f.agentB, key, body, "")
	if reason != "" {
		t.Fatal("send", reason)
	}
	lost := receipt["id"].(string)
	// Several requests at once, so the relay keeps several Redis connections that are about to die.
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.post(f.a, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
		}()
	}
	wg.Wait()
	if got := f.sentStates(f.a); len(got) != 1 || got[lost] != "waiting" {
		t.Fatal("before the restart", got)
	}

	// Production Redis saves nothing (compose.yaml: --save "", --appendonly no), so a restart is an empty store and dead connections.
	admin := redis.NewClient(testRedis().Options())
	defer admin.Close()
	if err := admin.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	// Only this test's own database is emptied and cut, so a run beside it on the same server is left alone.
	me, clients := admin.ClientID(ctx).Val(), admin.ClientList(ctx).Val()
	cut := 0
	for _, client := range strings.Split(strings.TrimSpace(clients), "\n") {
		of := map[string]string{}
		for _, field := range strings.Fields(client) {
			k, v, _ := strings.Cut(field, "=")
			of[k] = v
		}
		if of["db"] == fmt.Sprint(admin.Options().DB) && of["id"] != fmt.Sprint(me) {
			if n, err := admin.ClientKillByFilter(ctx, "ID", of["id"]).Result(); err != nil {
				t.Fatal(err)
			} else {
				cut += int(n)
			}
		}
	}
	if cut < 1 {
		t.Fatal("no relay connection was cut", clients)
	}

	// The same relay and the same tokens answer at once, the message still waits, and its key still stops a second copy.
	if got := f.sentStates(f.a); len(got) != 1 || got[lost] != "waiting" {
		t.Fatal("after the restart", got)
	}
	if again, reason := f.text(f.a, f.agentB, key, body, ""); reason != "" || again["id"] != lost {
		t.Fatal("the key no longer stops a second copy", again, reason)
	}
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 1 || got[lost] != body {
		t.Fatal("received after the restart", got)
	}

	// When the relay restarted with Redis, the message is gone and is reported in no state at all, not even as read.
	if err := admin.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	f = f.restarted()
	if got := f.sentStates(f.a); len(got) != 0 {
		t.Fatal("a lost message is still reported", got)
	}
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 0 {
		t.Fatal("received after the loss", got)
	}
	receipt, reason = f.text(f.a, f.agentB, key, body, "")
	if reason != "" || receipt["id"] == lost {
		t.Fatal("sending again with the same key", receipt, reason)
	}
	id := receipt["id"].(string)
	if again, reason := f.text(f.a, f.agentB, key, body, ""); reason != "" || again["id"] != id {
		t.Fatal("the key no longer stops a second copy", again, reason)
	}
	if got := f.sentStates(f.a); len(got) != 1 || got[id] != "waiting" {
		t.Fatal("after sending again", got)
	}
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 1 || got[id] != body {
		t.Fatal("the recipient's messages", got)
	}
	f.named(f.b, "knowslink_ack", `{"id":"`+id+`"}`)
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 0 {
		t.Fatal("received twice", got)
	}
	if got := f.sentStates(f.a); len(got) != 1 || got[id] != "read" {
		t.Fatal("after the receipt", got)
	}
}
