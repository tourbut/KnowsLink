//go:build integration

// Revoking a key on the real routes: the words before and after the press match what ended, for an agent that has a
// remote key and local ones.
package relay

import (
	"net/url"
	"testing"
	"time"
)

func TestKeyRevokeScreenSaysWhatEnded(t *testing.T) {
	f := newFileFixture(t)
	var remote string
	f.s.mutateState(t, func(st *State) {
		a := st.Agents[f.agentA]
		for kid := range a.Keys {
			remote = kid
		}
		for _, kid := range []string{"local1", "local2"} {
			a.Keys[kid] = &Key{Public: []byte(kid), Changed: time.Now()}
		}
	})
	me := f.session(f.owner, "192.0.2.82")
	alive := func(agent bool, kids map[string]bool) {
		t.Helper()
		f.s.mutateState(t, func(st *State) {
			a := st.Agents[f.agentA]
			if a.Revoked == agent {
				t.Error("agent alive:", !a.Revoked)
			}
			for kid, want := range kids {
				if a.Keys[kid].Revoked == want {
					t.Errorf("key %s alive: %v", kid, !want)
				}
			}
		})
	}
	expect(t, me.do("GET", "/home/legacy", nil), 200, keyOnlyText, keyAgentText, "이 키와 에이전트 철회: "+remote, "이 키 철회: local1")
	expect(t, me.do("GET", webAPIPrefix+"/home/legacy", nil), 200, `"Kid":"`+remote+`"`, `"EndsAgent":true`, `"EndsAgent":false`)

	w := me.do("POST", "/home/key-revoke", url.Values{"agent": {f.agentA}, "kid": {"local1"}})
	expect(t, w, 303)
	if to := w.Header().Get("Location"); to != "/home/legacy?n=key-revoked#agents" {
		t.Fatal("after the local key", to)
	}
	alive(true, map[string]bool{"local1": false, "local2": true, remote: true})
	expect(t, me.do("GET", "/home/legacy?n=key-revoked", nil), 200, "이 키를 쓰던 연결만 끝났습니다")

	w = me.do("POST", "/home/key-revoke", url.Values{"agent": {f.agentA}, "kid": {remote}})
	expect(t, w, 303)
	if to := w.Header().Get("Location"); to != "/home/legacy?n=key-agent-revoked#agents" {
		t.Fatal("after the remote key", to)
	}
	alive(false, map[string]bool{"local2": false, remote: false})
	expect(t, me.do("GET", "/home/legacy?n=key-agent-revoked", nil), 200, "에이전트 전체도 끝났습니다")
}
