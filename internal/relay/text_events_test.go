// Arrival selection and shared stream budgets preserve current authorization and the ordinary pull path.
package relay

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestTextEventSelectionAndAuthorization(t *testing.T) {
	st, keys, now := textFixture()
	before := st.eventVersion(now)
	e := signedText(firstID, "agent_a", "agent_b", "events-selection-01", "", "never in event data", now.Add(time.Minute), keys["agent_a"])
	if _, err := st.ingestPublicText("agent_a", e, now); err != nil {
		t.Fatal(err)
	}
	if st.eventVersion(now) == before || st.eventPending("agent_b", now) != firstID || st.eventPending("agent_c", now) != "" {
		t.Fatal("missing arrival or cross-agent disclosure")
	}
	queued := st.eventVersion(now)
	st.Rates["idle"] = []time.Time{now}
	if st.eventVersion(now) != queued {
		t.Fatal("idle bookkeeping triggered an event")
	}
	if st.eventPending("agent_b", now.Add(time.Minute)) != "" {
		t.Fatal("expired arrival")
	}
	st.Pairs[pairID("agent_a", "agent_b")].State = "revoked"
	if st.eventPending("agent_b", now) != "" || st.eventVersion(now) == queued {
		t.Fatal("revoked pair arrival")
	}
	before = st.eventVersion(now)
	st.Agents["agent_b"].Keys["key1"].Revoked = true
	if st.eventVersion(now) == before {
		t.Fatal("key revocation must wake listeners for reauthorization")
	}
}

func TestTextEventSharedBudgetAndExpiry(t *testing.T) {
	st := newState()
	now := time.Now()
	for i := 0; i < 16; i++ {
		if err := st.enterStream(fmt.Sprint(i), fmt.Sprint(i/2), now, eventLifetime, false); err != nil {
			t.Fatal(err)
		}
	}
	if st.enterStream("overflow", "other", now, eventLifetime, false) == nil {
		t.Fatal("global stream cap")
	}
	delete(st.Streams, "15")
	if st.enterStream("third", "0", now, eventLifetime, false) == nil {
		t.Fatal("per-agent stream cap")
	}
	st.sweep(now.Add(eventLifetime + 10*time.Second))
	if len(st.Streams) != 0 || st.enterStream("recovered", "0", now, eventLifetime, false) != nil {
		t.Fatal("crashed stream expiry")
	}
}

func TestRemoteStreamsLeaveLocalBudget(t *testing.T) {
	st := newState()
	now := time.Now()
	for i := 0; i < remoteStreamLimit; i++ {
		if err := st.enterStream(fmt.Sprint("r", i), fmt.Sprint("remote", i), now, eventLifetime, true); err != nil {
			t.Fatal(err)
		}
	}
	if st.enterStream("remote overflow", "fresh", now, eventLifetime, true) == nil {
		t.Fatal("remote stream cap")
	}
	for i := 0; i < streamLimit-remoteStreamLimit; i++ {
		if err := st.enterStream(fmt.Sprint("l", i), fmt.Sprint("local", i), now, eventLifetime, false); err != nil {
			t.Fatal("local stream blocked by remote streams", i, err)
		}
	}
	if st.enterStream("local overflow", "fresh", now, eventLifetime, false) == nil {
		t.Fatal("global stream cap")
	}
}

// Opted-in clients see the queued set's digest: equal when a new stream repeats it, different once it changes.
// Others keep data: {}, which released adapters match exactly.
func TestArrivalFrameQueueDigest(t *testing.T) {
	if arrivalFrame("a,b", false) != "event: arrival\ndata: {}\n\n" {
		t.Fatal("default frame changed")
	}
	one, again, other := arrivalFrame("a,b", true), arrivalFrame("a,b", true), arrivalFrame("b", true)
	if one != again || one == other || !strings.HasPrefix(one, "event: arrival\ndata: {\"queue\":\"") || len(one) != len("event: arrival\ndata: {\"queue\":\"\"}\n\n")+16 {
		t.Fatalf("digest frame %q %q", one, other)
	}
	if strings.Contains(one, "a,b") {
		t.Fatal("message IDs in frame")
	}
}

// A marks client also sees each queued ID's own sorted short hash, beside the unchanged digest, never the IDs.
func TestMarkedArrivalFrame(t *testing.T) {
	mark := func(id string) string { sum := sha256.Sum256([]byte(id)); return fmt.Sprintf("%x", sum[:4]) }
	marks := []string{mark("a"), mark("b")}
	sort.Strings(marks)
	want := strings.TrimSuffix(arrivalFrame("a,b", true), "\n") + "queued: " + strings.Join(marks, ",") + "\n\n"
	if got := markedArrivalFrame("a,b"); got != want || strings.Contains(got, "a,b") {
		t.Fatalf("marked frame %q, want %q", got, want)
	}
	if markedArrivalFrame("b") != strings.TrimSuffix(arrivalFrame("b", true), "\n")+"queued: "+mark("b")+"\n\n" {
		t.Fatal("single mark")
	}
	many := make([]string, arrivalMarks+1)
	for i := range many {
		many[i] = fmt.Sprint("m", i)
	}
	if pending := strings.Join(many, ","); markedArrivalFrame(pending) != arrivalFrame(pending, true) {
		t.Fatal("oversized set must fall back to the digest frame")
	}
}
