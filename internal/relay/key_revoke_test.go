// The key screen says what revoking each key ends; these checks compare the words with what the revoke really does.
package relay

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	keyOnlyText  = "이 키만 끝납니다. 이 키를 쓰던 연결은 더 주고받을 수 없고, 되돌릴 수 없습니다. 에이전트와 친구, 다른 키는 그대로입니다."
	keyAgentText = "이 키를 철회하면 에이전트 전체가 끝납니다. 원격 연결이 쓰는 키라서 이 에이전트의 다른 키와 관계도 모두 끝나며, 되돌릴 수 없습니다."
)

func TestKeyRevokeTextMatchesWhatEnds(t *testing.T) {
	for _, text := range []string{keyOnlyText, keyAgentText, notices["key-revoked"], notices["key-agent-revoked"]} {
		if text == "" || en[text] == "" {
			t.Fatalf("no English for %q", text)
		}
	}
	for _, c := range []struct {
		name          string
		remote, local int // keys of the agent
		revokeRemote  bool
	}{
		{"local key of a local agent", 0, 2, false},
		{"only key of a local agent", 0, 1, false},
		{"only key of a remote agent", 1, 0, true},
		{"remote key beside local keys", 1, 2, true},
		{"local key beside a remote key", 1, 2, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			st, _, now := textFixture()
			agent, target := "agent_a", ""
			if c.remote > 0 {
				_, install, _, _ := remoteFixture(t, st, "agent_a", now)
				agent, target = install.Agent, install.Kid
			}
			a := st.Agents[agent]
			if c.remote == 0 {
				a.Keys = map[string]*Key{}
			}
			for _, kid := range []string{"local1", "local2"}[:c.local] {
				a.Keys[kid] = &Key{Public: []byte(kid), Changed: now}
				if !c.revokeRemote {
					target = kid
				}
			}
			var row memberAgent
			for _, r := range ownAgents(st, a.Owner) {
				if r.ID == agent {
					row = r
				}
			}
			// The words right above the pressed button, in both languages.
			view := func() map[string]any {
				return map[string]any{"Title": "기존 연결", "AgentDetails": []memberAgent{row}}
			}
			w := httptest.NewRecorder()
			render(w, 200, "legacy-home", view())
			above := func(body string) string {
				body, _, ok := strings.Cut(body, `name="kid" value="`+target+`"`)
				if !ok {
					t.Fatal("no form for the key")
				}
				return body[strings.LastIndex(body, "<p>"):]
			}
			ko, english := above(w.Body.String()), above(renderEN(t, "legacy-home", view()))

			if _, err := st.operateAs("key-revoke", a.Owner, "owner", command{Agent: agent, Kid: target}, now, false); err != nil {
				t.Fatal(err)
			}
			if a.Revoked != c.revokeRemote || !a.Keys[target].Revoked {
				t.Fatal("agent ended:", a.Revoked)
			}
			for kid, k := range a.Keys {
				if kid != target && k.Revoked != a.Revoked {
					t.Errorf("key %s ended: %v, agent ended: %v", kid, k.Revoked, a.Revoked)
				}
			}
			want := keyOnlyText
			if a.Revoked {
				want = keyAgentText
			}
			if !strings.Contains(ko, want) || !strings.Contains(english, strings.ReplaceAll(en[want], "'", "&#39;")) && !strings.Contains(english, en[want]) {
				t.Errorf("the screen said %q / %q; the agent ended: %v", ko, english, a.Revoked)
			}
		})
	}
}
