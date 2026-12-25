// The first message of a new user: a friend is reached and shown by the friend's name, and one receive brings all that wait.
package relay

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRemoteFriendName(t *testing.T) {
	st, keys, now := textFixture()
	_, i, _, _ := remoteFixture(t, st, "agent_b", now)
	for agent, name := range map[string]string{"agent_a": "민지", "agent_c": "Bob"} {
		st.Pairs[pairID(agent, i.Agent)] = &Pair{A: agent, B: i.Agent, State: "active", Generation: 1}
		st.Agents[agent].Name = "내 에이전트 1" // the default name, the same for every new user
		st.Members[agent].Issuer, st.Members[agent].Name = googleIssuer, name
	}
	to := func(name string) (string, remoteChoice) { return st.remotePeer(i.Agent, name) }
	if a, c := to(" 민지 "); a != "agent_a" || c != nil {
		t.Fatal("friend name", a, c)
	}
	if _, c := to("내 에이전트 1"); c["state"] != "peer_ambiguous" || !strings.Contains(string(mustJSON(c)), `"friend":"민지"`) {
		t.Fatal("candidates do not say whose they are", c)
	}
	// Another friend's agent that takes the friend's name must not take the text.
	st.Agents["agent_c"].Name = "민지"
	if a, c := to("민지"); a != "" || c["state"] != "peer_ambiguous" {
		t.Fatal("impostor took the text", a, c)
	}
	if _, err := st.ingestPublicText("agent_a", signedText(firstID, "agent_a", i.Agent, "remote-friend-key-1", "", "hi", now.Add(time.Minute), keys["agent_a"]), now); err != nil {
		t.Fatal(err)
	}
	v, err := st.remoteTool(i, "knowslink_receive", nil, now)
	if err != nil || v.(map[string]any)["senders"].(map[string]map[string]string)[firstID]["friend"] != "민지" {
		t.Fatal("sender's friend name", v, err)
	}
	// The owner's own agents carry no friend name.
	st.Agents["agent_a"].Owner = st.Agents[i.Agent].Owner
	if name := st.friendName(i.Agent, "agent_a"); name != "" {
		t.Fatal("own agent shown as a friend", name)
	}
}

func TestRemoteReceiveTakesAllWaiting(t *testing.T) {
	st, keys, now := textFixture()
	_, i, _, _ := remoteFixture(t, st, "agent_b", now)
	st.Pairs[pairID("agent_a", i.Agent)] = &Pair{A: "agent_a", B: i.Agent, State: "active", Generation: 1}
	send := func(n int, text string) {
		t.Helper()
		id := fmt.Sprintf("019b0000-0000-7000-8000-%012d", n)
		if _, err := st.ingestPublicText("agent_a", signedText(id, "agent_a", i.Agent, fmt.Sprintf("remote-drain-key-%03d", n), "", text, now.Add(time.Minute), keys["agent_a"]), now); err != nil {
			t.Fatal(n, err)
		}
	}
	receive := func() (texts []string, more bool) {
		t.Helper()
		v, err := st.remoteTool(i, "knowslink_receive", nil, now)
		if err != nil {
			t.Fatal(err)
		}
		for _, raw := range v.(map[string]any)["messages"].([]json.RawMessage) {
			e, err := parsePublicText(raw)
			if err != nil {
				t.Fatal(err)
			}
			texts = append(texts, e.Text[:1])
		}
		_, more = v.(map[string]any)["next"]
		return texts, more
	}
	for n, text := range []string{"1", "2", "3"} {
		send(n+1, text)
	}
	if texts, more := receive(); strings.Join(texts, "") != "123" || more {
		t.Fatal("one call left messages waiting", texts, more)
	}
	// Long texts stop at inboxBytes and the answer says so; acknowledging them lets the rest come.
	for n := 4; n <= 15; n++ {
		send(n, "L"+strings.Repeat("x", 4000))
	}
	texts, more := receive()
	if len(texts) >= 15 || !more {
		t.Fatal("no size limit", len(texts), more)
	}
	i.Inbox = map[string]json.RawMessage{}
	if rest, more := receive(); len(texts)+len(rest) != 15 || more {
		t.Fatal("rest", len(texts), len(rest), more)
	}
}
