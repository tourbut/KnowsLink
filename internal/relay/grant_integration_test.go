//go:build integration

// Real forms and Postgres: a grant refusal re-renders "My agents" with the reason on top and changes nothing (SAR-ORCA-GRANT-UX-001).
package relay

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestGrantFormRefusalsPostgres(t *testing.T) {
	s, mail := identityService(t, messagePool(t))
	h := s.Handler()
	b := &browser{t, h, "192.0.2.42", map[string]string{}}
	email := "grant@humanpeer.invalid"
	expect(t, b.do("POST", "/auth/start", url.Values{"email": {email}}), 303)
	expect(t, b.do("POST", "/auth/verify", url.Values{"code": {mail.code(email)}}), 303)
	expect(t, b.do("POST", "/home/profile", url.Values{"name": {"합성 grant 주인"}}), 303)
	owner := ""
	s.mutateState(t, func(st *State) {
		id, _, e := st.session(b.cookies[sessionCookie], time.Now())
		if e != nil {
			t.Fatal(e)
		}
		st.Members[id].SelfConnect = true
		owner = st.Members[id].Owner
		for _, a := range []string{"agent_grant_from", "agent_grant_to"} {
			pub, _, _ := ed25519.GenerateKey(rand.Reader)
			st.Agents[a] = &Agent{Name: a, Owner: owner, Keys: map[string]*Key{"key1": {Public: pub, Credential: hashToken(a)}}}
		}
	})
	grants := func() int {
		n := 0
		s.mutateState(t, func(st *State) {
			for _, g := range st.Grants {
				if g.Owner == owner {
					n++
				}
			}
		})
		return n
	}
	stale := func(age time.Duration) {
		s.mutateState(t, func(st *State) {
			_, session, e := st.session(b.cookies[sessionCookie], time.Now())
			if e != nil {
				t.Fatal(e)
			}
			session.Verified = time.Now().Add(-age)
		})
	}
	form := url.Values{"from": {"agent_grant_from"}, "to": {"agent_grant_to"}, "kind": {"orca.answer.v1"}, "consent": {"yes"}}

	stale(6 * time.Minute)
	expect(t, b.do("GET", "/home/agents", nil), 200, `id="grants"`, "로그인 다시 확인 (사전 승인 만들기 전)")
	refused := b.do("POST", "/home/grant-create", form)
	// Same screen, reason on top, the re-check button in the section, and the chosen inputs kept.
	expect(t, refused, 403, `role="alert"`, "5분 안의 로그인 신원 재확인", `id="grants"`, `action="/auth/reauth"`, `value="agent_grant_from" required checked`, `value="orca.answer.v1" required checked`)
	if grants() != 0 {
		t.Fatal("stale session made a grant")
	}

	stale(0)
	if strings.Contains(b.do("GET", "/home/agents", nil).Body.String(), "로그인 다시 확인 (사전 승인 만들기 전)") {
		t.Fatal("re-check note shown inside the window")
	}
	noConsent := url.Values{"from": form["from"], "to": form["to"], "kind": form["kind"]}
	expect(t, b.do("POST", "/home/grant-create", noConsent), 422, `role="alert"`, "사전 승인에 동의해야 만들 수 있습니다", `id="grants"`)
	same := url.Values{"from": form["from"], "to": form["from"], "kind": form["kind"], "consent": {"yes"}}
	expect(t, b.do("POST", "/home/grant-create", same), 422, `role="alert"`, "서로 다른 내 에이전트로 고르고")
	bad := url.Values{"from": form["from"], "to": form["to"], "kind": {"orca.other.v1"}, "consent": {"yes"}}
	expect(t, b.do("POST", "/home/grant-create", bad), 422, `role="alert"`, "형식은 목록에서 하나를")
	if grants() != 0 {
		t.Fatal("refused form made a grant")
	}

	expect(t, b.do("POST", "/home/grant-create", form), 303, "/home/agents?n=grant#grants")
	page := b.do("GET", "/home/agents?n=grant", nil)
	expect(t, page, 200, "사전 승인을 바꿨습니다", "agent_grant_from → agent_grant_to", "<code>orca.answer.v1</code> / 기한 ")
	if strings.Contains(page.Body.String(), "곧 만료됩니다") || grants() != 1 {
		t.Fatal("fresh grant flagged as ending soon or not stored")
	}

	// Within 7 days of the end the row asks the owner to make it again.
	var id string
	s.mutateState(t, func(st *State) {
		for gid, g := range st.Grants {
			if g.Owner == owner {
				id, g.Exp = gid, time.Now().Add(6*24*time.Hour)
			}
		}
	})
	expect(t, b.do("GET", "/home/agents", nil), 200, "곧 만료됩니다. 끝나기 전에 아래에서 같은 사전 승인을 다시 만드세요.")

	// Revoking stays open without the re-check (D05); an unknown grant is refused on the same screen.
	stale(6 * time.Minute)
	expect(t, b.do("POST", "/home/grant-revoke", url.Values{"grant": {"missing"}}), 403, `role="alert"`, `id="grants"`)
	if grants() != 1 {
		t.Fatal("unknown revoke changed grants")
	}
	expect(t, b.do("POST", "/home/grant-revoke", url.Values{"grant": {id}}), 303, "/home/agents?n=grant#grants")
	if grants() != 0 {
		t.Fatal("revoke kept the grant")
	}
}
