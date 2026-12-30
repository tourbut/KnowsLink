// Member pages run verified login, sessions, logout, and the self-owner home without owner Basic auth or SSH.
package relay

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var kst = time.FixedZone("KST", 9*60*60)

var notices = map[string]string{
	"logout":            "로그아웃했습니다. 연결한 에이전트의 키와 자격은 그대로입니다.",
	"all":               "모든 브라우저에서 로그아웃했습니다. 연결한 에이전트의 키와 자격은 그대로입니다.",
	"expired":           "세션이 끝났습니다. 다시 로그인하세요.",
	"key-revoked":       "키를 철회했습니다. 이 키를 쓰던 연결만 끝났습니다.",
	"key-agent-revoked": "키를 철회했고 에이전트 전체도 끝났습니다. 이 에이전트의 다른 키와 관계도 모두 끝났으며, 되돌릴 수 없습니다.",
}

func readCookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}
func setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

// render picks the template set of the response language (set by browserLang, then memberHit) and translates the
// handler-made title, problem and notice; untranslated text stays Korean.
func render(w http.ResponseWriter, status int, name string, v map[string]any) {
	lang, pages := responseLang(w), memberPages
	if lang == "en" {
		pages = memberPagesEN
	}
	for _, key := range []string{"Title", "Problem", "Notice"} {
		if s, ok := v[key].(string); ok {
			v[key] = tr(lang, s)
		}
	}
	if w.Header().Get(langSavedHeader) != "" {
		w.Header().Del(langSavedHeader)
		v["LangSaved"] = true
	}
	if w.Header().Get(langUnsavedHeader) != "" {
		w.Header().Del(langUnsavedHeader)
		if n, _ := v["Notice"].(string); n == "" {
			v["Notice"] = tr(lang, "이 브라우저에 언어를 저장하지 못했습니다. 선택한 언어는 이 화면에만 적용됩니다.")
		}
	}
	if api := apiOf(w); api != nil {
		api.view(status, name, v)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = pages.ExecuteTemplate(w, name, v)
}
func clock(t time.Time) string { return t.In(kst).Format("2006-01-02 15:04:05 KST") }
func (s *Service) startView(problem string) map[string]any {
	return map[string]any{"Title": "서비스 안내와 시작하기", "Problem": problem, "Google": s.Google != nil, "EmailLogin": s.Mail != nil}
}
func limited(retry time.Time) string {
	return "요청이 많습니다. " + clock(retry) + " 이후 다시 시도하세요."
}

func (s *Service) memberRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", s.startPage)
	mux.HandleFunc("GET /lang/{code}", s.setLang)
	mux.HandleFunc("GET /privacy", s.policyPage("privacy"))
	mux.HandleFunc("GET /terms", s.policyPage("terms"))
	mux.HandleFunc("POST /auth/google", func(w http.ResponseWriter, r *http.Request) { s.googleStart(w, r, false) })
	mux.HandleFunc("GET /auth/google/callback", s.googleCallback)
	mux.HandleFunc("POST /auth/start", s.authStart)
	mux.HandleFunc("GET /auth/verify", s.verifyPage)
	mux.HandleFunc("POST /auth/verify", s.authVerify)
	mux.HandleFunc("POST /auth/reauth", s.authReauth)
	mux.HandleFunc("POST /auth/logout", s.logout(false))
	mux.HandleFunc("POST /auth/logout-all", s.logout(true))
	mux.HandleFunc("GET /home", s.humanPage("home"))
	mux.HandleFunc("GET /home/gates/{id}", s.gatePage(sessionOwner))
	mux.HandleFunc("POST /home/gates/{id}", s.gateDecision(sessionOwner))
	mux.HandleFunc("POST /home/gates/{id}/deny", s.gateDecision(sessionOwner))
}

func (s *Service) startPage(w http.ResponseWriter, r *http.Request) {
	v := s.startView("")
	v["Notice"], v["Next"] = notices[r.URL.Query().Get("n")], nameNext(r)
	if token := readCookie(r, sessionCookie); token != "" {
		if _, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			id, _, err := st.session(token, now)
			if err == nil {
				memberLang(w, r, st.Members[id])
			}
			return nil, err
		}); err == nil {
			v["Authenticated"] = true
		} else if err.Error() == "invalid_auth" {
			setCookie(w, sessionCookie, "", -1)
			v["Notice"] = notices["expired"]
		}
	}
	render(w, 200, "start", v)
}

type started struct {
	Pending, Code, Email string
	Retry                time.Time
	Invalid, Limited     bool
}

// deliverCode sends outside the state lock; a failed send keeps its spent budget and drops the unsent code.
func (s *Service) deliverCode(w http.ResponseWriter, r *http.Request, st started) {
	err := fault("mail_unconfigured")
	if s.Mail != nil {
		err = s.Mail(r.Context(), st.Email, "KnowsLink 확인 코드", "KnowsLink 확인 코드: "+st.Code+"\n\n이 코드는 10분 동안 한 번만 쓸 수 있습니다.\n요청하지 않았다면 이 메일을 무시하세요. 코드를 다른 사람에게 알려주지 마세요.\n")
	}
	if err != nil {
		log.Printf("verification mail not sent: %v", err)
		_, _ = s.transaction(context.WithoutCancel(r.Context()), func(state *State, _ time.Time) (any, error) {
			delete(state.Challenges, hashToken(st.Pending))
			return nil, nil
		})
		v := s.startView("확인 메일을 보내지 못했습니다. 로그인되지 않았습니다. 1분 뒤 다시 요청하세요.")
		v["Email"] = st.Email
		render(w, 503, "start", v)
		return
	}
	setCookie(w, pendingCookie, st.Pending, int(codeTTL/time.Second))
	next := "/auth/verify"
	if to := signInNext(r); to != "" {
		next += "?next=" + url.QueryEscape(to)
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Service) authStart(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	raw := r.PostFormValue("email")
	email, valid := NormalizeEmail(raw)
	ip := s.clientIP(r)
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		if !valid {
			return started{Invalid: true}, nil
		}
		pending, code, retry, ok := st.startChallenge(email, ip, now)
		return started{pending, code, email, retry, false, !ok}, nil
	})
	if err != nil {
		render(w, 503, "start", s.startView("일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요."))
		return
	}
	result := value.(started)
	v := s.startView("")
	v["Email"], v["Next"] = raw, signInNext(r)
	switch {
	case result.Limited:
		v["Problem"] = limited(result.Retry)
		render(w, 429, "start", v)
	case result.Invalid:
		v["Problem"] = "이메일 주소 형식이 올바르지 않습니다. 이름 없이 주소 하나만 입력하세요."
		render(w, 422, "start", v)
	default:
		s.deliverCode(w, r, result)
	}
}

func (s *Service) verifyPage(w http.ResponseWriter, r *http.Request) {
	pending := readCookie(r, pendingCookie)
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		if c := st.Challenges[hashToken(pending)]; pending != "" && c != nil && now.Before(c.Exp) {
			return c, nil
		}
		return nil, nil
	})
	if err != nil {
		render(w, 503, "start", s.startView("일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요."))
		return
	}
	c, _ := value.(*Challenge)
	if c == nil {
		render(w, 410, "start", s.startView("확인 코드가 만료되었거나 더 이상 쓸 수 없습니다. 새 코드를 요청하세요."))
		return
	}
	render(w, 200, "verify", map[string]any{"Title": "확인 코드 입력", "Masked": maskEmail(c.Email), "Email": c.Email, "Exp": clock(c.Exp), "Here": "/auth/verify", "Next": signInNext(r)})
}

type verified struct {
	verifyResult
	Email, Exp string
}

func (s *Service) authVerify(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	pending, code := readCookie(r, pendingCookie), strings.TrimSpace(r.PostFormValue("code"))
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		v := verified{}
		if c := st.Challenges[hashToken(pending)]; pending != "" && c != nil {
			v.Email, v.Exp = c.Email, clock(c.Exp)
		}
		v.verifyResult = st.verifyChallenge(pending, code, readCookie(r, sessionCookie), now)
		return v, nil
	})
	if err != nil {
		render(w, 503, "start", s.startView("일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요."))
		return
	}
	result := value.(verified)
	again := map[string]any{"Title": "확인 코드 입력", "Masked": maskEmail(result.Email), "Email": result.Email, "Exp": result.Exp, "Here": "/auth/verify", "Next": signInNext(r)}
	switch {
	case result.Problem == "wrong":
		again["Problem"] = "코드가 맞지 않습니다. 남은 시도: " + strconv.Itoa(result.Remaining) + "회."
		render(w, 401, "verify", again)
	case result.Problem == "expired":
		setCookie(w, pendingCookie, "", -1)
		render(w, 401, "start", s.startView("확인 코드가 만료되었거나 더 이상 쓸 수 없습니다. 새 코드를 요청하세요."))
	case result.Problem == "capacity":
		setCookie(w, pendingCookie, "", -1)
		render(w, 503, "start", s.startView("현재 신규 가입을 받을 수 없습니다. 이미 가입한 회원은 로그인할 수 있습니다."))
	case result.Problem != "":
		setCookie(w, pendingCookie, "", -1)
		render(w, 403, "start", s.startView("이 계정으로는 로그인할 수 없습니다."))
	default:
		setCookie(w, pendingCookie, "", -1)
		setCookie(w, sessionCookie, result.Session, int(sessionAbsolute/time.Second))
		next := "/home"
		if nameNext(r) == "friends" {
			next = "/home/friends"
		}
		if readReceiptDraft(r, time.Now()).Member != "" {
			next = "/home/receipts#receipt-form"
		}
		if back := returnTo(r); back != "" {
			next = back
		}
		http.Redirect(w, r, next, http.StatusSeeOther)
	}
}

func expired(w http.ResponseWriter, r *http.Request) {
	setCookie(w, sessionCookie, "", -1)
	if api := apiOf(w); api != nil {
		api.fail(401, "invalid_auth", tr(responseLang(w), notices["expired"]), nil)
		return
	}
	next := "/?n=expired"
	if r.URL.Path == "/home/friends" { // the page the connection steps link to
		next += "&next=friends"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// memberHit resolves the browser session and sets the member's response language.
// boundedHTTP has already spent the request budget (PS-11) before any handler runs.
func (s *Service) memberHit(w http.ResponseWriter, st *State, r *http.Request, now time.Time) (string, *Session, error) {
	id, session, err := st.session(readCookie(r, sessionCookie), now)
	if err == nil {
		memberLang(w, r, st.Members[id])
	}
	return id, session, err
}

func (s *Service) legacyHomePage(w http.ResponseWriter, r *http.Request) {
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, session, err := s.memberHit(w, st, r, now)
		if err != nil {
			return nil, err
		}
		m := st.Members[id]
		pairs := []memberPair{}
		for _, p := range st.Pairs {
			if a, b := st.Agents[p.A], st.Agents[p.B]; (a != nil && a.Owner == m.Owner) || (b != nil && b.Owner == m.Owner) {
				v := memberPair{Pair: p, Incoming: st.Agents[p.Recipient] != nil && st.Agents[p.Recipient].Owner == m.Owner}
				v.MineAgent, v.PeerAgent = st.visibleAgent(m.Owner, v.Mine()), st.visibleAgent(m.Owner, v.Peer())
				pairs = append(pairs, v)
			}
		}
		// Received invites first, then sent, connected, and ended relationships (D04 R-11).
		rank := func(p memberPair) int {
			switch {
			case p.State == "pending" && p.Incoming:
				return 0
			case p.State == "pending":
				return 1
			case p.State == "active":
				return 2
			}
			return 3
		}
		sort.Slice(pairs, func(i, j int) bool {
			if ri, rj := rank(pairs[i]), rank(pairs[j]); ri != rj {
				return ri < rj
			}
			return pairID(pairs[i].A, pairs[i].B) < pairID(pairs[j].A, pairs[j].B)
		})
		gates := st.gateRows(m.Owner, now)
		details, incoming, pending := ownAgents(st, m.Owner), 0, 0
		// Pair rows reuse the widened discriminators of the agent list so colliding own agents stay distinct.
		shorts := map[string]string{}
		for _, a := range details {
			shorts[a.ID] = a.Short
		}
		for i := range pairs {
			if short := shorts[pairs[i].MineAgent.ID]; short != "" {
				pairs[i].MineAgent.Short = short
			}
		}
		for _, p := range pairs {
			if p.State == "pending" && p.Incoming {
				incoming++
			}
		}
		for _, g := range gates {
			if g.State == "pending" {
				pending++
			}
		}
		return map[string]any{"Title": "기존 연결", "Masked": maskEmail(m.Email), "Member": id, "Absolute": clock(session.Created.Add(sessionAbsolute)),
			"Recent": now.Sub(session.Verified) < reauthWindow, "AgentDetails": details, "Pairs": pairs, "Gates": gates, "Notice": notices[r.URL.Query().Get("n")],
			"IncomingInvites": incoming, "PendingGates": pending}, nil
	})
	if err != nil {
		if err.Error() == "invalid_auth" {
			expired(w, r)
			return
		}
		render(w, 503, "start", s.startView("일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요."))
		return
	}
	if v, ok := value.(refusal); ok {
		refused(w, "내 에이전트", v)
		return
	}
	render(w, 200, "legacy-home", value.(map[string]any))
}

func (s *Service) authReauth(w http.ResponseWriter, r *http.Request) {
	value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, _, err := st.session(readCookie(r, sessionCookie), now)
		if err != nil {
			return nil, err
		}
		return st.Members[id].Issuer == googleIssuer, nil
	})
	if err != nil && err.Error() != "invalid_auth" {
		refused(w, "내 에이전트", refusal{503, "일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요.", false, false})
		return
	}
	if err == nil && value.(bool) {
		s.googleStart(w, r, true)
		return
	}
	ip := s.clientIP(r)
	value, err = s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
		id, _, err := s.memberHit(w, st, r, now)
		if err != nil {
			return nil, err
		}
		email := st.Members[id].Email
		pending, code, retry, ok := st.startChallenge(email, ip, now)
		return started{pending, code, email, retry, false, !ok}, nil
	})
	if err != nil {
		if err.Error() == "invalid_auth" {
			expired(w, r)
			return
		}
		refused(w, "내 에이전트", refusal{503, "일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요.", false, false})
		return
	}
	result := value.(started)
	if result.Limited {
		refused(w, "내 에이전트", refusal{429, limited(result.Retry), false, false})
		return
	}
	s.deliverCode(w, r, result)
}

type refusal struct {
	status  int
	problem string
	reauth  bool
	create  bool // a replacement agent can be made now
}

// refused shows a refusal with the next step its problem names: back home (login when the session is gone)
// and, when the refusal asks for it, the email re-check.
func refused(w http.ResponseWriter, title string, v refusal) {
	refusedTo(w, title, v, "/home")
}

// refusedTo returns to the exact internal list the failed action came from.
func refusedTo(w http.ResponseWriter, title string, v refusal, back string) {
	refusedAt(w, title, v, back, "")
}

// refusedAt is refusedTo for an action of a known screen: a re-check asked on the page leads back to that screen, when
// it is a listed one. The caller names it from the action, never from an address in the request.
func refusedAt(w http.ResponseWriter, title string, v refusal, back, screen string) {
	view := map[string]any{"Title": title, "Problem": v.problem, "Back": back, "Reauth": v.reauth, "Create": v.create, "Next": listedScreen(screen)}
	if v.status == 401 {
		view["Back"], view["Here"] = "/", "/"
	}
	render(w, v.status, "refusal", view)
}

// logout uses the separate cleanup budget so saturated new-work limits never block ending a session.
func (s *Service) logout(all bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := readCookie(r, sessionCookie)
		value, err := s.transaction(r.Context(), func(st *State, now time.Time) (any, error) {
			id, session, err := s.memberHit(w, st, r, now)
			if err != nil {
				return nil, err
			}
			if all && now.Sub(session.Verified) >= reauthWindow {
				return refusal{403, "모든 브라우저에서 로그아웃하려면 5분 안에 로그인 신원을 다시 확인해야 합니다.", true, false}, nil
			}
			for key, other := range st.Sessions {
				if key == hashToken(token) || (all && other.Member == id) {
					delete(st.Sessions, key)
				}
			}
			return refusal{}, nil
		})
		if err != nil {
			if err.Error() == "invalid_auth" {
				expired(w, r)
				return
			}
			refused(w, "내 에이전트", refusal{503, "일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요.", false, false})
			return
		}
		if v := value.(refusal); v.status != 0 {
			refusedAt(w, "내 에이전트", v, "/home", "/home/account#security")
			return
		}
		setCookie(w, sessionCookie, "", -1)
		setCookie(w, receiptCookie, "", -1)
		n := "logout"
		if all {
			n = "all"
		}
		http.Redirect(w, r, "/?n="+n, http.StatusSeeOther)
	}
}
