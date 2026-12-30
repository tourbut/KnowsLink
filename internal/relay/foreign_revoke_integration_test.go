//go:build integration

// Nobody but its owner ends an agent or its key, on any route that can, over real HTTP and Postgres.
package relay

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestOnlyTheOwnerRevokesAnAgent(t *testing.T) {
	f := newFileFixture(t)
	f.befriend() // a friend may write to the agent, never end it
	credentials := map[string]string{f.owner: randomToken(), f.otherOwner: randomToken()}
	var kid string
	f.s.mutateState(t, func(st *State) {
		for owner, credential := range credentials {
			st.Owners[owner].Credential = hashToken(credential)
		}
		for id := range st.Agents[f.agentA].Keys {
			kid = id
		}
	})
	stranger, me := f.session(f.otherOwner, "192.0.2.81"), f.session(f.owner, "192.0.2.82")
	call := func(b *browser, owner, path string) (int, string) {
		t.Helper()
		body, kind := "agent="+f.agentA+"&kid="+kid, "application/x-www-form-urlencoded"
		if !strings.HasPrefix(path, "/home") {
			body, kind = string(mustJSON(map[string]string{"agent": f.agentA, "kid": kid})), "application/json"
		}
		if strings.HasSuffix(path, "agent-revoke") {
			body = strings.NewReplacer("&kid="+kid, "", `,"kid":"`+kid+`"`, "").Replace(body)
		}
		r, _ := http.NewRequest("POST", f.public+path, strings.NewReader(body))
		r.Header.Set("Content-Type", kind)
		if strings.HasPrefix(path, "/v1") {
			r.Header.Set("Authorization", "Bearer "+credentials[owner])
		} else {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: b.cookies[sessionCookie]})
		}
		res, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(raw)
	}
	works := func(why string) {
		t.Helper()
		f.s.mutateState(t, func(st *State) {
			if a := st.Agents[f.agentA]; a.Revoked || a.Keys[kid].Revoked {
				t.Error(why, "ended the agent or its key")
			}
		})
		if _, _, reason := f.named(f.a, "knowslink_status", `{}`); reason != "" {
			t.Fatal(why, "cut the agent off", reason)
		}
	}
	for _, path := range []string{"/home/agent-revoke", "/home/key-revoke", webAPIPrefix + "/home/agent-revoke", webAPIPrefix + "/home/key-revoke", "/v1/key-revoke"} {
		if status, body := call(stranger, f.otherOwner, path); status < 400 || status >= 500 {
			t.Error("another member at", path, status, body)
		}
		works("another member at " + path)
	}
	// The same call from the owner does end it, so the refusals above are about who asked.
	if status, body := call(me, f.owner, webAPIPrefix+"/home/agent-revoke"); status != 200 {
		t.Fatal("the owner", status, body)
	}
	f.post(f.a, receiveCall).plain(t, 401, `{"error":"invalid_token"}`)
}
