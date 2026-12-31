//go:build integration

// An ACK that removes nothing (SCORE-BOOST-003 3a) is no refusal, tells the agent so, and says nothing about whose an
// id is: an acknowledged, expired, someone else's or unknown id gets the same words.
package relay

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestAckWithNothingToRemove(t *testing.T) {
	f := newFileFixture(t)
	f.befriend()
	answer := func(token, tool, id string) string {
		t.Helper()
		v, _, reason := f.named(token, tool, `{"id":"`+id+`"}`)
		if reason != "" {
			t.Fatalf("%s refused: %s", tool, reason)
		}
		raw, _ := json.Marshal(v)
		return string(raw)
	}
	same := func(tool, list string, answers ...string) {
		t.Helper()
		for _, a := range answers {
			if a != answers[0] {
				t.Fatalf("%s answers differ:\n%s\n%s", tool, answers[0], a)
			}
		}
		if !strings.Contains(answers[0], `"state":"nothing_removed"`) || !strings.Contains(answers[0], list) {
			t.Fatalf("%s: %s", tool, answers[0])
		}
	}
	text := func(n string) string {
		t.Helper()
		receipt, reason := f.text(f.a, f.agentB, "ack-nothing-key-"+n, "x "+n, "")
		if reason != "" {
			t.Fatal("send", reason)
		}
		return receipt["id"].(string)
	}

	// Messages: b holds kept, acked and old in its Inbox; old then expires.
	kept, acked, old := text("001"), text("002"), text("003")
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 3 {
		t.Fatal("receive", got)
	}
	if a := answer(f.b, "knowslink_ack", acked); a != `{"state":"acknowledged"}` {
		t.Fatal("first ack", a)
	}
	f.s.mutateState(t, func(st *State) { st.Messages[old].Receipt.Exp = time.Now().Add(-time.Second) })
	same("knowslink_ack", "knowslink_receive",
		answer(f.b, "knowslink_ack", acked),                  // acknowledged before
		answer(f.b, "knowslink_ack", old),                    // expired
		answer(f.other, "knowslink_ack", kept),               // in another agent's Inbox
		answer(f.a, "knowslink_ack", kept),                   // its sender's
		answer(f.b, "knowslink_ack", remoteUUID(time.Now())), // never existed
	)
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 1 || got[kept] == "" {
		t.Fatal("another agent's ack removed the message", got)
	}

	// Files: b's kept stays waiting; acked is done; old expires.
	keptFile, ackedFile, oldFile := f.sendSmall(f.a, f.agentB, "k.txt", []byte("k")), f.sendSmall(f.a, f.agentB, "a.txt", []byte("a")), f.sendSmall(f.a, f.agentB, "o.txt", []byte("o"))
	if a := answer(f.b, "knowslink_file_ack", ackedFile); a != `{"state":"acknowledged"}` {
		t.Fatal("first file ack", a)
	}
	f.s.mutateState(t, func(st *State) { st.Files[oldFile].Exp = time.Now().Add(-time.Second) })
	same("knowslink_file_ack", "knowslink_file_list",
		answer(f.b, "knowslink_file_ack", ackedFile),
		answer(f.b, "knowslink_file_ack", oldFile),
		answer(f.other, "knowslink_file_ack", keptFile),
		answer(f.a, "knowslink_file_ack", keptFile),
		answer(f.b, "knowslink_file_ack", remoteUUID(time.Now())),
	)
	if w := f.waiting(f.b); len(w) != 1 || w[0] != keptFile {
		t.Fatal("another agent's ack removed the file", w)
	}
	if v, _ := f.file(f.b, "receive", `{"id":"`+keptFile+`","inline":true}`); v["file"] == nil {
		t.Fatal("the kept file does not open", v)
	}
}
