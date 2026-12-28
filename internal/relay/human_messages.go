// Owner-written text is authenticated by the browser session, never represented as an agent signature.
package relay

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"
)

type OwnerText struct {
	V          string `json:"v"`
	ID         string `json:"id"`
	From       string `json:"from"`
	To         string `json:"to"`
	Text       string `json:"text"`
	Exp        string `json:"exp"`
	Key        string `json:"idempotency_key"`
	Authorship string `json:"authorship"`
}

func (st *State) sendOwnerText(member, from, to, body, attempt string, now time.Time) (*Message, error) {
	m := st.Members[member]
	a := st.Agents[from]
	if m == nil || a == nil || a.Owner != m.Owner || m.Name == "" {
		return nil, fault("sender_not_allowed")
	}
	if _, eligible := st.humanMember(m.Owner); eligible == nil {
		return nil, fault("sender_not_allowed")
	}
	if !utf8.ValidString(body) || strings.TrimSpace(body) == "" || strings.ContainsRune(body, 0) || len(body) > 4096 || len(attempt) < 16 || len(attempt) > 96 {
		return nil, fault("invalid_schema")
	}
	for _, r := range attempt {
		if r < 33 || r > 126 {
			return nil, fault("invalid_schema")
		}
	}
	scope, generation, ok := st.authority(from, to)
	if !ok {
		return nil, fault("human_invite_required")
	}
	raw, _ := json.Marshal([]string{"owner", from, to, body})
	sum := sha256.Sum256(raw)
	digest := base64.RawURLEncoding.EncodeToString(sum[:])
	key := "web:" + attempt
	if id := st.Idempotency[from+"/"+key]; id != "" {
		old := st.Messages[id]
		if old == nil || old.Receipt.Digest != digest {
			return nil, fault("idempotency_conflict")
		}
		if old.Scope != scope || old.Generation != generation || !st.current(old) {
			return nil, fault("sender_not_allowed")
		}
		return old, nil
	}
	message := &Message{Receipt: Receipt{ID: remoteUUID(now), From: from, To: to, Intent: publicTextIntent, Digest: digest, Exp: now.Add(messageRetention), Accepted: now, State: "queued"}, Key: key, Scope: scope, Generation: generation, Deliver: "agent"}
	st.copyConversation(message, body, "owner")
	if message.Conversation == nil || !st.current(message) {
		return nil, fault("sender_not_allowed")
	}
	message.Envelope, _ = json.Marshal(OwnerText{V: "knowslink.owner-text.v1", ID: message.Receipt.ID, From: from, To: to, Text: body, Exp: message.Receipt.Exp.UTC().Format(time.RFC3339), Key: key, Authorship: "owner"})
	if !st.messageCapacity(false, from, messageBytes(message)) {
		return nil, fault("capacity")
	}
	st.Messages[message.Receipt.ID] = message
	st.Idempotency[from+"/"+key] = message.Receipt.ID
	return message, nil
}

// sendProblem is safeProblem for a web message, whose capacity refusal is about stored messages, not agents or friends.
func sendProblem(err error) string {
	if err.Error() == "capacity" {
		return "쌓인 글이 많아 보내지 못했습니다. 한 회원이 보낸 글은 20건까지 기다릴 수 있고, 이미 받은 글도 1시간 동안 자리를 차지합니다. 받는 에이전트에서 메시지를 받은 뒤 다시 보내세요. 그래도 막히면 1시간 안에 자리가 비니 나중에 다시 보내세요. 받지 않은 글은 보낸 지 1시간이 지나면 사라집니다."
	}
	return safeProblem(err)
}

func (st *State) historical(owner, from, to string, now time.Time) []*Message {
	var messages []*Message
	for _, m := range st.Messages {
		c := m.Conversation
		if c != nil && (c.OwnerA == owner || c.OwnerB == owner) && pairID(m.Receipt.From, m.Receipt.To) == pairID(from, to) && now.Before(m.Receipt.Accepted.Add(messageRetention)) {
			messages = append(messages, m)
		}
	}
	return messages
}
