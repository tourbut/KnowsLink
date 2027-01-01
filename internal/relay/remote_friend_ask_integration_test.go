//go:build integration

package relay

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

// SCORE-BOOST-003 1b: the remote consent screen can send a friend request along with the connection. It uses only what
// the person typed on that screen, the friends screen's caps and answer, and never runs when the connection does not.
func TestRemoteConsentFriendAskHTTP(t *testing.T) {
	s, _ := identityService(t, messagePool(t))
	s.Sealer = testSealer(t, 9)
	b := &browser{t, s.Handler(), "192.0.2.91", map[string]string{}}
	const path, peerCode, myCode, blockerCode = "/remote/consent/ask", "fixture-code-ask-peer", "fixture-code-ask-mine", "fixture-code-ask-blocker"
	var me, owner, peer, blocker string
	s.mutateState(t, func(st *State) {
		now := time.Now()
		v := st.signIn(googleIssuer, "ask-me", "ask-me@example.test", "", "", now)
		me = st.Sessions[hashToken(v.Session)].Member
		owner = st.Members[me].Owner
		b.cookies[sessionCookie] = v.Session
		p := st.signIn(googleIssuer, "ask-peer", "ask-peer@example.test", "", "", now)
		peer = st.Sessions[hashToken(p.Session)].Member
		st.Members[peer].Name, st.Members[peer].FriendCode = "합성 친구", peerCode
		st.Members[me].FriendCode = myCode
		k := st.signIn(googleIssuer, "ask-blocker", "ask-blocker@example.test", "", "", now)
		blocker = st.Sessions[hashToken(k.Session)].Member
		st.Members[blocker].Name, st.Members[blocker].FriendCode = "합성 차단자", blockerCode
	})
	// open starts a fresh consent request of this owner; reset also clears what an earlier case left.
	open := func(scope string) {
		s.mutateState(t, func(st *State) {
			now := time.Now()
			rs := st.remote()
			rs.Clients["ask-client"] = &remoteClient{Name: "합성 앱 " + peerCode, Redirects: []string{"https://app.invalid/cb"}, Exp: now.Add(time.Hour)}
			rs.Attempts["ask"] = &remoteAttempt{Client: "ask-client", Redirect: "https://app.invalid/cb", State: "s", Owner: owner, Scope: scope, Exp: now.Add(8 * time.Minute)}
			for key, f := range st.Friends {
				if f.A == me || f.B == me {
					delete(st.Friends, key)
				}
			}
			for _, a := range st.Agents {
				if a.Owner == owner {
					a.Created = time.Time{} // keeps the daily agent rate out of the way of later cases
				}
			}
			st.Members[me].Name = ""
			st.Sessions[hashToken(b.cookies[sessionCookie])].Verified = now
		})
	}
	type snapshot struct {
		requests, agents int
		name             string
		toPeer, pending  bool
		attempt          bool
	}
	look := func() (v snapshot) {
		s.mutateState(t, func(st *State) {
			for _, f := range st.Friends {
				if f.Inviter == me && (f.State == "pending" || f.State == "blocked-pending") {
					v.requests++
					if f.A == peer || f.B == peer {
						v.toPeer, v.pending = true, f.State == "pending"
					}
				}
			}
			for _, a := range st.Agents {
				if a.Owner == owner && !a.Revoked {
					v.agents++
				}
			}
			v.name, v.attempt = st.Members[me].Name, st.remote().Attempts["ask"] != nil
		})
		return
	}
	post := func(target string, form url.Values) *httptest.ResponseRecorder {
		if form.Get("csrf") == "" {
			form.Set("csrf", csrf(b.cookies[sessionCookie], "ask"))
		}
		return b.do("POST", target, form)
	}
	ask := func(extra url.Values) url.Values {
		form := url.Values{"decision": {"approve"}, "name": {"합성 원격 도우미"}, "member_name": {"합성 나"}, "friend_code": {peerCode}, "friend_consent": {"yes"}}
		for k, v := range extra {
			form[k] = v
		}
		return form
	}
	const unchecked = `<input id="friend-consent" type="checkbox" name="friend_consent" value="yes" aria-describedby="friend-scope">`

	t.Run("nothing prefilled from the address or the app", func(t *testing.T) {
		open(remoteScope)
		w := b.do("GET", path+"?friend_code="+peerCode+"&member_name=evil&friend_consent=yes", nil)
		expect(t, w, 200, "친구 코드가 있으면 함께 요청하기(선택)", `name="member_name" maxlength="40" autocomplete="off" value=""`, `name="friend_code" autocomplete="off" spellcheck="false" value=""`, unchecked)
		if strings.Contains(w.Body.String(), "evil") {
			t.Fatal("an address value filled the form")
		}
	})
	t.Run("no code connects only", func(t *testing.T) {
		open(remoteScope)
		before := look()
		w := post(path, url.Values{"decision": {"approve"}, "name": {"합성 원격 도우미"}})
		expect(t, w, 200, `http-equiv="refresh"`)
		if after := look(); after.requests != 0 || after.agents != before.agents+1 || after.name != "" || strings.Contains(w.Body.String(), "친구 요청") {
			t.Fatalf("connect-only changed friends or name: %+v", after)
		}
	})
	t.Run("address values are not read on approve", func(t *testing.T) {
		open(remoteScope)
		w := post(path+"?friend_code="+peerCode+"&friend_consent=yes&member_name=evil", url.Values{"decision": {"approve"}, "name": {"합성 원격 도우미"}})
		expect(t, w, 200, `http-equiv="refresh"`)
		if after := look(); after.requests != 0 || after.name != "" {
			t.Fatalf("a query value sent a friend request: %+v", after)
		}
	})
	t.Run("missing consent keeps the values and approves nothing", func(t *testing.T) {
		open(remoteScope)
		before := look()
		w := post(path, ask(url.Values{"friend_consent": nil}))
		expect(t, w, 422, "연결 범위에 동의하지 않아 연결을 승인하지 않았고 친구 요청도 보내지 않았습니다. 범위를 읽고 동의하면 동의란을 고른 뒤 다시 승인하세요.", `value="`+peerCode+`"`, `value="합성 나"`, `value="합성 원격 도우미"`, `aria-invalid="true"`)
		if after := look(); after != before || !after.attempt {
			t.Fatalf("a refused consent changed state: %+v", after)
		}
	})
	t.Run("invalid own name keeps the values and approves nothing", func(t *testing.T) {
		open(remoteScope)
		before := look()
		w := post(path, ask(url.Values{"member_name": {"  "}}))
		expect(t, w, 422, "이름이 비어 있거나 40자보다 깁니다. 1–40자로 다시 입력하세요.", `value="`+peerCode+`"`, `id="member-name"`)
		if after := look(); after != before || !after.attempt {
			t.Fatalf("a refused name changed state: %+v", after)
		}
	})
	t.Run("cancel sends nothing", func(t *testing.T) {
		open(remoteScope)
		before := look()
		expect(t, post(path, ask(url.Values{"decision": {"deny"}})), 200, "error=access_denied")
		if after := look(); after.requests != 0 || after.agents != before.agents || after.name != "" {
			t.Fatalf("cancel sent a request: %+v", after)
		}
	})
	t.Run("wrong csrf and an old login stop first", func(t *testing.T) {
		open(remoteScope)
		expect(t, post(path, ask(url.Values{"csrf": {"wrong"}})), 403)
		s.mutateState(t, func(st *State) {
			st.Sessions[hashToken(b.cookies[sessionCookie])].Verified = time.Now().Add(-6 * time.Minute)
		})
		expect(t, post(path, ask(nil)), 401)
		if after := look(); after.requests != 0 || after.name != "" {
			t.Fatalf("a refused approve sent a request: %+v", after)
		}
	})
	t.Run("events scope has no friend request", func(t *testing.T) {
		open(eventsScope)
		w := b.do("GET", path, nil)
		expect(t, w, 200)
		if strings.Contains(w.Body.String(), "friend_code") {
			t.Fatal("events consent offers a friend request")
		}
		post(path, ask(url.Values{"agent": {"agent_none"}}))
		if after := look(); after.requests != 0 {
			t.Fatalf("events consent sent a request: %+v", after)
		}
	})
	// The answer for a real code, an unknown one, my own and that of someone who blocked me is the same; only the
	// client's one-time code differs.
	code := regexp.MustCompile(`code=[^&"]+`)
	var answers []string
	for _, c := range []string{peerCode, "fixture-code-nobody", myCode, blockerCode} {
		t.Run("sent with code "+c, func(t *testing.T) {
			open(remoteScope)
			if c == blockerCode {
				s.mutateState(t, func(st *State) {
					st.Friends[pairID(me, blocker)] = &Friend{ID: "ask-block-row", A: blocker, B: me, Inviter: me, State: "removed", Generation: 1, Exp: time.Now(), BlockA: true}
				})
			}
			before := look()
			w := post(path, ask(url.Values{"friend_code": {c}}))
			expect(t, w, 200, `http-equiv="refresh"`, "친구 요청도 함께 보냈습니다.", "코드가 맞는지 친구에게 확인하세요")
			after := look()
			if after.requests != 1 || after.agents != before.agents+1 || after.name != "합성 나" || after.toPeer != (c == peerCode) || after.toPeer && !after.pending {
				t.Fatalf("approve with a friend code: %+v", after)
			}
			answers = append(answers, code.ReplaceAllString(w.Body.String(), "code=X"))
		})
	}
	if len(answers) != 4 || answers[0] != answers[1] || answers[0] != answers[2] || answers[0] != answers[3] {
		t.Fatal("a real, an unknown, my own and a blocker's friend code answer differently")
	}
	t.Run("a refused approval sends no friend request", func(t *testing.T) {
		open(remoteScope)
		s.mutateState(t, func(st *State) {
			for _, a := range st.Agents {
				if a.Owner == owner {
					a.Created = time.Now() // every agent of this owner counts toward today's rate
				}
			}
			for i := range agentRate {
				id := "agent_ask_rate_" + string(rune('a'+i))
				st.Agents[id] = &Agent{Owner: owner, Name: id, Created: time.Now(), Keys: map[string]*Key{}}
			}
		})
		before := look()
		w := post(path, ask(nil))
		if w.Code == 303 || strings.Contains(w.Body.String(), `http-equiv="refresh"`) {
			t.Fatal("a refused approval moved on", w.Code)
		}
		if after := look(); after.requests != 0 || after.agents != before.agents || after.name != "" || !after.attempt {
			t.Fatalf("refused approval: before %+v after %+v", before, after)
		}
		s.mutateState(t, func(st *State) {
			for i := range agentRate {
				delete(st.Agents, "agent_ask_rate_"+string(rune('a'+i)))
			}
		})
	})
	const mineFull, serviceFull = "수락을 기다리는 내 요청이 상한에 닿았습니다. 친구 화면에서 보낸 요청을 정리한 뒤 다시 보내세요.", "지금은 서비스 전체의 친구 수나 수락을 기다리는 요청이 상한에 닿아 새 요청을 보낼 수 없습니다. 나중에 친구 화면에서 다시 보내세요."
	t.Run("full requests still connect and say so", func(t *testing.T) {
		open(remoteScope)
		s.mutateState(t, func(st *State) {
			st.Members[me].Name = "합성 나"
			for i := range 10 {
				st.requestFriend(me, "fixture-code-fill-"+string(rune('a'+i)), time.Now())
			}
		})
		before := look()
		w := post(path, ask(nil))
		expect(t, w, 200, "친구 요청은 보내지 않았습니다.", mineFull, `href="https://app.invalid/cb?`)
		if strings.Contains(w.Body.String(), `http-equiv="refresh"`) || strings.Contains(w.Body.String(), serviceFull) {
			t.Fatal("a held friend request moved on before the person could read why, or named the service cap")
		}
		if after := look(); before.requests != 10 || after.requests != 10 || after.agents != before.agents+1 || after.toPeer {
			t.Fatalf("held request: before %+v after %+v", before, after)
		}
	})
	t.Run("a full service still connects and says to try later", func(t *testing.T) {
		open(remoteScope)
		s.mutateState(t, func(st *State) {
			for i := range 200 { // other people's open requests fill the service-wide cap; none is mine or the peer's
				id := "ask-service-fill-" + string(rune('a'+i%26)) + string(rune('a'+i/26))
				st.Friends[id] = &Friend{ID: id, A: id + "-a", B: id + "-b", Inviter: id + "-a", State: "pending", Generation: 1, Exp: time.Now().Add(time.Hour)}
			}
		})
		before := look()
		w := post(path, ask(nil))
		expect(t, w, 200, "친구 요청은 보내지 않았습니다.", serviceFull, `href="https://app.invalid/cb?`)
		if strings.Contains(w.Body.String(), `http-equiv="refresh"`) || strings.Contains(w.Body.String(), mineFull) {
			t.Fatal("a service-held friend request moved on, or told the person to tidy their own requests")
		}
		if after := look(); after.requests != 0 || after.agents != before.agents+1 || after.toPeer {
			t.Fatalf("service-held request: before %+v after %+v", before, after)
		}
		s.mutateState(t, func(st *State) {
			for key := range st.Friends {
				if strings.HasPrefix(key, "ask-service-fill-") {
					delete(st.Friends, key)
				}
			}
		})
	})
}
