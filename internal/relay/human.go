// Human friendships authorize current endpoints; historical text copies never grant transport or execution authority.
package relay

import (
	"crypto/hmac"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Friend struct {
	ID, A, B, Inviter, State       string
	NameA, NameB                   string
	Generation                     int64
	Exp                            time.Time
	BlockA, BlockB, SuppressLegacy bool
	// CodeTail is the requester's own trimmed input, reduced at send time to codeTail; "" marks a request made
	// before the tail was kept. The full code and the target's current code are never stored here.
	CodeTail string
	// Held marks a request kept from a receiver at the receive limit: the receiver keeps seeing this earlier ended
	// state, or no row at all ("-"). "" is a row both sides see.
	Held string `json:",omitempty"`
	// HeldFrom and HeldTail keep the earlier row's direction for that receiver (F-R1); "" in older data shows it incoming.
	HeldFrom string `json:",omitempty"`
	HeldTail string `json:",omitempty"`
}

type ConversationCopy struct {
	OwnerA, OwnerB, PersonA, PersonB, AgentA, AgentB string
	Text, Authorship                                 string
}

func validName(raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 40 {
		return name, false
	}
	if strings.IndexFunc(name, forbiddenNameRune) >= 0 || generatedAgentID.MatchString(shownName(name)) {
		return name, false
	}
	return name, true
}

func forbiddenNameRune(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
}

// nameRefusal explains a rejected name and keeps only the visible characters for the person to review; it never saves.
func nameRefusal(raw string) (problem, kept string) {
	if strings.IndexFunc(strings.TrimSpace(raw), forbiddenNameRune) < 0 {
		if generatedAgentID.MatchString(shownName(strings.TrimSpace(raw))) {
			return "에이전트 ID 형식(agent_와 16진수 22자)은 이름으로 쓸 수 없습니다. 다른 이름을 입력하세요.", raw
		}
		if !utf8.ValidString(raw) {
			return "이름에 읽을 수 없는 글자가 있습니다. 보이는 글자로 1–40자를 입력하세요.", raw
		}
		return "이름이 비어 있거나 40자보다 깁니다. 1–40자로 다시 입력하세요.", raw // validName trims first, so edge newlines/tabs are not the fault.
	}
	kept = strings.Map(func(r rune) rune {
		if forbiddenNameRune(r) {
			return -1
		}
		return r
	}, raw)
	return "이름에 줄바꿈·제어 문자·방향 제어 문자는 쓸 수 없습니다. 보이는 글자로 1–40자를 입력하세요.", kept
}

// shownName is a display name as the adapters' shownLabel shows it: no control, format, unassigned, private-use or
// default-ignorable characters, at most 80. validName lets format characters such as U+200B through.
func shownName(raw string) string {
	out := []rune{}
	for _, r := range raw {
		if len(out) < 80 && unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Z) &&
			!unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) {
			out = append(out, r)
		}
	}
	return string(out)
}

func agentName(a *Agent) string {
	if a == nil || a.Name == "" {
		return "이름 없는 에이전트"
	}
	return a.Name
}

func (st *State) humanMember(owner string) (string, *Member) {
	for id, m := range st.Members {
		if m.Owner == owner && m.Active && (m.Issuer == emailIssuer || m.Issuer == googleIssuer) && st.Owners[owner] != nil && st.Owners[owner].Active {
			return id, m
		}
	}
	return "", nil
}

func (st *State) migrateHuman() error {
	if st.HumanModel > 1 || st.HumanModel < 0 {
		return fault("unavailable")
	}
	if st.Friends == nil {
		st.Friends = map[string]*Friend{}
	}
	if st.HumanModel == 1 {
		return nil
	}
	for _, p := range st.Pairs {
		if p.State == "pending" {
			p.State = "expired"
		}
	}
	for _, m := range st.Members {
		// Existing members must explicitly opt into all of their own endpoints.
		m.SelfConnect = false
		if m.FriendCode == "" {
			m.FriendCode = randomToken()
		}
	}
	st.HumanModel = 1
	return nil
}

// authority returns a disjoint source plus generation, so accepting a friendship cannot revive an old pair's gate.
func (st *State) authority(from, to string) (string, int64, bool) {
	a, b := st.Agents[from], st.Agents[to]
	if a == nil || b == nil || a.Revoked || b.Revoked || from == to {
		return "", 0, false
	}
	oa, ob := st.Owners[a.Owner], st.Owners[b.Owner]
	if oa == nil || ob == nil || !oa.Active || !ob.Active {
		return "", 0, false
	}
	for _, m := range st.Members {
		if (m.Owner == a.Owner || m.Owner == b.Owner) && (m.Issuer == emailIssuer || m.Issuer == googleIssuer) && !m.Active {
			return "", 0, false
		}
	}
	ia, ma := st.humanMember(a.Owner)
	ib, mb := st.humanMember(b.Owner)
	if ma != nil && mb != nil {
		if ia == ib && ma.SelfConnect {
			return "self:" + ia, 1, true
		}
		if f := st.Friends[pairID(ia, ib)]; f != nil {
			if f.BlockA || f.BlockB {
				return "", 0, false
			}
			if f.State == "active" {
				return "friend:" + f.ID, f.Generation, true
			}
			if f.SuppressLegacy {
				return "", 0, false
			}
		}
	}
	p := st.Pairs[pairID(from, to)]
	if p == nil || p.State != "active" {
		return "", 0, false
	}
	return "", p.Generation, true
}

func (st *State) sweepFriends(now time.Time) {
	for _, f := range st.Friends {
		if f.State == "pending" && !now.Before(f.Exp) {
			f.State = "expired"
		}
	}
}

// requestFriend gives every code outcome the same public response; no target information escapes before acceptance.
func (st *State) requestFriend(id, code string, now time.Time) {
	m := st.Members[id]
	if m == nil || m.Name == "" {
		return
	}
	_, eligible := st.humanMember(m.Owner)
	if eligible == nil {
		return
	}
	target := ""
	for other, peer := range st.Members {
		if other != id && peer.Name != "" && peer.FriendCode != "" && hmac.Equal([]byte(peer.FriendCode), []byte(code)) {
			if _, p := st.humanMember(peer.Owner); p != nil {
				target = other
			}
		}
	}
	// An indistinguishable outgoing placeholder prevents the request list becoming a code-existence oracle.
	placeholder := "undisclosed:" + hashToken(code)
	if target == "" {
		target = placeholder
	}
	key := pairID(id, target)
	old := st.Friends[key]
	if old != nil && (old.A == id && old.BlockA || old.B == id && old.BlockB) {
		// The requester's own block is known to them; their request goes to the code's placeholder row.
		target = placeholder
		key = pairID(id, target)
		old = st.Friends[key]
	}
	// One requester row per code (U4 CONNECT-VISUAL 결정): a blocked or full target reuses its pair row as a request
	// the target never sees, so row count, order and generation match an unknown code's placeholder row.
	hidden := old != nil && (old.BlockA || old.BlockB)
	open := func(f *Friend) bool { return f.State == "pending" || f.State == "blocked-pending" && now.Before(f.Exp) }
	if old != nil && (old.State == "active" || open(old) && (old.State == "pending" || old.Inviter == id)) {
		return // a repeat looks like a repeat of any still-pending request
	}
	legacy := st.Friends[pairID(id, placeholder)]
	if target == placeholder {
		legacy = nil
	}
	if legacy != nil && open(legacy) {
		return // a placeholder row stored before the one-row rule still answers for this code until it ends
	}
	theirs := 0
	for _, f := range st.Friends {
		if f.State == "pending" && (f.A == target || f.B == target) && f.Inviter != target {
			theirs++
		}
	}
	if st.friendsFull(id, now) != "" || (old == nil && legacy == nil && len(st.Friends) >= 20000) {
		return
	}
	seen, from, tail := "-", "", "" // what the receiver sees of this row now; kept while the request is held from them
	if old != nil {
		if seen, from, tail = old.Held, old.HeldFrom, old.HeldTail; seen == "" {
			seen = map[bool]string{true: "removed", false: old.State}[old.State == "blocked-pending"]
			from, tail = old.Inviter, old.CodeTail
		}
	}
	if old == nil && legacy != nil {
		// An ended placeholder from before the one-row rule becomes this code's pair row with its ID and generation.
		delete(st.Friends, pairID(id, placeholder))
		legacy.A, legacy.B, old = id, target, legacy
		st.Friends[key] = old
	}
	if old == nil {
		old = &Friend{ID: randomToken()[:22], A: id, B: target}
		st.Friends[key] = old
	}
	old.Generation++
	old.Inviter, old.State, old.Exp, old.CodeTail, old.Held, old.HeldFrom, old.HeldTail = id, "pending", now.Add(24*time.Hour), codeTail(code), "", "", ""
	if hidden || theirs >= 10 {
		old.State = "blocked-pending" // the requester sees pending until Exp; the target sees no new request
	}
	if !hidden && theirs >= 10 {
		old.Held, old.HeldFrom, old.HeldTail = seen, from, tail
	}
	if a := st.Members[old.A]; a != nil {
		old.NameA = a.Name
	}
	if b := st.Members[old.B]; b != nil {
		old.NameB = b.Name
	}
}

// friendsFull is requestFriend's cap that does not depend on the code: "mine" when the requester's own open requests
// are full, "service" when the service's friendships or open requests are, else "". The remote consent screen checks
// it to say why a request was not sent; neither answer depends on the target.
func (st *State) friendsFull(id string, now time.Time) string {
	active, pending, mine := 0, 0, 0
	for _, f := range st.Friends {
		if f.State == "active" {
			active++
		}
		if f.State == "pending" || f.State == "blocked-pending" && now.Before(f.Exp) {
			pending++
			if f.Inviter == id {
				mine++
			}
		}
	}
	switch {
	case mine >= 10:
		return "mine" // tidying one's own sent requests frees this cap, so it is the one to name
	case active >= 400 || pending >= 200:
		return "service"
	}
	return ""
}

// codeTail keeps the last four characters of the requester's input, or "?" when that tail is not plain code text.
// Every outcome (existing, unknown, blocked, own code) stores the same shape, so the row is no existence oracle.
func codeTail(code string) string {
	runes := []rune(code)
	if len(runes) < 4 {
		return "?"
	}
	tail := string(runes[len(runes)-4:])
	for _, r := range tail {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return "?"
		}
	}
	return tail
}

// CodeLabel is the requester-only O-NM-03 label for a request row.
func (f humanFriend) CodeLabel() string {
	switch {
	case f.CodeTail == "":
		return "이전 요청"
	case f.CodeTail == "?":
		return "입력한 코드 형식 다름"
	}
	return "입력한 코드 …" + f.CodeTail
}

func (st *State) friendByID(id, publicID string) *Friend {
	for _, f := range st.Friends {
		if f.ID == publicID && (f.A == id || f.B == id) {
			return f
		}
	}
	return nil
}

func (st *State) decideFriend(id, publicID, decision string, generation int64, now time.Time) error {
	f := st.friendByID(id, publicID)
	// Unblock is guarded by the member's own block flag; the blocker's page never carries the row's generation.
	if f == nil || f.Generation != generation && decision != "unblock" {
		return fault("sender_not_allowed")
	}
	switch decision {
	case "accept":
		for _, endpoint := range []string{f.A, f.B} {
			m := st.Members[endpoint]
			if m == nil || m.Name == "" {
				return fault("sender_not_allowed")
			}
			if _, eligible := st.humanMember(m.Owner); eligible == nil {
				return fault("sender_not_allowed")
			}
		}
		if f.Inviter == id || f.BlockA || f.BlockB || (f.State != "pending" && f.State != "active") || (f.State == "pending" && !now.Before(f.Exp)) {
			return fault("sender_not_allowed")
		}
		if f.State == "active" {
			return nil
		}
		active, ca, cb := 0, 0, 0
		for _, other := range st.Friends {
			if other.State == "active" {
				active++
				if other.A == f.A || other.B == f.A {
					ca++
				}
				if other.A == f.B || other.B == f.B {
					cb++
				}
			}
		}
		if active >= 400 || ca >= 20 || cb >= 20 {
			return fault("capacity")
		}
		f.State = "active"
	case "deny", "cancel":
		open := f.State == "pending" || decision == "cancel" && f.State == "blocked-pending" && now.Before(f.Exp)
		if !open || (decision == "cancel") != (f.Inviter == id) {
			return fault("sender_not_allowed")
		}
		f.State = map[string]string{"deny": "denied", "cancel": "cancelled"}[decision]
	case "remove":
		if f.State != "active" {
			return fault("sender_not_allowed")
		}
		f.State, f.SuppressLegacy = "removed", true
	case "block":
		// Blocking a received pending request is never shown to the requester as an action (U4 차단, O-NM-03).
		// A request held from this receiver blocks the same way, so the requester cannot tell it was held (F-R2).
		pending := (f.State == "pending" || f.State == "blocked-pending" && now.Before(f.Exp)) && f.Inviter != id
		f.State, f.SuppressLegacy = "removed", true
		if pending {
			f.State = "blocked-pending"
		}
		if id == f.A {
			f.BlockA = true
		} else {
			f.BlockB = true
		}
	case "unblock":
		if id == f.A {
			if !f.BlockA {
				return fault("sender_not_allowed")
			}
			f.BlockA = false
		} else {
			if !f.BlockB {
				return fault("sender_not_allowed")
			}
			f.BlockB = false
		}
	default:
		return fault("invalid_schema")
	}
	st.sweep(now)
	return nil
}

func (st *State) copyConversation(m *Message, body, authorship string) {
	a, b := st.Agents[m.Receipt.From], st.Agents[m.Receipt.To]
	_, ma := st.humanMember(a.Owner)
	_, mb := st.humanMember(b.Owner)
	if ma == nil || mb == nil {
		return
	}
	m.Conversation = &ConversationCopy{OwnerA: a.Owner, OwnerB: b.Owner, PersonA: ma.Name, PersonB: mb.Name, AgentA: agentName(a), AgentB: agentName(b), Text: body, Authorship: authorship}
}

func shortID(id string) string {
	if len(id) > 8 {
		return fmt.Sprintf("%x", []byte(hashToken(id))[:4])
	}
	return id
}
