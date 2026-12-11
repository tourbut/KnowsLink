//go:build integration

// SAR-MEMORY-001 S5: the owner's browser session sees and deletes exactly that owner's memories, as MCP then shows.
package relay

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// session signs a browser in as the member the fixture made for owner.
func (f *memoryFixture) session(owner, ip string) *browser {
	f.t.Helper()
	token := randomToken()
	f.s.mutateState(f.t, func(st *State) {
		now := time.Now()
		st.Members[owner].Name, st.Members[owner].Locale = "합성 회원", "ko"
		st.Sessions[hashToken(token)] = &Session{owner, now, now, now}
	})
	return &browser{f.t, f.s.Handler(), ip, map[string]string{sessionCookie: token}}
}

// web calls the web API and returns the page data, the next path or the refusal code.
func web(b *browser, method, path, body string) (data map[string]any, next, code string) {
	b.t.Helper()
	_, out := webDo(b, method, path, body)
	data, _ = out["data"].(map[string]any)
	next, _ = out["next"].(string)
	return data, next, errorCode(out)
}

func webTexts(b *browser, path string) []string {
	b.t.Helper()
	data, next, code := web(b, "GET", path, "")
	if data == nil {
		b.t.Fatalf("%s: next %q code %q", path, next, code)
	}
	out := []string{}
	for _, m := range data["Memories"].([]any) {
		out = append(out, m.(map[string]any)["Text"].(string))
	}
	return out
}

func TestMemoryWeb(t *testing.T) {
	f := newMemoryFixture(t)
	user := f.ok(f.a, "save", `{"scope":"user","text":"함께 쓰는 글 <script>"}`)["id"].(string)
	own := f.ok(f.a, "save", `{"scope":"agent","text":"A만 쓰는 글"}`)["id"].(string)
	f.ok(f.b, "save", `{"scope":"agent","text":"B의 글 1"}`)
	f.ok(f.b, "save", `{"scope":"agent","text":"B의 글 2"}`)
	f.ok(f.other, "save", `{"scope":"user","text":"남의 글"}`)
	me, stranger := f.session(f.owner, "192.0.2.71"), f.session(f.otherOwner, "192.0.2.72")
	at := func(agent string) string { return "/home/memory?agent=" + agent }

	// The owner sees both kinds apart, with usage; search matches only the text asked for.
	data, _, _ := web(me, "GET", "/home/memory", "")
	if data["Items"] != 4.0 || data["MaxItems"] != 1000.0 || data["MaxSize"] != "1 MB" || len(data["Agents"].([]any)) != 2 || len(data["Gone"].([]any)) != 0 {
		t.Fatal("overview", data)
	}
	if got := webTexts(me, "/home/memory"); !slices.Equal(got, []string{"함께 쓰는 글 <script>"}) {
		t.Fatal("user memories", got)
	}
	if got := webTexts(me, at(f.agentA)); !slices.Equal(got, []string{"A만 쓰는 글"}) {
		t.Fatal("agent memories", got)
	}
	if got := webTexts(me, at(f.agentB)+"&q="+url.QueryEscape("글 2")); !slices.Equal(got, []string{"B의 글 2"}) {
		t.Fatal("search", got)
	}
	// The server-rendered page shows the text as text.
	expect(t, me.do("GET", "/home/memory", nil), 200, "함께 쓰는 글 &lt;script&gt;")

	// Another member's session sees none of it, learns nothing from an agent ID, and deletes nothing.
	before := f.usage(f.owner)
	if got := webTexts(stranger, "/home/memory"); !slices.Equal(got, []string{"남의 글"}) {
		t.Fatal("stranger sees", got)
	}
	for _, agent := range []string{f.agentA, "agent_unknown"} {
		if data, next, code := web(stranger, "GET", at(agent), ""); data != nil || next != "/home/memory" {
			t.Fatal("stranger reads an agent", data, next, code)
		}
	}
	for _, body := range []string{`{"agent":"","id":"` + user + `"}`, `{"agent":"` + f.agentA + `","id":"` + own + `"}`, `{"agent":"` + f.otherAgentX + `","id":"` + own + `"}`} {
		if _, next, _ := web(stranger, "POST", "/home/memory/delete", body); next != "" {
			t.Fatal("stranger deletes", body)
		}
	}
	web(stranger, "POST", "/home/memory/clear", `{"agent":"`+f.agentA+`"}`)
	anonymous := &browser{t, f.s.Handler(), "192.0.2.73", map[string]string{}}
	for _, b := range []struct{ method, path, body string }{{"GET", "/home/memory", ""}, {"POST", "/home/memory/delete", `{"agent":"","id":"` + user + `"}`}, {"POST", "/home/memory/clear", `{"agent":"` + f.agentA + `"}`}} {
		if _, _, code := web(anonymous, b.method, b.path, b.body); code != "invalid_auth" {
			t.Fatal("no session", b, code)
		}
	}
	// Without the 5-minute re-check, a wrong scope, a cross-site post or a malformed one, the owner deletes nothing either.
	if w, _ := webDo(me, "POST", "/home/memory/delete", `{"agent":"","id":"`+user+`"}`, "Sec-Fetch-Site", "cross-site"); w.Code != 403 {
		t.Fatal("cross-site delete", w.Code)
	}
	for _, body := range []string{`{"agent":"` + f.agentB + `","id":"` + user + `"}`, `{"agent":"","id":"x"}`, `{"agent":"A B","id":"` + user + `"}`} {
		if _, next, code := web(me, "POST", "/home/memory/delete", body); next != "" || code == "" {
			t.Fatal("bad delete", body, next, code)
		}
	}
	if _, next, _ := web(me, "POST", "/home/memory/clear", `{"agent":""}`); next != "" {
		t.Fatal("user memories cleared as an agent's")
	}
	recheck := func(age time.Duration) {
		f.s.mutateState(t, func(st *State) {
			st.Sessions[hashToken(me.cookies[sessionCookie])].Verified = time.Now().Add(-age)
			st.Rates = map[string][]time.Time{}
		})
	}
	recheck(reauthWindow + time.Minute)
	for path, body := range map[string]string{"delete": `{"agent":"","id":"` + user + `"}`, "clear": `{"agent":"` + f.agentA + `"}`} {
		if _, _, code := web(me, "POST", "/home/memory/"+path, body); code != "reauth_required" {
			t.Fatal("stale session", path, code)
		}
	}
	if data, _, _ := web(me, "GET", "/home/memory", ""); data["Recent"] != false || f.usage(f.owner) != before {
		t.Fatal("a refused deletion changed something", data["Recent"], f.usage(f.owner))
	}
	recheck(0)

	// What the owner deletes is gone from MCP, and nothing else is.
	if _, next, code := web(me, "POST", "/home/memory/delete", `{"agent":"","id":"`+user+`"}`); next != "/home/memory?n=deleted" {
		t.Fatal("delete", next, code)
	}
	if got := f.texts(f.b, "list", `{"scope":"user"}`); len(got) != 0 {
		t.Fatal("deleted memory still in MCP", got)
	}
	if got := f.texts(f.a, "list", `{"scope":"agent"}`); !slices.Equal(got, []string{"A만 쓰는 글"}) {
		t.Fatal("another memory changed", got)
	}
	if got := f.texts(f.other, "list", `{"scope":"user"}`); !slices.Equal(got, []string{"남의 글"}) {
		t.Fatal("another owner's memory changed", got)
	}

	// A revoked agent's memories stay listed, named while the relay still knows it, until cleared.
	gone := func() []any {
		data, _, _ := web(me, "GET", "/home/memory", "")
		return data["Gone"].([]any)
	}
	f.s.mutateState(t, func(st *State) {
		st.Agents[f.agentB].Revoked, st.Agents[f.agentB].Changed = true, time.Now()
	})
	if g := gone(); len(g) != 1 || g[0].(map[string]any)["ID"] != f.agentB || g[0].(map[string]any)["Items"] != 2.0 {
		t.Fatal("revoked agent", g)
	}
	f.s.mutateState(t, func(st *State) { delete(st.Agents, f.agentB) })
	if g := gone(); len(g) != 1 || g[0].(map[string]any)["ID"] != f.agentB {
		t.Fatal("forgotten agent", g)
	}
	_, next, _ := web(me, "POST", "/home/memory/clear", `{"agent":"`+f.agentB+`"}`)
	if next != "/home/memory?agent="+f.agentB+"&n=deleted" || len(gone()) != 0 {
		t.Fatal("clear", next, gone())
	}
	if _, next, _ = web(me, "GET", next, ""); next != "/home/memory?n=deleted" {
		t.Fatal("an emptied revoked agent's page", next)
	}
	if data, _, _ := web(me, "GET", next, ""); data["Notice"] != "메모리를 지웠습니다." {
		t.Fatal("notice", data["Notice"])
	}
	f.s.DataKeys = nil
	if data, _, _ := web(me, "GET", "/home/memory", ""); data["Off"] != true {
		t.Fatal("storage off", data)
	}
}

// One memory that cannot be opened is listed and deletable on the web, while MCP keeps refusing the page it is on.
func TestMemoryWebUnreadable(t *testing.T) {
	f, ctx := newMemoryFixture(t), context.Background()
	f.ok(f.a, "save", `{"scope":"user","text":"열리는 글"}`)
	lost := f.ok(f.a, "save", `{"scope":"agent","text":"못 여는 글"}`)["id"].(string)
	if _, err := f.s.Pool.Exec(ctx, "UPDATE memories SET agent = NULL WHERE id = $1", lost); err != nil {
		t.Fatal(err)
	}
	me := f.session(f.owner, "192.0.2.74")
	data, _, _ := web(me, "GET", "/home/memory", "")
	rows := data["Memories"].([]any)
	if len(rows) != 2 {
		t.Fatal("rows", rows)
	}
	row := rows[0].(map[string]any)
	if row["ID"] != lost || row["Unreadable"] != true || row["Text"] != "" || row["Size"] != "14 B" || rows[1].(map[string]any)["Unreadable"] != false {
		t.Fatal("unreadable row", rows)
	}
	expect(t, me.do("GET", "/home/memory", nil), 200, "열 수 없는 메모리", lost)
	if got := webTexts(me, "/home/memory?q="+url.QueryEscape("글")); !slices.Equal(got, []string{"열리는 글"}) {
		t.Fatal("search", got)
	}
	f.refused(f.a, "list", `{"scope":"user"}`, "sealed_unreadable")
	if _, next, code := web(me, "POST", "/home/memory/delete", `{"agent":"","id":"`+lost+`"}`); !strings.HasPrefix(next, "/home/memory") {
		t.Fatal("delete", next, code)
	}
	if got := f.texts(f.a, "list", `{"scope":"user"}`); !slices.Equal(got, []string{"열리는 글"}) {
		t.Fatal("after deletion", got)
	}
	// With the owner's key itself unreadable the page says so instead of calling every memory lost.
	f.s.DataKeys = dataKeys(t, "1:", 9)
	if data, _, _ := web(me, "GET", "/home/memory", ""); data["Problem"] == nil || len(data["Memories"].([]any)) != 0 {
		t.Fatal("unreadable owner key", data)
	}
}

// SAR-FILES-001-WEB: the screen counts waiting files apart from memories, and the notice speaks the recipient's language.
func TestFileWeb(t *testing.T) {
	f := newFileFixture(t)
	me, stranger := f.session(f.owner, "192.0.2.75"), f.session(f.otherOwner, "192.0.2.76")
	shows := func(b *browser, items float64, size string) {
		t.Helper()
		data, _, _ := web(b, "GET", "/home/memory", "")
		if data["Files"] != items || data["FilesSize"] != size || data["MaxFiles"] != float64(ownerFileLimit) || data["FileMax"] != "10 MB" || data["FileMinutes"] != 60.0 || data["Items"] != 0.0 {
			t.Fatal("files shown", data)
		}
	}
	shows(me, 0, "0 B")
	for locale, want := range map[string]string{"ko": "파일을 보냈습니다: ", "": "파일을 보냈습니다: ", "en": "Sent the file "} {
		f.s.mutateState(t, func(st *State) {
			st.Members[f.owner].Locale = locale
			st.Rates = map[string][]time.Time{}
			clear(st.Messages)
			for _, i := range st.Remote.Installs {
				clear(i.Inbox)
			}
		})
		id := f.sendSmall(f.a, f.agentB, "%s글.txt", make([]byte, 2048))
		notice, _, _ := f.named(f.b, "knowslink_receive", `{}`)
		if text := string(mustJSON(notice)); !strings.Contains(text, want) || !strings.Contains(text, "%s글.txt") || !strings.Contains(text, "ID: "+id) || strings.Contains(text, "%!") {
			t.Fatal("notice", locale, text)
		}
		shows(me, 1, "2 KB")
		shows(stranger, 0, "0 B")
		expect(t, me.do("GET", "/home/memory", nil), 200, "1 / 20", "2 KB")
		f.file(f.b, "ack", `{"id":"`+id+`"}`)
		shows(me, 0, "0 B")
	}
	f.s.Files.Dir = ""
	if data, _, _ := web(me, "GET", "/home/memory", ""); data["FilesOn"] != nil {
		t.Fatal("files off", data)
	}
}
