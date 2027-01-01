//go:build integration && browser

// SCORE-BOOST-018: the React app members use (KNOWSLINK_WEB_UI=1) shows stored text as text in a real Chromium.
package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type webUIPage struct {
	Path     string
	Text     string
	Injected int
	Ran      bool
	CSP      []string
	Cards    map[string]*string
	Focus    string
	Seen     []string
	Opened   map[string]*string
}

// Every payload marks the elements it would make with data-xss and, if it ran, sets window.__x.
func TestWebUIBrowserKeepsTextAsText(t *testing.T) {
	chrome := os.Getenv("TEST_BROWSER")
	if chrome == "" {
		t.Fatal("TEST_BROWSER must name a Chromium executable")
	}
	dist := filepath.Join("..", "..", "web", "dist")
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		t.Fatalf("built web app missing (%v): run npm run build in web", err)
	}
	long := `합성 <script data-xss>__x=1</script><img src=x data-xss onerror=__x=1><svg data-xss onload=__x=1></svg> 끝`
	// Names keep to the 40-character name rule.
	friendName, nameA, nameB := `<img src=x data-xss onerror=__x=1>`, `<svg data-xss onload=__x=1>`, `<script data-xss>__x=1</script>`
	for _, n := range []string{friendName, nameA, nameB} {
		if _, ok := validName(n); !ok {
			t.Fatalf("name rule refuses %q", n)
		}
	}
	f := newMemoryFixture(t)
	f.s.WebUI = os.DirFS(dist)
	payload, _ := json.Marshal(long)
	f.ok(f.a, "save", `{"scope":"user","text":`+string(payload)+`}`)
	fresh, stale := randomToken(), randomToken()
	f.s.mutateState(t, func(st *State) {
		now := time.Now()
		st.Members[f.owner].Name, st.Members[f.owner].Locale, st.Members[f.owner].SelfConnect = "합성 회원", "ko", true
		st.Members[f.otherOwner].Name = friendName
		for _, id := range []string{f.owner, f.otherOwner} {
			st.Members[id].FriendCode, st.Members[id].Issuer = randomToken(), emailIssuer // the friend flow needs signed-in members
		}
		st.Agents[f.agentA].Name, st.Agents[f.agentB].Name = nameA, nameB
		st.Sessions[hashToken(fresh)] = &Session{f.owner, now, now, now}
		st.Sessions[hashToken(stale)] = &Session{f.owner, now, now, now.Add(-reauthWindow - time.Minute)}
		st.requestFriend(f.owner, st.Members[f.otherOwner].FriendCode, now)
		fr := st.Friends[pairID(f.owner, f.otherOwner)]
		if e := st.decideFriend(f.otherOwner, fr.ID, "accept", fr.Generation, now); e != nil {
			t.Fatal(e)
		}
	})
	h := f.s.Handler()
	me := &browser{t, h, "192.0.2.74", map[string]string{sessionCookie: fresh}}
	conversation := "/home/conversation?from=" + f.agentA + "&to=" + f.agentB
	expect(t, me.do("POST", "/home/conversation/send", url.Values{"from": {f.agentA}, "to": {f.agentB}, "text": {long}, "attempt": {"webui-browser-0001"}}), 303)

	server := httptest.NewTLSServer(h)
	defer server.Close()
	rules := fmt.Sprintf("MAP relay.example 127.0.0.1:%d", server.Listener.Addr().(*net.TCPAddr).Port)
	cardA, cardB := "agent-"+f.agentA, "agent-"+f.agentB
	type visit struct {
		URL    string   `json:"url"`
		Cookie string   `json:"cookie"`
		Wait   string   `json:"wait"`
		Cards  []string `json:"cards,omitempty"`
		Open   []string `json:"open,omitempty"`
	}
	cards := []string{cardA, cardB}
	visits := []visit{
		{blackboxOrigin + conversation, fresh, long, nil, nil},
		{blackboxOrigin + "/home/memory", fresh, long, nil, nil},
		{blackboxOrigin + "/home/friends", fresh, friendName, nil, nil},
		{blackboxOrigin + "/home/agents", fresh, nameB, cards, nil},
		{blackboxOrigin + "/home/agents#revoke-" + f.agentA, fresh, nameB, cards, []string{"revoke-" + f.agentA, "에이전트 철회"}},
		{blackboxOrigin + "/home/agents#revoke-" + f.agentA, stale, nameB, cards, []string{"revoke-" + f.agentA, "에이전트 철회"}},
	}
	plan, _ := json.Marshal(visits)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "node", "testdata/webui_browser.mjs", chrome, rules, t.TempDir(), string(plan)).Output()
	var got struct {
		Pages []webUIPage
		Error string
	}
	if json.Unmarshal(out, &got) != nil || err != nil || got.Error != "" || len(got.Pages) != len(visits) {
		t.Fatalf("browser run: %v %s %d pages", err, got.Error, len(got.Pages))
	}
	for i, p := range got.Pages {
		// Astryx Code adds its syntax-colour <style> itself and CSP refuses it; no payload carries a style.
		p.CSP = slices.DeleteFunc(p.CSP, func(v string) bool { return v == "style-src-elem inline" })
		// Text as text, no element made from it, nothing run or refused by CSP (CSP alone would hide a broken escape).
		if !strings.Contains(p.Text, visits[i].Wait) || p.Injected != 0 || p.Ran || len(p.CSP) != 0 {
			t.Errorf("%s: shown %v, injected %d, ran %v, csp %q", p.Path, strings.Contains(p.Text, visits[i].Wait), p.Injected, p.Ran, p.CSP)
		}
	}
	for _, n := range []string{nameA, nameB} {
		if !strings.Contains(got.Pages[0].Text, n) || !strings.Contains(got.Pages[3].Text, n) {
			t.Errorf("agent name %q not shown as text", n)
		}
	}
	card := func(page int, id string) string {
		if c := got.Pages[page].Cards[id]; c != nil {
			return *c
		}
		t.Fatalf("page %d has no %s", page, id)
		return ""
	}
	// SCORE-BOOST-019: the revoke section stays closed even on the re-check's return, so one stray click revokes nothing;
	// the return lands on that agent's card, and one click on its revoke section shows the button (or the re-check).
	if strings.Contains(card(3, cardA), "이 에이전트 철회") || strings.Contains(card(3, cardB), "이 에이전트 철회") {
		t.Error("revoke section open without the return hash")
	}
	if strings.Contains(card(4, cardA), "이 에이전트 철회") || strings.Contains(card(4, cardB), "이 에이전트 철회") {
		t.Error("re-checked return must keep every revoke section closed")
	}
	if strings.Contains(card(5, cardA), "로그인 다시 확인") || strings.Contains(card(5, cardA), "이 에이전트 철회") || strings.Contains(card(5, cardB), "로그인 다시 확인") {
		t.Error("a stale session's return must keep the revoke section closed")
	}
	for _, i := range []int{4, 5} {
		p := got.Pages[i]
		if p.Focus != "revoke-"+f.agentA || !slices.Contains(p.Seen, cardA) {
			t.Errorf("page %d: return must focus and show agent A's card, focus %q, seen %v", i, p.Focus, p.Seen)
		}
	}
	opened := func(page int) string {
		if c := got.Pages[page].Opened[cardA]; c != nil {
			return *c
		}
		return ""
	}
	if !strings.Contains(opened(4), "이 에이전트 철회") || !strings.Contains(opened(5), "로그인 다시 확인") || strings.Contains(opened(5), "이 에이전트 철회") {
		t.Error("one click on the revoke section must show the revoke button, or the re-check for a stale session")
	}
	f.s.mutateState(t, func(st *State) {
		if st.Agents[f.agentA].Revoked || st.Agents[f.agentB].Revoked {
			t.Error("opening the page revoked an agent")
		}
	})
}
