//go:build integration

// SAR-MEMORY-001 over /mcp (the Rust shell when KNOWSLINK_MCP_URL is set) and in the shared test DB.
package relay

import (
	"context"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// memoryFixture is one owner with two agents, and a second owner with one; each has its own access token.
type memoryFixture struct {
	*blackbox
	a, b, other             string // tokens
	owner, agentA, agentB   string
	otherOwner, otherAgentX string
}

func newMemoryFixture(t *testing.T) *memoryFixture {
	t.Helper()
	f := &memoryFixture{blackbox: newBlackbox(t)}
	f.s.DataKeys = dataKeys(t, "1:", 8)
	f.s.Memory = DefaultMemoryLimits
	f.s.mutateState(t, func(st *State) {
		owner := func() string {
			id := "owner_" + randomToken()[:12]
			st.Owners[id] = &Owner{Active: true}
			st.Members[id] = &Member{Owner: id, Active: true}
			return id
		}
		f.owner, f.otherOwner = owner(), owner()
		install := func(owner string) (token, agent string) {
			_, i, token, _ := remoteFixture(t, st, owner, time.Now().UTC())
			return token, i.Agent
		}
		f.a, f.agentA = install(f.owner)
		f.b, f.agentB = install(f.owner)
		f.other, f.otherAgentX = install(f.otherOwner)
	})
	return f
}

func dataKeys(t *testing.T, number string, fill byte) *Sealer {
	t.Helper()
	s, err := NewSealer(number + base64.StdEncoding.EncodeToString([]byte(strings.Repeat(string(rune(fill)), 32))))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// tool calls knowslink_memory_<op> and returns its structured result, or the refusal reason.
func (f *memoryFixture) tool(token, op, args string) (map[string]any, string) {
	f.t.Helper()
	r := f.post(token, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_memory_`+op+`","arguments":`+args+`}}`)
	if e, ok := r.body["error"].(map[string]any); ok && r.status == 200 {
		return nil, e["data"].(map[string]any)["reason"].(string)
	}
	res := r.result(f.t, []string{`"isError":false`})
	v := res["structuredContent"].(map[string]any)
	var text map[string]any
	if json.Unmarshal([]byte(res["content"].([]any)[0].(map[string]any)["text"].(string)), &text) != nil || string(mustJSON(text)) != string(mustJSON(v)) {
		r.fail(f.t, "text and structured content differ")
	}
	return v, ""
}

func (f *memoryFixture) ok(token, op, args string) map[string]any {
	f.t.Helper()
	v, reason := f.tool(token, op, args)
	if reason != "" {
		f.t.Fatalf("%s %s refused: %s", op, args, reason)
	}
	return v
}

func (f *memoryFixture) refused(token, op, args, want string) {
	f.t.Helper()
	if v, reason := f.tool(token, op, args); reason != want {
		f.t.Fatalf("%s %s: %v %q, want %q", op, args, v, reason, want)
	}
}

func (f *memoryFixture) texts(token, op, args string) []string {
	f.t.Helper()
	v := f.ok(token, op, args)
	if v["untrusted"] != true {
		f.t.Fatal("memories not marked untrusted", v)
	}
	out := []string{}
	for _, m := range v["memories"].([]any) {
		out = append(out, m.(map[string]any)["text"].(string))
	}
	return out
}

func (f *memoryFixture) usage(owner string) string {
	f.t.Helper()
	u, err := f.s.storageUsage(context.Background(), owner)
	if err != nil {
		f.t.Fatal(err)
	}
	return string(mustJSON(u))
}

// S1 and S6: the five tools over /mcp, seen by the owner's other agent and by another owner.
func TestMemoryToolsAndScopes(t *testing.T) {
	f := newMemoryFixture(t)
	list := f.post(f.a, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).result(t, nil)
	names := []string{}
	for _, tool := range list["tools"].([]any) {
		if name := tool.(map[string]any)["name"].(string); strings.HasPrefix(name, memoryToolPrefix) {
			names = append(names, strings.TrimPrefix(name, memoryToolPrefix))
		}
	}
	if !slices.Equal(names, []string{"save", "search", "list", "update", "delete"}) {
		t.Fatal("tool list", names)
	}
	user := f.ok(f.a, "save", `{"scope":"user","text":"좋아하는 색은 Blue"}`)["id"].(string)
	own := f.ok(f.a, "save", `{"scope":"agent","text":"A만 아는 글"}`)["id"].(string)
	if got := f.texts(f.b, "search", `{"scope":"user","query":"bLUE"}`); !slices.Equal(got, []string{"좋아하는 색은 Blue"}) {
		t.Fatal("the owner's other agent does not find the user memory", got)
	}
	f.ok(f.b, "update", `{"scope":"user","id":"`+user+`","text":"좋아하는 색은 Red"}`)
	if got := f.texts(f.a, "list", `{"scope":"user","cursor":null}`); !slices.Equal(got, []string{"좋아하는 색은 Red"}) {
		t.Fatal("update not shared", got)
	}
	if got := f.texts(f.a, "search", `{"scope":"user","query":"blue"}`); len(got) != 0 {
		t.Fatal("search finds the replaced text", got)
	}
	// Neither the owner's other agent (for an agent memory) nor another owner reaches a memory, whatever scope it names.
	for _, token := range []string{f.b, f.other} {
		for _, scope := range []string{"user", "agent"} {
			at := `{"scope":"` + scope + `","id":"` + own + `"`
			f.refused(token, "update", at+`,"text":"x"}`, "memory_not_found")
			f.refused(token, "delete", at+`}`, "memory_not_found")
		}
		for op, args := range map[string]string{"list": `{"scope":"agent"}`, "search": `{"scope":"agent","query":"글"}`} {
			if got := f.texts(token, op, args); len(got) != 0 {
				t.Fatal("agent memory seen by another", op, got)
			}
		}
	}
	for op, args := range map[string]string{"update": `,"text":"x"}`, "delete": `}`} {
		f.refused(f.other, op, `{"scope":"user","id":"`+user+`"`+args, "memory_not_found")
		f.refused(f.a, op, `{"scope":"agent","id":"`+user+`"`+args, "memory_not_found") // the scope names where it is
	}
	if got := f.texts(f.other, "list", `{"scope":"user"}`); len(got) != 0 {
		t.Fatal("user memory seen by another owner", got)
	}
	if got := f.texts(f.other, "search", `{"scope":"user","query":"색"}`); len(got) != 0 {
		t.Fatal("user memory found by another owner", got)
	}
	if got := f.texts(f.a, "list", `{"scope":"agent"}`); !slices.Equal(got, []string{"A만 아는 글"}) {
		t.Fatal("agent memory changed by another", got)
	}
	for op, all := range map[string][]string{
		"save":   {`{}`, `{"scope":"all","text":"x"}`, `{"scope":"user","text":" "}`, `{"scope":"user","text":null}`, `{"scope":"user","text":"x","owner":"o"}`, `{"scope":"user","text":"x","id":"` + user + `"}`},
		"search": {`{"scope":"user","query":""}`, `{"scope":"user"}`},
		"list":   {`{"scope":"user","cursor":"x"}`, `{"scope":"user","query":"x"}`},
		"update": {`{"scope":"user","id":"x","text":"y"}`, `{"scope":"user","id":"` + user + `"}`},
		"delete": {`{"scope":"user"}`},
	} {
		for _, args := range all {
			f.refused(f.a, op, args, "invalid_schema")
		}
	}
	f.refused(f.a, "nope", `{}`, "unsupported_method")
	f.ok(f.b, "delete", `{"scope":"user","id":"`+user+`"}`)
	f.refused(f.a, "delete", `{"scope":"user","id":"`+user+`"}`, "memory_not_found")
	f.ok(f.a, "delete", `{"scope":"agent","id":"`+own+`"}`)
	if r := f.post("wrong", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_memory_list","arguments":{"scope":"user"}}}`); r.status != 401 {
		r.fail(t, "memory without a token")
	}
	f.s.mutateState(t, func(st *State) { st.Agents[f.agentB].Revoked = true })
	if r := f.post(f.b, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_memory_list","arguments":{"scope":"user"}}}`); r.status != 401 {
		r.fail(t, "memory for a revoked agent")
	}
	f.s.DataKeys = nil
	f.refused(f.a, "list", `{"scope":"user"}`, "storage_unavailable")
	f.refused(f.a, "save", `{"scope":"user","text":"x"}`, "storage_unavailable")
}

// S2: only sealed text reaches the DB, bound to its record, and key replacement and erasure work on the stored rows.
func TestMemorySealing(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	const secret = "plaintext-marker-7f3a"
	id := f.ok(f.a, "save", `{"scope":"agent","text":"`+secret+`"}`)["id"].(string)
	var sealed, wrapped string
	read := func() {
		t.Helper()
		if err := f.s.Pool.QueryRow(ctx, "SELECT m.sealed, k.sealed FROM memories m JOIN owner_keys k USING (owner) WHERE id = $1", id).Scan(&sealed, &wrapped); err != nil {
			t.Fatal(err)
		}
	}
	read()
	var dump string
	if err := f.s.Pool.QueryRow(ctx, "SELECT (SELECT string_agg(m::text, '') FROM memories m) || (SELECT string_agg(k::text, '') FROM owner_keys k) || (SELECT state::text FROM relay_state)").Scan(&dump); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(dump, secret) || !strings.HasPrefix(sealed, "sealed:v2:a256gcm:1:") || !strings.HasPrefix(wrapped, "sealed:v2:a256gcm:1:") {
		t.Fatal("stored form", sealed, wrapped)
	}
	key, err := f.s.openOwnerKey(wrapped, f.owner)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := key.Open(sealed, recordAAD("memory", f.owner, f.agentA, id)); err != nil || got != secret {
		t.Fatal("open", err)
	}
	for _, aad := range []string{recordAAD("memory", f.otherOwner, f.agentA, id), recordAAD("memory", f.owner, "", id), recordAAD("memory", f.owner, f.agentB, id), recordAAD("memory", f.owner, f.agentA, firstID), recordAAD("file", f.owner, f.agentA, id)} {
		if _, err := key.Open(sealed, aad); err == nil {
			t.Fatal("opens on another record")
		}
	}
	if _, err := f.s.openOwnerKey(wrapped, f.otherOwner); err == nil {
		t.Fatal("owner key opens for another owner")
	}
	// A row moved to a user memory in the DB is refused, not shown.
	if _, err := f.s.Pool.Exec(ctx, "UPDATE memories SET agent = NULL WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	f.refused(f.b, "list", `{"scope":"user"}`, "sealed_unreadable")
	if _, err := f.s.Pool.Exec(ctx, "UPDATE memories SET agent = $2 WHERE id = $1", id, f.agentA); err != nil {
		t.Fatal(err)
	}
	// Master key replacement: both keys, reseal, then the new key alone; the memory row itself never changes.
	one, two := dataKeys(t, "1:", 8), dataKeys(t, "2:", 9)
	f.s.DataKeys = &Sealer{current: "2", aeads: map[string]cipher.AEAD{"1": one.aeads["1"], "2": two.aeads["2"]}}
	body := sealed
	f.texts(f.a, "list", `{"scope":"agent"}`)
	if moved, unreadable, err := f.s.Reseal(ctx); err != nil || moved < 1 {
		t.Fatal("reseal", moved, unreadable, err)
	}
	f.s.DataKeys = two
	if read(); !strings.HasPrefix(wrapped, "sealed:v2:a256gcm:2:") || sealed != body {
		t.Fatal("replaced master key", wrapped)
	}
	if got := f.texts(f.a, "list", `{"scope":"agent"}`); !slices.Equal(got, []string{secret}) {
		t.Fatal("after replacement", got)
	}
	f.s.DataKeys = one
	f.refused(f.a, "list", `{"scope":"agent"}`, "sealed_unreadable")
	f.refused(f.a, "save", `{"scope":"agent","text":"x"}`, "sealed_unreadable")
	// Account deletion: the owner's key row takes every memory with it.
	if _, err := f.s.Pool.Exec(ctx, "DELETE FROM owner_keys WHERE owner = $1", f.owner); err != nil {
		t.Fatal(err)
	}
	if got := f.usage(f.owner); got != `[]` {
		t.Fatal("data left after the owner key", got)
	}
}

// S3 and S4: limits refuse growth without changing usage, concurrent saves cannot pass them, and usage follows each write.
func TestMemoryLimitsAndUsage(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	f.s.Memory = MemoryLimits{ItemBytes: 10, OwnerBytes: 24, OwnerItems: 3}
	want := func(v string) {
		t.Helper()
		if got := f.usage(f.owner); got != v {
			t.Fatalf("usage %s, want %s", got, v)
		}
	}
	want(`[]`)
	f.refused(f.a, "save", `{"scope":"user","text":"`+strings.Repeat("가", 4)+`"}`, "memory_too_large")
	want(`[]`)
	user := f.ok(f.a, "save", `{"scope":"user","text":"가나다"}`)["id"].(string) // 9 bytes
	own := f.ok(f.b, "save", `{"scope":"agent","text":"0123456789"}`)["id"].(string)
	usage := `[{"kind":"memory","agent":"","items":1,"bytes":9},{"kind":"memory","agent":"` + f.agentB + `","items":1,"bytes":10}]`
	want(usage)
	f.refused(f.a, "save", `{"scope":"agent","text":"012345"}`, "memory_quota") // 25 bytes across both agents
	f.refused(f.b, "update", `{"scope":"agent","id":"`+own+`","text":"0123456789x"}`, "memory_too_large")
	want(usage)
	f.ok(f.b, "update", `{"scope":"agent","id":"`+own+`","text":"0"}`)
	f.ok(f.a, "save", `{"scope":"user","text":"x"}`)
	f.refused(f.a, "save", `{"scope":"user","text":"x"}`, "memory_quota") // a fourth memory
	want(`[{"kind":"memory","agent":"","items":2,"bytes":10},{"kind":"memory","agent":"` + f.agentB + `","items":1,"bytes":1}]`)
	// Over a lowered limit an owner can still shrink and delete.
	f.s.Memory = MemoryLimits{ItemBytes: 10, OwnerBytes: 5, OwnerItems: 1}
	f.refused(f.a, "update", `{"scope":"user","id":"`+user+`","text":"0123456789"}`, "memory_quota")
	f.ok(f.a, "update", `{"scope":"user","id":"`+user+`","text":"01234567"}`)
	f.ok(f.a, "delete", `{"scope":"user","id":"`+user+`"}`)
	want(`[{"kind":"memory","agent":"","items":1,"bytes":1},{"kind":"memory","agent":"` + f.agentB + `","items":1,"bytes":1}]`)
	// A revoked agent's memories stay and count until the owner clears them; clearing never touches user memories.
	f.s.mutateState(t, func(st *State) { st.Agents[f.agentB].Revoked = true })
	want(`[{"kind":"memory","agent":"","items":1,"bytes":1},{"kind":"memory","agent":"` + f.agentB + `","items":1,"bytes":1}]`)
	for _, clear := range [][2]string{{f.otherOwner, f.agentB}, {f.owner, ""}} {
		if err := f.s.memoryClear(ctx, clear[0], clear[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.s.memoryClear(ctx, f.owner, f.agentB); err != nil {
		t.Fatal(err)
	}
	want(`[{"kind":"memory","agent":"","items":1,"bytes":1}]`)
	// Concurrent first saves share one owner key and stop at the limit.
	f.s.Memory = MemoryLimits{ItemBytes: 10, OwnerBytes: 100, OwnerItems: 2}
	var wg sync.WaitGroup
	for range maxTransactions {
		wg.Go(func() {
			if _, err := f.s.memorySave(ctx, f.otherOwner, "", "x"); err != nil && !errors.Is(err, errMemoryQuota) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if got := f.usage(f.otherOwner); got != `[{"kind":"memory","agent":"","items":2,"bytes":2}]` {
		t.Fatal("concurrent saves", got)
	}
}

// Clearing one agent's memories leaves the owner's other agent and the user memories exactly as they were.
func TestMemoryClearKeepsOtherAgent(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	f.ok(f.a, "save", `{"scope":"agent","text":"A만 아는 글"}`)
	f.ok(f.a, "save", `{"scope":"user","text":"모두 아는 글"}`)
	f.ok(f.b, "save", `{"scope":"agent","text":"B만 아는 글"}`)
	if err := f.s.memoryClear(ctx, f.owner, f.agentB); err != nil {
		t.Fatal(err)
	}
	if got := f.texts(f.b, "list", `{"scope":"agent"}`); len(got) != 0 {
		t.Fatal("cleared agent keeps memories", got)
	}
	if got := f.texts(f.a, "list", `{"scope":"agent"}`); !slices.Equal(got, []string{"A만 아는 글"}) {
		t.Fatal("another agent's memories changed", got)
	}
	if got := f.texts(f.b, "list", `{"scope":"user"}`); !slices.Equal(got, []string{"모두 아는 글"}) {
		t.Fatal("user memories changed", got)
	}
}

// Every memory answer shows what the owner's memories use in all, whichever agent or scope holds them, and the limits.
func TestMemoryAnswersShowUsage(t *testing.T) {
	f := newMemoryFixture(t)
	f.s.Memory = MemoryLimits{ItemBytes: 10, OwnerBytes: 24, OwnerItems: 3}
	want := func(v map[string]any, items, bytes int) {
		t.Helper()
		if got := string(mustJSON(v["usage"])); got != fmt.Sprintf(`{"bytes":%d,"items":%d,"max_bytes":24,"max_items":3}`, bytes, items) {
			t.Fatal("usage", got)
		}
	}
	want(f.ok(f.a, "list", `{"scope":"user"}`), 0, 0)
	user := f.ok(f.a, "save", `{"scope":"user","text":"가나다"}`)
	if want(user, 1, 9); user["bytes"] != float64(9) || user["scope"] != "user" {
		t.Fatal("save answer", user)
	}
	own := f.ok(f.b, "save", `{"scope":"agent","text":"0123456789"}`)
	want(own, 2, 19)
	want(f.ok(f.a, "list", `{"scope":"agent"}`), 2, 19)
	want(f.ok(f.a, "search", `{"scope":"user","query":"없음"}`), 2, 19)
	want(f.ok(f.b, "update", `{"scope":"agent","id":"`+own["id"].(string)+`","text":"0"}`), 2, 10)
	want(f.ok(f.a, "delete", `{"scope":"user","id":"`+user["id"].(string)+`"}`), 1, 1)
	want(f.ok(f.other, "list", `{"scope":"user"}`), 0, 0) // another owner's own
}

// Pages are bounded in count and text, newest first, and continue without a gap for list and search alike.
func TestMemoryPages(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	for i := range memoryPageItems + 5 {
		text := "작은 글"
		if i%2 == 0 {
			text = strings.Repeat("큰 글", 1000) // 7 KB
		}
		if _, err := f.s.memorySave(ctx, f.owner, "", text); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond) // IDs order by millisecond
	}
	for query, total := range map[string]int{"": memoryPageItems + 5, "작은": (memoryPageItems + 5) / 2} {
		seen, cursor, pages := []string{}, "", 0
		for {
			page, err := f.s.memoryPage(ctx, f.owner, "", query, cursor)
			if err != nil {
				t.Fatal(err)
			}
			size := 0
			for _, m := range page.Memories {
				seen = append(seen, m.ID)
				size += len(m.Text)
			}
			if len(page.Memories) > memoryPageItems || size > memoryPageBytes {
				t.Fatal("page too large", len(page.Memories), size)
			}
			pages++
			if cursor = page.Next; cursor == "" {
				break
			}
		}
		// Strictly descending, so all unique: a page that repeats the previous page's last memory fails here.
		sorted := true
		for i := 1; i < len(seen); i++ {
			sorted = sorted && seen[i] < seen[i-1]
		}
		if !sorted || len(seen) != total || query == "" && pages < 2 {
			t.Fatalf("query %q: %d memories in %d pages, sorted %t", query, len(seen), pages, sorted)
		}
	}
}

// Replacing the seal key reseals the webhook secrets the relay state holds, without touching what it cannot open.
func TestResealWebhookSecrets(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	f.s.DataKeys = nil // other tests leave owner keys in the shared DB
	old := f.s.Sealer
	f.s.mutateState(t, func(st *State) {
		st.remote().Routines = map[string]*routineWake{
			f.agentA: {Key: old.Seal("key", f.agentA)},
			f.agentB: {Key: testSealer(t, 99).Seal("key", f.agentB)},
		}
		var install string
		for id, i := range st.Remote.Installs {
			if i.Agent == f.agentA {
				install = id
			}
		}
		st.Remote.Subscriptions["sub"] = &remoteSubscription{Install: install, Secret: old.Seal("new", "sub"), OldSecret: old.Seal("old", "sub"), Rotated: time.Now(), Exp: time.Now().Add(time.Hour)}
	})
	if moved, _, err := f.s.Reseal(ctx); err != nil || moved != 0 {
		t.Fatal("a bare key must leave stored values alone", moved, err)
	}
	numbered := dataKeys(t, "2:", 9)
	f.s.Sealer = &Sealer{current: "2", aeads: map[string]cipher.AEAD{"": old.aeads[""], "2": numbered.aeads["2"]}}
	if moved, unreadable, err := f.s.Reseal(ctx); err != nil || moved != 3 || unreadable != 1 {
		t.Fatal("reseal", moved, unreadable, err)
	}
	f.s.mutateState(t, func(st *State) {
		sub := st.Remote.Subscriptions["sub"]
		for sealed, aad := range map[string]string{sub.Secret: "sub", sub.OldSecret: "sub", st.Remote.Routines[f.agentA].Key: f.agentA} {
			if _, err := numbered.Open(sealed, aad); err != nil {
				t.Fatal("not resealed", aad, err)
			}
		}
	})
}

// A removed routine keeps only its counters, so it must not block dropping a replaced seal key (unreadable must be 0).
func TestResealSkipsRemovedRoutine(t *testing.T) {
	f := newMemoryFixture(t)
	f.s.DataKeys = nil
	f.s.mutateState(t, func(st *State) {
		st.remote().Routines = map[string]*routineWake{f.agentA: {Key: f.s.Sealer.Seal("key", f.agentA), URL: "https://routine.example"}}
		if err := st.removeRoutine(f.owner, f.agentA); err != nil {
			t.Fatal(err)
		}
	})
	f.s.Sealer = &Sealer{current: "2", aeads: map[string]cipher.AEAD{"": f.s.Sealer.aeads[""], "2": dataKeys(t, "2:", 9).aeads["2"]}}
	if _, unreadable, err := f.s.Reseal(context.Background()); err != nil || unreadable != 0 {
		t.Fatal("reseal", unreadable, err)
	}
}

// The next commit seals a plain installation key, a replaced seal key reseals it, and one that does not open ends neither
// the installation nor anyone else's.
func TestInstallKeysSealedInStore(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	f.s.DataKeys = nil
	old := f.s.Sealer
	stored := func() (out map[string]string) {
		t.Helper()
		var raw []byte
		if err := f.s.Pool.QueryRow(ctx, `SELECT jsonb_object_agg(key, value->>'Private') FROM relay_state, jsonb_each(state::jsonb->'Remote'->'Installs')`).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &out); err != nil || len(out) != 3 {
			t.Fatal("installations", len(out), err)
		}
		return out
	}
	expect := func(prefix string) {
		t.Helper()
		for id, v := range stored() {
			if !strings.HasPrefix(v, prefix) {
				t.Fatalf("%s is not stored as %q", id, prefix)
			}
		}
	}
	tools := func(status int) {
		t.Helper()
		if r := f.post(f.a, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_status","arguments":{}}}`); r.status != status {
			r.fail(t, "status")
		}
	}
	noop := func(*State) {}
	expect(sealPrefix)
	// Back to the plain form that a relay from before sealing wrote.
	f.s.Sealer = nil
	f.s.mutateState(t, func(st *State) {
		for id, i := range st.Remote.Installs {
			plain, err := old.Open(string(i.Private), id)
			if err != nil {
				t.Fatal(err)
			}
			i.Private = installKey(plain)
		}
	})
	for id, v := range stored() {
		if raw, err := base64.StdEncoding.DecodeString(v); err != nil || len(raw) != 64 {
			t.Fatal("not plain", id, err)
		}
	}
	tools(200)
	f.s.Sealer = old
	f.s.mutateState(t, noop)
	expect(sealPrefix)
	tools(200)
	f.s.Sealer = dataKeys(t, "3:", 11) // the old key is gone
	if _, unreadable, err := f.s.Reseal(ctx); err != nil || unreadable != 3 {
		t.Fatal("unreadable", unreadable, err)
	}
	expect(sealPrefix)
	tools(200)
	f.s.Sealer = &Sealer{current: "2", aeads: map[string]cipher.AEAD{"": old.aeads[""], "2": dataKeys(t, "2:", 9).aeads["2"]}}
	if _, unreadable, err := f.s.Reseal(ctx); err != nil || unreadable != 0 {
		t.Fatal("reseal", unreadable, err)
	}
	expect(sealPrefixV2 + "2:")
	tools(200)
}

// SAR-REMOTE-KEY-ROTATE-001 over HTTP: the first commit that succeeds replaces every key once; hosts keep their tokens.
func TestInstallKeysReplacedInStore(t *testing.T) {
	f, ctx, resource := newMemoryFixture(t), context.Background(), blackboxOrigin+"/mcp"
	kids := func() (out []string) {
		t.Helper()
		if err := f.s.Pool.QueryRow(ctx, `SELECT array_agg(value->>'Kid' ORDER BY key) FROM relay_state, jsonb_each(state::jsonb->'Remote'->'Installs')`).Scan(&out); err != nil || len(out) != 3 {
			t.Fatal("installations", out, err)
		}
		return out
	}
	replaced := func() int {
		n := 0
		for _, kid := range kids() {
			if strings.HasPrefix(kid, remoteKid) {
				n++
			}
		}
		return n
	}
	// A state from before this change: plain keys under old IDs, one message waiting.
	f.s.mutateState(t, func(st *State) { st.Members[f.owner].Issuer, st.Members[f.owner].SelfConnect = googleIssuer, true })
	sealer, refresh := f.s.Sealer, ""
	f.s.Sealer = nil
	f.s.mutateState(t, func(st *State) {
		for id, i := range st.Remote.Installs {
			plain, err := sealer.Open(string(i.Private), id)
			if err != nil {
				t.Fatal(err)
			}
			i.Private = installKey(plain)
			oldInstallKey(st, i)
			if i.Agent == f.agentA {
				refresh = remoteRefreshToken(id, "client", resource, randomToken(), i.Private)
				for hash, old := range st.Remote.Tokens {
					if old.Install == id && old.Kind == "refresh" {
						st.Remote.Tokens[hashToken(refresh)] = old
						delete(st.Remote.Tokens, hash)
						break
					}
				}
			}
		}
	})
	if v, _, reason := f.named(f.a, "knowslink_send", `{"to":"`+f.agentB+`","text":"sent before the replacement","idempotency_key":"rotate-http-key-01"}`); reason != "" {
		t.Fatal("send", v, reason)
	}
	before := kids()
	if replaced() != 0 {
		t.Fatal("fixture", before)
	}
	// A commit that fails changes nothing.
	redis := f.s.Redis
	f.s.Sealer, f.s.Redis = sealer, nil
	if err := f.s.cleanup(ctx); err == nil || !slices.Equal(kids(), before) {
		t.Fatal("failed commit", err, kids())
	}
	f.s.Redis = redis
	if err := f.s.cleanup(ctx); err != nil || replaced() != 3 {
		t.Fatal("replacement", err, kids())
	}
	after := kids()
	if err := f.s.cleanup(ctx); err != nil || !slices.Equal(kids(), after) {
		t.Fatal("replaced twice", err, kids())
	}
	if v, _, reason := f.named(f.b, "knowslink_receive", `{}`); reason != "" || !strings.Contains(string(mustJSON(v)), "sent before the replacement") {
		t.Fatal("receive", v, reason)
	}
	if v, _, reason := f.named(f.a, "knowslink_send", `{"to":"`+f.agentB+`","text":"sent after","idempotency_key":"rotate-http-key-02"}`); reason != "" {
		t.Fatal("send after", v, reason)
	}
	res, err := http.PostForm(f.public+"/remote/oauth/token", url.Values{"grant_type": {"refresh_token"}, "client_id": {"client"}, "refresh_token": {refresh}, "resource": {resource}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var token struct {
		Access string `json:"access_token"`
	}
	if json.NewDecoder(res.Body).Decode(&token) != nil || res.StatusCode != 200 {
		t.Fatal("refresh", res.StatusCode)
	}
	if v, _, reason := f.named(token.Access, "knowslink_status", `{}`); reason != "" || v["agent"] != f.agentA {
		t.Fatal("status", v, reason)
	}
}
