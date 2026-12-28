package relay

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// One owner's retained Redis bytes refuse only that owner's new text; another owner still sends, and the shared
// budget refuses everyone (SAR-REDIS-CAP-001).
func TestOwnerByteLimit(t *testing.T) {
	st, keys, now := textFixture()
	filler := json.RawMessage(`"` + strings.Repeat("x", 64<<10) + `"`)
	held := &Message{Receipt: Receipt{From: "agent_a", State: "delivered"}, Envelope: filler, Inbox: filler}
	per := messageBytes(held)
	n := 0
	for ; (n+1)*per <= ownerMessageBytesLimit-16<<10; n++ { // leave less room than one 4 KiB text needs
		st.Messages[fmt.Sprint("held", n)] = held
	}
	if _, mine := st.retainedBytes("agent_a"); mine != n*per {
		t.Fatal("owner bytes", mine, n*per)
	}
	big := strings.Repeat("<", 4096) // escapes to 6 bytes each in every Redis copy
	if _, err := st.ingestPublicText("agent_a", signedText(firstID, "agent_a", "agent_b", "byte-limit-key-01", "", big, now.Add(time.Minute), keys["agent_a"]), now); err == nil || err.Error() != "capacity" {
		t.Fatal("owner over its byte share", err)
	}
	if _, err := st.ingestPublicText("agent_b", signedText(secondID, "agent_b", "agent_a", "byte-limit-key-02", "", big, now.Add(time.Minute), keys["agent_b"]), now); err != nil {
		t.Fatal("other owner must keep sending", err)
	}
	delete(st.Messages, "held0")
	if _, err := st.ingestPublicText("agent_a", signedText(firstID, "agent_a", "agent_b", "byte-limit-key-01", "", big, now.Add(time.Minute), keys["agent_a"]), now); err != nil {
		t.Fatal("owner byte boundary", err)
	}
	// Records of no current owner count only against the shared budget, which then refuses every owner.
	for i := 0; i*per <= messageBytesLimit; i++ {
		st.Messages[fmt.Sprint("orphan", i)] = &Message{Receipt: Receipt{From: "agent_gone", State: "delivered"}, Envelope: filler, Inbox: filler}
	}
	if st.messageCapacity(false, "agent_c", 0) || st.messageCapacity(false, "", 0) {
		t.Fatal("shared byte budget")
	}
}

// messageBytes never undercounts the Redis JSON, for escaping-heavy bodies and the largest metadata, and a queued
// envelope reserves its later Inbox copy.
func TestMessageBytesBoundStoredJSON(t *testing.T) {
	st, keys, now := textFixture()
	st.Agents["agent_a"].Name = strings.Repeat("한", 40)
	st.Agents["agent_b"].Name = strings.Repeat(" ", 40)
	for _, m := range st.Members {
		m.Name, m.Issuer = strings.Repeat(" ", 40), emailIssuer
	}
	bodies := []string{strings.Repeat("<", 4096), strings.Repeat(" ", 1365), strings.Repeat(`"`, 4096), strings.Repeat("\n", 4096), "hi"}
	stamp := now.Add(time.Hour).UTC()
	for i, body := range bodies {
		id := fmt.Sprintf("0199a3f2-4c10-7a11-8b22-%012d", i)
		e := signedText(id, "agent_a", "agent_b", strings.Repeat("k", 120)+fmt.Sprint(i), "", body, now.Add(time.Minute), keys["agent_a"])
		if _, err := st.ingestPublicText("agent_a", e, now); err != nil {
			t.Fatal(i, err)
		}
		m := st.Messages[id]
		m.Kid, m.Parent, m.ReplyID, m.Completion = strings.Repeat("K", 128), id, id, "reply_received"
		m.LeaseToken, m.ClaimToken, m.LeaseUntil, m.SessionSeen = randomToken(), randomToken(), stamp, stamp
		m.Generation, m.LeaseGeneration, m.Attempts = 1<<62, 1<<62, 3
	}
	queued, _ := st.retainedBytes("")
	for _, m := range st.Messages { // persist: the reserved copy becomes real
		m.Inbox = append(json.RawMessage(nil), m.Envelope...)
	}
	persisted, _ := st.retainedBytes("")
	e, _ := st.ephemeralPart()
	raw, _ := json.Marshal(e)
	if queued != persisted || len(raw) > persisted {
		t.Fatal("bytes bound", queued, persisted, len(raw))
	}
	if persisted > 2*len(raw) {
		t.Fatal("bound too loose", persisted, len(raw))
	}
}

// A key of characters JSON escapes is stored twice per record (Message.Key and Idempotency) and must be counted as
// stored, also after pickup when little else of the record is left.
func TestMessageBytesCountEscapedKeys(t *testing.T) {
	for _, r := range []string{"<", "\"", "\u2028"} {
		st, keys, now := textFixture()
		for i := range ownerQueueLimit {
			id, tail := fmt.Sprintf("0199a3f2-4c10-7a11-8b22-%012d", i), fmt.Sprintf("%02d", i)
			key := strings.Repeat(r, (128-len(tail))/len(r)) + tail
			if _, err := st.ingestPublicText("agent_a", signedText(id, "agent_a", "agent_b", key, "", "a", now.Add(time.Minute), keys["agent_a"]), now); err != nil {
				t.Fatal(i, err)
			}
			m := st.Messages[id]
			m.Kid, m.Receipt.State, m.Envelope = strings.Repeat("K", 128), "delivered", nil
		}
		total, _ := st.retainedBytes("")
		e, _ := st.ephemeralPart()
		if raw, _ := json.Marshal(e); len(raw) > total {
			t.Errorf("%q keys: stored %d, counted %d", r, len(raw), total)
		}
	}
}

// senders adds n members, each with one agent paired with agent_b, and returns a signed send of body. Names, key and
// Issuer are a real member's largest, so every text carries its web copy.
func senders(t *testing.T, n int, body string) (*State, func(from, i int) error, time.Time) {
	t.Helper()
	st, keys, now := textFixture()
	name := strings.Repeat("<", 40)
	st.Agents["agent_b"].Name = name
	st.Members["agent_b"].Name, st.Members["agent_b"].Issuer = name, googleIssuer
	for o := range n {
		id := fmt.Sprintf("agent_s%02d", o)
		st.Owners[id], st.Members[id] = &Owner{Active: true}, &Member{Owner: id, Name: name, Issuer: googleIssuer, Active: true}
		st.Agents[id] = &Agent{Owner: id, Name: name, Keys: st.Agents["agent_a"].Keys}
		st.Pairs[pairID(id, "agent_b")] = &Pair{A: id, B: "agent_b", State: "active", Generation: 1}
	}
	return st, func(from, i int) error {
		id, agent := fmt.Sprintf("0199a3f2-4c10-7a11-8b22-%06d%06d", from, i), fmt.Sprintf("agent_s%02d", from)
		key := fmt.Sprintf("%0128d", from*1000+i)
		_, err := st.ingestPublicText(agent, signedText(id, agent, "agent_b", key, "", body, now.Add(messageRetention), keys["agent_a"]), now)
		return err
	}, now
}

// The longest plain texts reach the count first: 400 wait, the next is refused, and the queue ends with its hour (D076).
func TestFullQueueStaysInsideByteBudget(t *testing.T) {
	owners := queueLimit / ownerQueueLimit
	st, send, now := senders(t, owners+1, strings.Repeat("한", 1365))
	for i := range queueLimit {
		if err := send(i/ownerQueueLimit, i); err != nil {
			t.Fatal("waiting text", i, err)
		}
	}
	if total, _ := st.retainedBytes(""); total >= messageBytesLimit {
		t.Fatal("full queue", total)
	}
	if err := send(owners, 9001); err == nil || err.Error() != "capacity" {
		t.Fatal("a new owner past the shared queue", err)
	}
	for _, m := range st.Messages {
		if m.Receipt.From == "agent_s00" {
			m.Receipt.State = "delivered"
			break
		}
	}
	if err := send(0, 9002); err != nil {
		t.Fatal("the freed place", err)
	}
	st.sweep(now.Add(messageRetention))
	if len(st.Messages) != 0 || !st.messageCapacity(false, "agent_s20", 0) {
		t.Fatal("the queue outlived its hour")
	}
}

// With the most expensive body the bytes refuse first: one owner still gets all twenty places, five full owners leave
// room for a sixth, and the shared limit holds.
func TestWorstTextsShareByteBudget(t *testing.T) {
	st, send, _ := senders(t, 7, strings.Repeat("<", 4096))
	for i := range 5 * ownerQueueLimit {
		if err := send(i/ownerQueueLimit, i); err != nil {
			t.Fatal("worst text", i, err)
		}
	}
	if _, mine := st.retainedBytes("agent_s00"); st.Messages["0199a3f2-4c10-7a11-8b22-000000000000"].Conversation == nil || mine > ownerMessageBytesLimit {
		t.Fatal("one owner's twenty", mine)
	}
	if err := send(5, 9001); err != nil {
		t.Fatal("a sixth owner", err)
	}
	var err error
	for i := 0; err == nil && i < ownerQueueLimit; i++ {
		err = send(6, i)
	}
	if total, _ := st.retainedBytes(""); err == nil || err.Error() != "capacity" || total > messageBytesLimit {
		t.Fatal("shared byte budget", err, total)
	}
}
