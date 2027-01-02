//go:build integration

// Ways a memory could be lost or half kept, on real Postgres: a save that fails, two writers at once, a refused change,
// a restarted relay, and text whose bytes and letters differ in number.
package relay

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// lockWaiters returns once n sessions of this test's database wait for a lock.
func (f *memoryFixture) lockWaiters(n int) {
	f.t.Helper()
	f.soon(fmt.Sprint(n, " sessions behind a lock"), func() bool {
		var waiting int
		if err := f.s.Pool.QueryRow(context.Background(), "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND cardinality(pg_blocking_pids(pid)) > 0").Scan(&waiting); err != nil {
			f.t.Fatal(err)
		}
		return waiting >= n
	})
}

// refusedOutright calls a memory tool whose save fails and requires the refusal to say so.
func (f *memoryFixture) refusedOutright(token, op, args string) {
	f.t.Helper()
	if v, reason := f.tool(token, op, args); v != nil || reason != "unavailable" {
		f.t.Fatal("a failed save answers", op, v, reason)
	}
}

func TestMemoryFailedSaveKeepsNothing(t *testing.T) {
	f := newMemoryFixture(t)
	for _, late := range []bool{false, true} {
		stop := f.refuseSaves("INSERT ON memories", "true", late)
		f.refusedOutright(f.a, "save", `{"scope":"user","text":"never stored"}`)
		stop()
		if got := f.texts(f.b, "list", `{"scope":"user"}`); len(got) != 0 || f.usage(f.owner) != `[]` {
			t.Fatal("a failed save left", got, f.usage(f.owner), "at commit", late)
		}
	}
	id := f.ok(f.a, "save", `{"scope":"user","text":"first text"}`)["id"].(string)
	usage := f.usage(f.owner)
	for _, late := range []bool{false, true} {
		stop := f.refuseSaves("UPDATE ON memories", "true", late)
		f.refusedOutright(f.a, "update", `{"scope":"user","id":"`+id+`","text":"a change that is never stored"}`)
		stop()
		if got := f.texts(f.b, "list", `{"scope":"user"}`); !slices.Equal(got, []string{"first text"}) || f.usage(f.owner) != usage {
			t.Fatal("a failed change left", got, f.usage(f.owner), "at commit", late)
		}
	}
}

// A refused change leaves the old text, whichever limit refused it.
func TestMemoryRefusedChangeKeepsTheOldText(t *testing.T) {
	f := newMemoryFixture(t)
	f.s.Memory = MemoryLimits{ItemBytes: 30, OwnerBytes: 40, OwnerItems: 3}
	id := f.ok(f.a, "save", `{"scope":"user","text":"the old text"}`)["id"].(string)
	f.ok(f.b, "save", `{"scope":"agent","text":"another agent's own memory"}`)
	usage := f.usage(f.owner)
	for want, text := range map[string]string{"memory_too_large": strings.Repeat("x", 31), "memory_quota": strings.Repeat("x", 15), "invalid_schema": "  "} {
		f.refused(f.a, "update", `{"scope":"user","id":"`+id+`","text":"`+text+`"}`, want)
		if got := f.texts(f.b, "list", `{"scope":"user"}`); !slices.Equal(got, []string{"the old text"}) || f.usage(f.owner) != usage {
			t.Fatal(want, "left", got, f.usage(f.owner))
		}
	}
}

// Two relays change one memory at the same moment: one of the two texts stays whole, with its own size.
func TestMemoryConcurrentChangesKeepOneWhole(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	id := f.ok(f.a, "save", `{"scope":"user","text":"start"}`)["id"].(string)
	second := secondRelay(t, f.s)
	second.DataKeys, second.Memory = f.s.DataKeys, f.s.Memory
	texts := []string{strings.Repeat("가", 2000), strings.Repeat("🙂b", 700)}
	for range 10 {
		start, done := make(chan struct{}), make(chan error, 2)
		for n, s := range []*Service{f.s, second} {
			go func() { <-start; done <- s.memoryUpdate(ctx, f.owner, "", id, texts[n]) }()
		}
		close(start)
		if err := errors.Join(<-done, <-done); err != nil {
			t.Fatal(err)
		}
		page, err := f.s.memoryPage(ctx, f.owner, "", "", "")
		if err != nil || len(page.Memories) != 1 || page.Memories[0].ID != id || !slices.Contains(texts, page.Memories[0].Text) {
			t.Fatal("after two changes", err, len(page.Memories))
		}
		if used := f.s.memoryUsage(ctx, f.owner); used["items"] != 1 || used["bytes"] != int64(len(page.Memories[0].Text)) {
			t.Fatal("size", used, "for", len(page.Memories[0].Text))
		}
	}
}

// A change that meets a delete says the memory is gone, and the deleted text does not come back.
func TestMemoryDeleteDuringChange(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	id := f.ok(f.a, "save", `{"scope":"user","text":"to be deleted"}`)["id"].(string)
	tx, err := f.s.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// The delete has run but not committed, so the change still sees the memory and then waits for the delete to end.
	if _, err = tx.Exec(ctx, "DELETE FROM memories WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- f.s.memoryUpdate(ctx, f.owner, "", id, "a change after the delete") }()
	f.lockWaiters(1)
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, errMemoryNotFound) {
		t.Fatal("a change to a deleted memory answers", err)
	}
	if got := f.texts(f.b, "list", `{"scope":"user"}`); len(got) != 0 || f.usage(f.owner) != `[]` {
		t.Fatal("the deleted memory came back", got, f.usage(f.owner))
	}
}

// Mixed Korean, emoji and combining letters come back byte for byte, from a relay that has just started too, and the
// limits count UTF-8 bytes, not letters.
func TestMemoryBytesSurviveARestart(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	const text = "한글과 🙂👩‍👩‍👧‍👦, 결합 글자 e\u0301 가\u0301\n둘째 줄\t\"따옴표\" \\ <b>&"
	f.s.Memory.ItemBytes = int64(len(text))
	args := func(text string) string { return string(mustJSON(map[string]string{"scope": "user", "text": text})) }
	if v := f.ok(f.a, "save", args(text)); v["bytes"] != float64(len(text)) || len(text) == len([]rune(text)) {
		t.Fatal("size", v["bytes"], "for", len(text))
	}
	f.refused(f.a, "save", args(text+"."), "memory_too_large") // one byte over, though far fewer letters
	own := f.ok(f.b, "save", `{"scope":"agent","text":"B만 쓰는 글"}`)["id"].(string)
	usage := f.usage(f.owner)

	restarted := secondRelay(t, f.s)
	restarted.DataKeys, restarted.Memory = dataKeys(t, "1:", 8), f.s.Memory // read from the same configuration again
	for agent, want := range map[string]string{"": text, f.agentB: "B만 쓰는 글"} {
		page, err := restarted.memoryPage(ctx, f.owner, agent, "", "")
		if err != nil || len(page.Memories) != 1 || page.Memories[0].Text != want {
			t.Fatalf("after the restart %q: %v %+v", agent, err, page.Memories)
		}
	}
	used, err := restarted.storageUsage(ctx, f.owner)
	if err != nil || string(mustJSON(used)) != usage {
		t.Fatal("usage after the restart", used, err, "want", usage)
	}
	if page, err := restarted.memoryPage(ctx, f.owner, "", "👩‍👩‍👧‍👦", ""); err != nil || len(page.Memories) != 1 {
		t.Fatal("search after the restart", err, page.Memories)
	}
	if err := restarted.memoryDelete(ctx, f.owner, f.agentB, own); err != nil {
		t.Fatal(err)
	}
	if got := f.texts(f.b, "list", `{"scope":"agent"}`); len(got) != 0 {
		t.Fatal("deleted through the restarted relay", got)
	}
}

// A missing id's update or delete leaves every other memory as it was.
func TestMemoryMissingIDTouchesNothingElse(t *testing.T) {
	f := newMemoryFixture(t)
	gone := f.ok(f.a, "save", `{"scope":"agent","text":"곧 지울 글"}`)["id"].(string)
	f.ok(f.a, "delete", `{"scope":"agent","id":"`+gone+`"}`)
	f.ok(f.a, "save", `{"scope":"user","text":"모두 아는 첫 글"}`)
	f.ok(f.a, "save", `{"scope":"agent","text":"A만 아는 글"}`)
	f.ok(f.b, "save", `{"scope":"user","text":"모두 아는 둘째 글"}`)
	f.ok(f.b, "save", `{"scope":"agent","text":"B만 아는 글"}`)
	f.ok(f.other, "save", `{"scope":"user","text":"다른 주인의 글"}`)
	all := func() [][]string {
		return [][]string{f.texts(f.a, "list", `{"scope":"user"}`), f.texts(f.a, "list", `{"scope":"agent"}`), f.texts(f.b, "list", `{"scope":"agent"}`), f.texts(f.other, "list", `{"scope":"user"}`)}
	}
	before, usage, otherUsage := all(), f.usage(f.owner), f.usage(f.otherOwner)
	if want := [][]string{{"모두 아는 둘째 글", "모두 아는 첫 글"}, {"A만 아는 글"}, {"B만 아는 글"}, {"다른 주인의 글"}}; !slices.EqualFunc(before, want, slices.Equal) {
		t.Fatal("fixture", before)
	}
	const refusal = `{"error":{"code":-32602,"data":{"reason":"memory_not_found"},"message":"Request refused: no memory in this scope has that id. Call knowslink_memory_list for the ids; it may have been deleted or be in the other scope."},"id":1,"jsonrpc":"2.0"}`
	// A deleted memory's id, and one no memory ever had.
	for _, id := range []string{gone, firstID} {
		for _, token := range []string{f.a, f.b} {
			for _, scope := range []string{"user", "agent"} {
				for op, rest := range map[string]string{"update": `,"text":"덮어쓰면 안 되는 글"}`, "delete": `}`} {
					args := `{"scope":"` + scope + `","id":"` + id + `"` + rest
					r := f.post(token, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_memory_`+op+`","arguments":`+args+`}}`)
					if r.status != 200 || string(mustJSON(r.body)) != refusal {
						r.fail(t, op+" "+args)
					}
				}
			}
		}
	}
	// Checked once at the end: a list after every call would pass the 40/minute limit of one agent.
	if got := all(); !slices.EqualFunc(got, before, slices.Equal) || f.usage(f.owner) != usage || f.usage(f.otherOwner) != otherUsage {
		t.Fatal("changed", got, f.usage(f.owner), f.usage(f.otherOwner), "want", before, usage, otherUsage)
	}
}
