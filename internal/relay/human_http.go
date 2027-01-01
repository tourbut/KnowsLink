// Session-only person, friendship and conversation pages share existing origin, rate and authorization boundaries.
package relay

import (
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type humanAgent struct{ ID, Name, Client, Status, Short string }
type humanFriend struct {
	ID, Name, State, Exp string
	Generation           int64
	Incoming             bool
	CodeTail             string // only on the requester's own sent/ended request rows (O-NM-03)
}
type humanConversation struct{ ID, Name, FromName, ToName, State, URL string }
type humanMessage struct{ ID, Author, Agent, Short, Text, When, State, Authorship string }

func humanAgentView(id string, a *Agent) humanAgent {
	client := a.Client
	if client == "" {
		client = "Node 22 로컬 클라이언트"
	}
	status := "연결 필요"
	if activeKeys(a) > 0 {
		status = "등록됨"
	}
	if a.Revoked {
		status = "철회"
	}
	return humanAgent{ID: id, Name: agentName(a), Client: client, Status: status, Short: shortID(id)}
}

func (st *State) humanAgents(owner string) []humanAgent {
	agents := []humanAgent{}
	for id, a := range st.Agents {
		if a.Owner == owner && !a.Revoked {
			agents = append(agents, humanAgentView(id, a))
		}
	}
	sort.Slice(agents, func(i, j int) bool { return agents[i].ID < agents[j].ID })
	return distinguish(agents)
}

// distinguish widens a colliding short discriminator to the full ID so agents shown together never look alike.
func distinguish(agents []humanAgent) []humanAgent {
	for i := range agents {
		for _, other := range agents {
			if agents[i].ID != other.ID && agents[i].Short == shortID(other.ID) {
				agents[i].Short = agents[i].ID
				break
			}
		}
	}
	return agents
}

// visibleAgent names an agent only for its owner or a current friend; it never reads a stranger's profile.
func (st *State) visibleAgent(owner, id string) humanAgent {
	if a := st.Agents[id]; a != nil && (a.Owner == owner || st.friendsNow(owner, a.Owner)) {
		return humanAgentView(id, a)
	}
	return humanAgent{ID: id, Name: "확인할 수 없는 에이전트"}
}

func (st *State) friendsNow(ownerA, ownerB string) bool {
	ia, ma := st.humanMember(ownerA)
	ib, mb := st.humanMember(ownerB)
	if ma == nil || mb == nil {
		return false
	}
	f := st.Friends[pairID(ia, ib)]
	return f != nil && f.State == "active" && !f.BlockA && !f.BlockB
}

func conversationURL(from, to string) string {
	return "/home/conversation?from=" + url.QueryEscape(from) + "&to=" + url.QueryEscape(to)
}

func (s *Service) humanRoutes(mux *http.ServeMux) {
	for _, path := range []string{"name", "friends", "agents", "account", "new", "conversation"} {
		mux.HandleFunc("GET /home/"+path, s.humanPage(path))
	}
	mux.HandleFunc("GET /home/friends/{id}", s.humanPage("friend"))
	mux.HandleFunc("GET /home/legacy", s.legacyHomePage)
	mux.HandleFunc("GET /home/memory", s.memoryScreen)
	mux.HandleFunc("POST /home/memory/delete", s.memoryAction(false))
	mux.HandleFunc("POST /home/memory/clear", s.memoryAction(true))
	for _, path := range []string{"profile", "agent-name", "friends/request", "friends/decision", "friend-code", "self-connect", "conversation/send", "language", "grant-create", "grant-revoke", "routine-set", "routine-remove", "claude-routine-set", "claude-routine-switch", "claude-routine-remove"} {
		mux.HandleFunc("POST /home/"+path, s.humanAction(path))
	}
}

// actionNotices say what an action that is hard to undo did, on the screen it leads back to.
var actionNotices = map[string]string{
	"revoked":     "에이전트를 철회했습니다. 이 에이전트의 키와 새 전달 권한이 끝났습니다.",
	"routine-off": "도착 알림을 해제했습니다. 저장한 URL과 key를 지웠습니다.",
	"claude-off":  "예약 작업 부르기를 지웠습니다. 저장한 주소와 토큰도 지웠습니다.",
	"code":        "새 친구 코드를 받았습니다. 이제 이 코드를 공유하세요.",
	"accept":      "친구 요청을 수락했습니다. 이제 서로 대화할 수 있습니다.",
	"deny":        "친구 요청을 거절했습니다.",
	"cancel":      "보낸 친구 요청을 취소했습니다.",
	"remove":      "친구를 해제했습니다. 다시 연결하려면 새 친구 요청과 수락이 필요합니다.",
	"block":       "차단했습니다. 서로 친구 요청과 메시지를 보낼 수 없습니다.",
	"unblock":     "차단을 해제했습니다. 다시 연결하려면 새 친구 요청과 수락이 필요합니다.",
}

func (st *State) humanView(id string, session *Session, path string, r *http.Request, now time.Time) (map[string]any, error) {
	m := st.Members[id]
	lang := pageLang(r, m)
	v := map[string]any{"Title": "대화", "Section": "conversations", "Name": m.Name, "Masked": maskEmail(m.Email), "Code": m.FriendCode, "SelfConnected": m.SelfConnect, "Recent": now.Sub(session.Verified) < reauthWindow, "Attempt": randomToken(), "From": humanAgent{}, "To": humanAgent{}, "Lang": lang, "LangUnsaved": !validLang(m.Locale)}
	switch r.URL.Query().Get("n") {
	case "requested":
		v["Notice"] = "요청을 보냈습니다. 가능한 요청은 상대가 확인할 수 있습니다."
	case "language":
		v["Notice"] = "언어를 저장했습니다. 다음 화면부터 이 언어로 표시합니다."
	case "routine":
		v["Notice"] = "도착 알림 설정을 바꿨습니다."
	case "grant":
		v["Notice"] = "사전 승인을 바꿨습니다."
	default:
		v["Notice"] = actionNotices[r.URL.Query().Get("n")]
	}
	own := st.humanAgents(m.Owner)
	v["Own"] = own
	friends, requests := []humanFriend{}, []humanFriend{}
	for _, f := range st.Friends {
		if f.A != id && f.B != id {
			continue
		}
		peer := f.A
		if peer == id {
			peer = f.B
		}
		name := "요청 대기"
		incoming, tail := f.Inviter != id, f.CodeTail
		held := incoming && f.Held != ""
		if held && f.HeldFrom == id {
			incoming, tail = false, f.HeldTail // the full receiver keeps seeing its own earlier sent request (F-R1)
		}
		if incoming {
			name = f.NameA
			if peer == f.B {
				name = f.NameB
			}
		}
		if f.State == "active" {
			if p := st.Members[peer]; p != nil {
				if _, eligible := st.humanMember(p.Owner); eligible != nil {
					name = p.Name
				}
			}
		}
		state := f.State
		blockedByMe := f.A == id && f.BlockA || f.B == id && f.BlockB
		switch {
		case blockedByMe:
			state = "blocked"
		case held && f.Held == "-":
			continue // a request held at the receive limit is never shown to its receiver
		case held:
			state = f.Held
		case f.State == "blocked-pending" && incoming:
			state = "removed"
		case f.State == "blocked-pending":
			// The recipient blocked this pending request: the requester sees an unanswered request until its deadline.
			state = "pending"
			if !now.Before(f.Exp) {
				state = "expired"
			}
		case (f.BlockA || f.BlockB) && (f.State == "active" || f.State == "removed"):
			state = "removed"
		}
		entry := humanFriend{ID: f.ID, Name: name, State: state, Generation: f.Generation, Incoming: incoming, Exp: clock(f.Exp)}
		if state == "blocked" {
			entry.Generation = 0 // a later request from the blocked person must not show on the blocker's page
		}
		if !incoming && (state == "pending" || state == "denied" || state == "cancelled" || state == "expired") {
			entry.CodeTail = tail
		}
		if state == "active" {
			friends = append(friends, entry)
		} else {
			requests = append(requests, entry)
		}
	}
	sort.Slice(friends, func(i, j int) bool { return friends[i].ID < friends[j].ID })
	sort.Slice(requests, func(i, j int) bool { return requests[i].ID < requests[j].ID })
	v["Friends"], v["Requests"] = friends, requests
	pending := 0
	for _, g := range st.gateRows(m.Owner, now) {
		if g.State == "pending" {
			pending++
		}
	}
	v["PendingGates"] = pending
	for _, p := range st.Pairs {
		a, b := st.Agents[p.A], st.Agents[p.B]
		if a != nil && a.Owner == m.Owner || b != nil && b.Owner == m.Owner {
			v["Legacy"] = true
		}
	}
	conversations := []humanConversation{}
	seen := map[string]bool{}
	messages := []*Message{}
	for _, msg := range st.Messages {
		c := msg.Conversation
		if c != nil && (c.OwnerA == m.Owner || c.OwnerB == m.Owner) && now.Before(msg.Receipt.Accepted.Add(messageRetention)) {
			messages = append(messages, msg)
		}
	}
	sort.Slice(messages, func(i, j int) bool { return messages[i].Receipt.Accepted.After(messages[j].Receipt.Accepted) })
	for _, msg := range messages {
		key := pairID(msg.Receipt.From, msg.Receipt.To)
		if seen[key] {
			continue
		}
		seen[key] = true
		c := msg.Conversation
		from, to, person, fa, ta := msg.Receipt.From, msg.Receipt.To, c.PersonB, c.AgentA, c.AgentB
		if c.OwnerA != m.Owner {
			from, to, person, fa, ta = to, from, c.PersonA, c.AgentB, c.AgentA
		}
		if c.OwnerA == c.OwnerB {
			person = tr(lang, "내 에이전트")
		}
		conversations = append(conversations, humanConversation{ID: key, Name: person, FromName: fa, ToName: ta, State: humanTransport(msg.Receipt.State), URL: conversationURL(from, to)})
	}
	v["Conversations"] = conversations
	if path == "home" || path == "agents" {
		// The home overview and the agent screen both show each agent's connection state and last use.
		resume := map[string]agentResume{}
		for _, a := range own {
			resume[a.ID] = st.agentResume(a.ID, now)
		}
		v["Resume"], v["Usage"] = resume, st.agentUsage(own, now, lang)
	}
	switch path {
	case "home":
		v["Title"] = "홈"
	case "name":
		v["Title"], v["Next"] = "내 이름", nameNext(r)
	case "account":
		v["Title"], v["Section"] = "설정", "account"
	case "agents":
		v["Title"], v["Section"] = "에이전트", "agents"
		// The chosen host and start only steer the guide text; nothing about them is stored or treated as progress.
		v["Choices"], v["Start"] = useChoices, "first"
		for _, c := range useChoices {
			if c.ID == r.URL.Query().Get("use") {
				v["Use"] = c.ID
			}
		}
		if r.URL.Query().Get("start") == "continue" {
			v["Start"] = "continue"
		}
		sent := 0
		for _, f := range requests {
			if !f.Incoming && f.State == "pending" {
				sent++
			}
		}
		v["SentRequests"] = sent
		// M-01: keyless attempts and agents needing a name come first; an empty list hides its whole section.
		unnamed := []humanAgent{}
		for _, a := range own {
			if st.Agents[a.ID].Name == "" {
				unnamed = append(unnamed, a)
			}
		}
		v["Attempts"], v["Unnamed"], v["NewName"] = st.ownAttempts(m.Owner), unnamed, st.defaultName(m.Owner, "", pageLang(r, m))
		v["Grants"], v["GrantKinds"] = st.ownGrants(m.Owner, now, lang), grantKinds
		v["Routines"] = st.routineViews(own, now, lang)
		v["ClaudeRoutines"], v["ClaudeGuard"] = st.claudeViews(own, now, lang), claudeGuard()
	case "friends":
		v["Title"], v["Section"] = "친구", "friends"
	case "friend", "new":
		v["Title"] = "새 대화"
		peerID := r.URL.Query().Get("peer")
		if path == "friend" {
			peerID = r.PathValue("id")
			v["Title"], v["Section"] = "친구", "friends"
		}
		if peerID == "self" {
			if m.SelfConnect {
				v["Agents"] = own
			}
		} else if peerID != "" {
			f := st.friendByID(id, peerID)
			if f == nil || f.State != "active" || f.BlockA || f.BlockB {
				return nil, fault("sender_not_allowed")
			}
			peer := f.A
			if peer == id {
				peer = f.B
			}
			p := st.Members[peer]
			if p == nil {
				return nil, fault("sender_not_allowed")
			}
			if _, eligible := st.humanMember(p.Owner); eligible == nil {
				return nil, fault("sender_not_allowed")
			}
			v["Peer"] = humanFriend{ID: f.ID, Name: p.Name, State: f.State, Generation: f.Generation}
			v["Agents"] = st.humanAgents(p.Owner)
			if path == "friend" {
				v["Title"] = p.Name + " — 친구"
			}
		}
	case "conversation":
		from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
		history := st.historical(m.Owner, from, to, now)
		a, b := st.Agents[from], st.Agents[to]
		_, _, allowed := st.authority(from, to)
		canSend := allowed && a != nil && a.Owner == m.Owner && b != nil && activeKeys(b) > 0
		if !canSend && len(history) == 0 {
			return nil, fault("sender_not_allowed")
		}
		sort.Slice(history, func(i, j int) bool { return history[i].Receipt.Accepted.Before(history[j].Receipt.Accepted) })
		if canSend {
			v["From"], v["To"] = humanAgentView(from, a), humanAgentView(to, b)
			_, peer := st.humanMember(b.Owner)
			if peer != nil && b.Owner != m.Owner {
				v["Peer"] = humanFriend{Name: peer.Name}
			}
		} else {
			last := history[len(history)-1]
			c := last.Conversation
			fa, ta, person := c.AgentA, c.AgentB, c.PersonB
			if last.Receipt.From != from {
				fa, ta, person = c.AgentB, c.AgentA, c.PersonA
			}
			v["From"], v["To"] = humanAgent{ID: from, Name: fa, Short: shortID(from)}, humanAgent{ID: to, Name: ta, Short: shortID(to)}
			if c.OwnerA != c.OwnerB {
				v["Peer"] = humanFriend{Name: person}
			}
		}
		rows := []humanMessage{}
		for _, msg := range history {
			c := msg.Conversation
			auth := c.Authorship
			if auth == "owner" && c.OwnerA != m.Owner {
				auth = "상대가 작성"
			}
			rows = append(rows, humanMessage{ID: msg.Receipt.ID, Author: c.PersonA, Agent: c.AgentA, Short: shortID(msg.Receipt.From), Text: c.Text, When: humanClock(msg.Receipt.Accepted, now, lang), State: humanTransport(msg.Receipt.State), Authorship: auth})
		}
		v["Title"], v["Messages"], v["CanSend"], v["ConversationID"] = "대화", rows, canSend, pairID(from, to)
		if attempt := r.URL.Query().Get("attempt"); len(attempt) >= 16 && len(attempt) <= 96 {
			v["Attempt"] = attempt
			if message := st.Messages[st.Idempotency[from+"/web:"+attempt]]; message != nil && message.Conversation != nil && message.Conversation.OwnerA == m.Owner && message.Receipt.To == to {
				v["Notice"] = "이 발송은 이미 접수됐습니다. 대화에서 전달 상태를 확인하세요."
				v["Text"] = message.Conversation.Text
			}
		}
	}
	return v, nil
}

// usage is how an agent is connected now and when it last made an authenticated request; only its owner sees it.
type usage struct{ Via, When string }

func (st *State) agentUsage(own []humanAgent, now time.Time, lang string) map[string]usage {
	out := map[string]usage{}
	for _, h := range own {
		a, remote := st.Agents[h.ID], st.remoteKids(h.ID, now)
		local := false
		for kid, k := range a.Keys {
			local = local || !k.Revoked && !remote[kid]
		}
		u := usage{Via: "연결 없음", When: tr(lang, "기록 없음")}
		switch {
		case local && len(remote) > 0:
			u.Via = "로컬·원격"
		case local:
			u.Via = "로컬"
		case len(remote) > 0:
			u.Via = "원격"
		}
		if !a.Used.IsZero() {
			u.When = humanClock(a.Used, now, lang)
		}
		out[h.ID] = u
	}
	return out
}

func humanTransport(state string) string {
	switch state {
	case "queued", "leased":
		return "pending"
	case "delivered":
		return "delivered"
	case "failed:expired":
		return "expired"
	}
	return "failed"
}

// humanClock is the short D04 conversation time in KST for both languages; only the words change, never the instant.
func humanClock(t, now time.Time, lang string) string {
	t, now = t.In(kst), now.In(kst)
	day, today, year := "1월 2일 ", "오늘 ", "2006년 1월 2일 "
	if lang == "en" {
		day, today, year = "Jan 2, ", "Today ", "Jan 2, 2006, "
	}
	prefix := t.Format(day)
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		prefix = today
	} else if t.Year() != now.Year() {
		prefix = t.Format(year)
	}
	if lang == "en" {
		return prefix + t.Format("3:04 PM")
	}
	part := "오전 "
	if t.Hour() >= 12 {
		part = "오후 "
	}
	return prefix + part + t.Format("3:04")
}

// nameNext is where a person was going when asked to sign in or for a name: the friends page, or "" for home. Any other
// value reads as "", so a form never sends them to an address from the URL.
func nameNext(r *http.Request) string {
	if r.FormValue("next") == "friends" {
		return "friends"
	}
	return ""
}

// reauthScreens are the screens of ours a re-check leads back to, with the place on them. The older management screen
// (/home/legacy) is left out: a re-check asked there goes home. A refusal page names the refused action's screen.
var reauthScreens = regexp.MustCompile(`^/home/(agents(#(add-agent|grants|routines|claude-routines|revoke-[a-z][a-z0-9_:-]*))?|memory(\?agent=[a-z][a-z0-9_:-]*)?|account#security)$`)

// returnTo is the screen a re-check was asked from, or "". Only the listed screens are accepted, so a form or a link
// can never turn the re-check into a redirect to another address.
func returnTo(r *http.Request) string {
	return listedScreen(r.FormValue("next"))
}

// listedScreen is the address itself when it is one of reauthScreens, else "".
func listedScreen(address string) string {
	if len(address) <= 200 && reauthScreens.MatchString(address) {
		return address
	}
	return ""
}

// signInNext is the next value the e-mail sign-in steps carry along: the friends page's or a re-check's.
func signInNext(r *http.Request) string {
	if next := nameNext(r); next != "" {
		return next
	}
	return returnTo(r)
}

func (s *Service) humanPage(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			id, session, e := s.memberHit(w, st, r, now)
			if e != nil {
				return nil, e
			}
			if st.Members[id].Name == "" && path != "name" {
				if path == "friends" {
					return "/home/name?next=friends", nil
				}
				return "/home/name", nil
			}
			v, e := st.humanView(id, session, path, r, now)
			if e == nil && path == "agents" {
				v["RoutineOff"] = s.Sealer == nil
			}
			return v, e
		})
		if err != nil {
			if err.Error() == "invalid_auth" {
				expired(w, r)
				return
			}
			v = refusal{status: statusFor(err), problem: safeProblem(err)}
		}
		switch result := v.(type) {
		case refusal:
			if path == "friend" {
				refusedTo(w, "친구", result, "/home/friends")
			} else {
				refused(w, "대화", result)
			}
		case string:
			http.Redirect(w, r, result, 303)
		default:
			render(w, 200, "human-"+path, result.(map[string]any))
		}
	}
}

func (s *Service) humanAction(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		parseErr := r.ParseForm()
		v, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			decision := r.FormValue("decision")
			id, session, e := s.memberHit(w, st, r, now)
			if e != nil {
				return nil, e
			}
			if parseErr != nil {
				return refusal{status: 422, problem: "입력을 확인하세요."}, nil
			}
			m := st.Members[id]
			fail := func(e error) (any, error) { return refusal{status: statusFor(e), problem: safeProblem(e)}, nil }
			switch path {
			case "profile":
				name, ok := validName(r.FormValue("name"))
				if !ok {
					problem, kept := nameRefusal(r.FormValue("name"))
					return map[string]any{"Title": "내 이름", "Name": kept, "Problem": problem, "Next": nameNext(r)}, nil
				}
				m.Name = name
				if nameNext(r) == "friends" {
					return "/home/friends", nil
				}
				return "/home", nil
			case "agent-name":
				a := st.Agents[r.FormValue("agent")]
				name, ok := validName(r.FormValue("name"))
				if a == nil || a.Owner != m.Owner || a.Revoked {
					return fail(fault("sender_not_allowed"))
				}
				if !ok {
					view, e := st.humanView(id, session, "agents", r, now)
					if e != nil {
						return fail(e)
					}
					problem, kept := nameRefusal(r.FormValue("name"))
					view["FormTemplate"], view["FormStatus"], view["Problem"], view["EditID"], view["EditName"] = "human-agents", 422, problem, r.FormValue("agent"), kept
					return view, nil
				}
				a.Name = name
				return "/home/agents", nil
			case "friend-code":
				m.FriendCode = randomToken()
				return "/home/friends?n=code#my-code", nil // the code is issued and shared from the friends screen
			case "language":
				// Saving changes only the member's own locale (U3); the browser cookie of a later anonymous visitor is untouched.
				if l := r.FormValue("lang"); validLang(l) {
					m.Locale = l
					return "/home/account?n=language#language", nil
				}
				view, e := st.humanView(id, session, "account", r, now)
				if e != nil {
					return fail(e)
				}
				view["FormTemplate"], view["FormStatus"], view["Problem"] = "human-account", 422, "지원하지 않는 언어입니다. 저장된 설정은 그대로입니다. 한국어 또는 English를 선택하세요."
				return view, nil
			case "grant-create", "grant-revoke":
				// Only this owner session makes a grant: no agent route exists, and a model's confirmed:true never reaches here (S2).
				// Revoking stays open without the re-check (D05). A refusal re-renders this screen with the reason at the top.
				var e error
				switch {
				case path == "grant-revoke":
					e = st.revokeGrant(m.Owner, r.FormValue("grant"))
				case now.Sub(session.Verified) >= reauthWindow:
					e = fault("reauth_required")
				case r.FormValue("consent") != "yes":
					e = fault("grant_consent")
				default:
					if e = st.createGrant(m.Owner, r.FormValue("from"), r.FormValue("to"), r.FormValue("kind"), now); e != nil && e.Error() == "sender_not_allowed" {
						e = fault("grant_pair")
					}
				}
				if e == nil {
					return "/home/agents?n=grant#grants", nil
				}
				view, ve := st.humanView(id, session, "agents", r, now)
				if ve != nil {
					return fail(e)
				}
				status := statusFor(e)
				if e.Error() == "reauth_required" || e.Error() == "sender_not_allowed" {
					status = 403
				}
				view["FormTemplate"], view["FormStatus"], view["Problem"] = "human-agents", status, safeProblem(e)
				view["Reason"] = e.Error() // the web API answers this code; the page shows only the problem
				view["Advanced"] = true    // the web app opens its collapsed advanced area, where this form lives
				view["GrantFrom"], view["GrantTo"], view["GrantKind"] = r.FormValue("from"), r.FormValue("to"), r.FormValue("kind")
				return view, nil
			case "routine-set", "routine-remove", "claude-routine-set", "claude-routine-switch", "claude-routine-remove":
				// Only this owner session changes a routine, within the 5-minute re-check; switching a claude.ai task off
				// needs none. A refusal re-renders this screen with the reason at the top, so a missed re-check never
				// looks like a silent success.
				agent, off := r.FormValue("agent"), path == "claude-routine-switch" && r.FormValue("on") != "yes"
				var e error
				switch {
				case !off && now.Sub(session.Verified) >= reauthWindow:
					e = fault("reauth_required")
				case path == "routine-remove":
					e = st.removeRoutine(m.Owner, agent)
				case path == "claude-routine-remove":
					e = st.removeClaudeRoutine(m.Owner, agent)
				case path == "claude-routine-switch":
					e = st.switchClaudeRoutine(m.Owner, agent, !off, now)
				case r.FormValue("consent") != "yes":
					e = fault("routine_consent")
				case path == "claude-routine-set" && r.FormValue("guard") != "yes":
					// The server cannot see the task's repository; it only insists the owner confirmed choosing it.
					e = fault("claude_guard")
				case path == "claude-routine-set":
					e = st.setClaudeRoutine(s.Sealer, m.Owner, agent, r.FormValue("url"), r.FormValue("key"), now)
				default:
					e = st.setRoutine(s.Sealer, m.Owner, agent, r.FormValue("url"), r.FormValue("key"), now)
				}
				if e == nil && path == "claude-routine-remove" {
					return "/home/agents?n=claude-off#claude-routines", nil
				}
				if e == nil && path == "routine-remove" {
					return "/home/agents?n=routine-off#routines", nil
				}
				if e == nil && strings.HasPrefix(path, "claude-") {
					return "/home/agents?n=routine#claude-routines", nil
				}
				if e == nil {
					return "/home/agents?n=routine#routines", nil
				}
				view, ve := st.humanView(id, session, "agents", r, now)
				if ve != nil {
					return fail(e)
				}
				status := statusFor(e)
				if e.Error() == "reauth_required" || e.Error() == "sender_not_allowed" {
					status = 403
				}
				view["FormTemplate"], view["FormStatus"], view["Problem"], view["RoutineOff"] = "human-agents", status, safeProblem(e), s.Sealer == nil
				view["Reason"], view["Advanced"] = e.Error(), true
				return view, nil
			case "self-connect":
				if r.FormValue("consent") != "yes" {
					return fail(fault("invalid_schema"))
				}
				if _, eligible := st.humanMember(m.Owner); eligible == nil {
					return fail(fault("sender_not_allowed"))
				}
				m.SelfConnect = true
				return "/home/new?peer=self", nil
			case "friends/request":
				// Codes are random values: only surrounding whitespace is removed, never case or Unicode folding.
				code := strings.TrimSpace(r.FormValue("code"))
				problem, field := "", ""
				if code == "" {
					problem, field = "친구 코드가 비어 있습니다. 친구에게 받은 코드를 붙여 넣으세요.", "friend-code"
				} else if r.FormValue("consent") != "yes" {
					problem, field = "연결 범위에 동의하지 않아 친구 요청을 보내지 않았습니다. 범위를 읽고 동의하면 동의란을 고른 뒤 다시 보내세요.", "friend-consent"
				}
				if problem != "" {
					view, e := st.humanView(id, session, "friends", r, now)
					if e != nil {
						return fail(e)
					}
					view["FormTemplate"], view["FormStatus"], view["Problem"], view["Invalid"], view["RequestCode"] = "human-friends", 422, problem, field, r.FormValue("code")
					return view, nil
				}
				st.requestFriend(id, code, now)
				return "/home/friends?n=requested", nil
			case "friends/decision":
				g, e := strconv.ParseInt(r.FormValue("generation"), 10, 64)
				if e != nil {
					return fail(fault("invalid_schema"))
				}
				if decision == "accept" && r.FormValue("consent") != "yes" {
					return fail(fault("invalid_schema"))
				}
				if e = st.decideFriend(id, r.FormValue("friend"), decision, g, now); e != nil {
					return fail(e)
				}
				return "/home/friends?n=" + decision, nil // decideFriend accepts only the decisions actionNotices names
			case "conversation/send":
				from, to := r.FormValue("from"), r.FormValue("to")
				_, e := st.sendOwnerText(id, from, to, r.FormValue("text"), r.FormValue("attempt"), now)
				if e != nil {
					q := url.Values{"from": {from}, "to": {to}}
					copyR := r.Clone(r.Context())
					copyR.URL = &url.URL{RawQuery: q.Encode()}
					view, ve := st.humanView(id, session, "conversation", copyR, now)
					if ve != nil {
						return fail(e)
					}
					view["FormTemplate"], view["Problem"], view["Text"], view["Attempt"], view["FormStatus"] = "human-conversation", sendProblem(e), r.FormValue("text"), r.FormValue("attempt"), statusFor(e)
					return view, nil
				}
				return conversationURL(from, to), nil
			}
			return fail(fault("invalid_schema"))
		})
		if err != nil {
			if err.Error() == "invalid_auth" {
				expired(w, r)
			} else if path == "language" {
				// The chosen language applies to this failure screen only; the saved value did not change.
				if l := r.FormValue("lang"); validLang(l) {
					w.Header().Set("Content-Language", l)
				}
				refusedTo(w, "설정", refusal{status: 503, problem: "언어를 저장하지 못했습니다. 이전 설정이 그대로입니다. 잠시 뒤 다시 시도하세요."}, "/home/account#language")
			} else {
				refused(w, "대화", refusal{status: 503, problem: safeProblem(err)})
			}
			return
		}
		switch result := v.(type) {
		case refusal:
			if strings.HasPrefix(path, "friends/") {
				refusedTo(w, "친구", result, "/home/friends")
			} else {
				refused(w, "대화", result)
			}
		case string:
			http.Redirect(w, r, result, 303)
		case map[string]any:
			template := "human-name"
			status := 422
			if name, ok := result["FormTemplate"].(string); ok {
				template = name
				status = result["FormStatus"].(int)
			}
			render(w, status, template, result)
		}
	}
}
