// Google checks use real RSA/JWK verification and deterministic member/session state, without external credentials.
package relay

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
)

func googleFixture(t *testing.T) (*GoogleLogin, func(map[string]any) string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "test-key"))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "test-key", Algorithm: "RS256", Use: "sig"}}})
	}))
	t.Cleanup(server.Close)
	return &GoogleLogin{verifier: oidc.NewVerifier(googleIssuer, oidc.NewRemoteKeySet(context.Background(), server.URL), &oidc.Config{ClientID: "client", SupportedSigningAlgs: []string{oidc.RS256}})}, func(claims map[string]any) string {
		t.Helper()
		raw, err := json.Marshal(claims)
		if err != nil {
			t.Fatal(err)
		}
		signed, err := signer.Sign(raw)
		if err != nil {
			t.Fatal(err)
		}
		token, err := signed.CompactSerialize()
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
}

func googleClaims(now time.Time, nonce string) map[string]any {
	return map[string]any{"iss": googleIssuer, "sub": "google-subject", "aud": "client", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(), "nonce": nonce, "email": "member@example.com", "email_verified": true}
}

func TestGoogleTokenVerification(t *testing.T) {
	g, sign := googleFixture(t)
	now := time.Now().UTC()
	a := &googleAttempt{Nonce: "nonce", Created: now}
	for _, field := range []string{"valid", "iss", "aud", "exp", "nonce", "email_verified", "email", "sub", "iat", "future", "stale", "unsigned", "signature"} {
		t.Run(field, func(t *testing.T) {
			c := googleClaims(now, a.Nonce)
			switch field {
			case "iss":
				c[field] = "https://attacker.example"
			case "aud":
				c[field] = "another-client"
			case "exp":
				c[field] = now.Add(-time.Minute).Unix()
			case "nonce":
				c[field] = "other"
			case "email_verified":
				c[field] = false
			case "email":
				c[field] = "invalid"
			case "sub":
				c[field] = ""
			case "iat":
				delete(c, field)
			case "future":
				c["iat"] = now.Add(2 * time.Minute).Unix()
			case "stale":
				c["iat"] = now.Add(-6 * time.Minute).Unix()
			}
			raw := sign(c)
			if field == "unsigned" {
				raw = "eyJhbGciOiJub25lIn0.e30."
			}
			if field == "signature" {
				raw = raw[:len(raw)-10] + "AAAAAAAAAA"
			}
			subject, email, err := g.verify(context.Background(), raw, a)
			if field == "valid" {
				if err != nil || subject != "google-subject" || email != "member@example.com" {
					t.Fatal("valid identity refused", err)
				}
			} else if err == nil {
				t.Fatal("invalid identity accepted", field)
			}
		})
	}
}

func TestGoogleIdentityContinuityAndReauth(t *testing.T) {
	st, now := newState(), time.Now().UTC()
	email := "member@example.com"
	old := st.signIn(emailIssuer, email, email, "", "", now)
	first := st.signIn(googleIssuer, "subject", email, hashToken(old.Session), "", now)
	id := st.Sessions[hashToken(first.Session)].Member
	owner := st.Members[id].Owner
	if len(st.Members) != 2 || len(st.Owners) != 2 || st.Sessions[hashToken(old.Session)] != nil || st.Owners[owner].Credential != "" {
		t.Fatal("email merge or stale session authority")
	}
	st.Agents["kept"] = &Agent{Owner: owner}
	second := st.signIn(googleIssuer, "subject", "changed@example.com", hashToken(first.Session), id, now.Add(time.Minute))
	if second.Session == "" || len(st.Members) != 2 || st.Sessions[hashToken(second.Session)].Member != id || st.Sessions[hashToken(first.Session)] != nil || st.Agents["kept"].Owner != owner {
		t.Fatal("continuity or rotation")
	}
	for _, subject := range []string{"stranger", "subject"} {
		hash := hashToken(second.Session)
		if subject == "subject" {
			delete(st.Sessions, hash)
		}
		if r := st.signIn(googleIssuer, subject, email, hash, id, now.Add(2*time.Minute)); r.Session != "" || len(st.Members) != 2 {
			t.Fatal("foreign identity or logged-out session reauthenticated")
		}
	}
	for i := len(st.Members); i < activeMembers; i++ {
		st.Members[randomToken()] = &Member{Active: true}
	}
	if r := st.signIn(googleIssuer, "new", email, "", "", now); r.Problem != "capacity" {
		t.Fatal("capacity")
	}
	if r := st.signIn(googleIssuer, "subject", email, "", "", now); r.Session == "" {
		t.Fatal("existing login blocked")
	}
	st.Owners[owner].Active = false
	if r := st.signIn(googleIssuer, "subject", email, "", "", now); r.Problem != "inactive" {
		t.Fatal("inactive owner")
	}
}

func TestGoogleAttemptAndConfiguration(t *testing.T) {
	st, now, state := newState(), time.Now(), randomToken()
	st.GoogleAttempts[hashToken(state)] = &googleAttempt{Exp: now.Add(time.Minute)}
	if _, err := st.consumeGoogleAttempt(state, "foreign-browser", now); err == nil {
		t.Fatal("state without browser cookie")
	}
	if _, err := st.consumeGoogleAttempt(state, state, now); err != nil {
		t.Fatal(err)
	}
	if _, err := st.consumeGoogleAttempt(state, state, now); err == nil {
		t.Fatal("state replay")
	}
	st.GoogleAttempts[hashToken(state)] = &googleAttempt{Exp: now}
	if _, err := st.consumeGoogleAttempt(state, state, now); err == nil {
		t.Fatal("expired attempt")
	}
	st.GoogleAttempts[hashToken(state)] = &googleAttempt{Exp: now}
	st.sweepIdentity(now)
	if len(st.GoogleAttempts) != 0 {
		t.Fatal("expired state retained")
	}
	if g, err := ConfigureGoogle(context.Background(), "", "", ""); g != nil || err != nil {
		t.Fatal("disabled configuration")
	}
	for _, u := range []string{"", "http://localhost/auth/google/callback", "https://example.com/wrong", "https://user@example.com/auth/google/callback", "https://example.com/auth/google/callback?x=1"} {
		if _, err := ConfigureGoogle(context.Background(), "client", "secret", u); err == nil {
			t.Fatal("invalid redirect accepted")
		}
	}
	w := httptest.NewRecorder()
	googleAttemptCookie(w, state, 600)
	cookie := w.Result().Cookies()[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatal("weak attempt cookie")
	}
}

// Each way the Google start fails keeps its status and says its cause and the next step, in Korean and English. A
// stopped store is fault("unavailable"), as the consent refusal test draws it.
func TestGoogleStartFailureSaysCauseAndNext(t *testing.T) {
	s := &Service{Google: &GoogleLogin{}}
	server := [2]string{"서버가 응답하지 못해 로그인을 시작하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시도하세요.", "The server could not answer right now, so sign-in did not start. Nothing changed. Try again in a moment."}
	for _, c := range []struct {
		code, form string
		signedOut  bool
		status     int
		ko, en     []string
	}{
		{"invalid_auth", "connection=c", false, 401, []string{"기한이 지났거나 이미 쓰였거나 지금 로그인과 맞지 않아", "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요."}, []string{"has expired, was already used or does not match", "from the app that started it."}},
		{"invalid_auth", "", true, 401, []string{"로그인이 끝났거나 Google 계정 로그인이 아니어서", "다시 로그인하세요."}, []string{"has ended or is not a Google sign-in", "Sign in again."}},
		{"unavailable", "", false, 503, []string{server[0]}, []string{server[1]}},
		{"abnormal_clock", "", false, 503, []string{server[0]}, []string{server[1]}},
		{"unavailable", "remote=att", false, 503, []string{server[0], `href="/remote/consent/att"`}, []string{server[1], `href="/remote/consent/att"`}},
		{"unavailable", "connection=c", false, 503, []string{"연결을 이어 가지 못했습니다", "링크를 다시 여세요."}, []string{"the connection did not continue", "Open the connection link"}},
		{"invalid_schema", "", false, 422, []string{"로그인을 시작하지 못했습니다. 바뀐 것은 없습니다. 잠시 뒤 다시 시작하세요."}, []string{"Sign-in did not start. Nothing changed. Start again in a moment."}},
	} {
		ko, en := refusalPages(t, func(w *httptest.ResponseRecorder) {
			r := httptest.NewRequest("POST", "/auth/google", strings.NewReader(c.form))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			s.googleStartFailed(w, r, c.signedOut, fault(c.code))
		})
		for _, page := range []struct {
			w    *httptest.ResponseRecorder
			want []string
		}{{ko, c.ko}, {en, c.en}} {
			if page.w.Code != c.status {
				t.Fatal(c.code, c.form, page.w.Code)
			}
			for _, want := range page.want {
				if !strings.Contains(page.w.Body.String(), want) {
					t.Fatal(c.code, c.form, "missing", want, page.w.Body)
				}
			}
			if strings.Contains(page.w.Body.String(), "요청 한도") || strings.Contains(page.w.Body.String(), "request limit") {
				t.Fatal(c.code, "still blames the request limit")
			}
		}
	}
}

// Each way a finished Google login is refused names its own cause and a next step its page can take (1c), in Korean
// and English, with status 403. The other-account text is the same for a member and a stranger, no text leaks an
// internal name, and a refusal no row names gets the safe text.
func TestGoogleSignInRefusalSaysCauseAndNext(t *testing.T) {
	now := time.Now().UTC()
	type world struct {
		st      *State
		a, b    string // members' ids; "x" is a Google subject that is no member
		sa      string // a's session token
		oa, ob  string
		attempt *googleAttempt
		subject string
	}
	fresh := func() *world {
		st := newState()
		w := &world{st: st}
		w.sa = st.signIn(googleIssuer, "a", "a@example.com", "", "", now).Session
		st.signIn(googleIssuer, "b", "b@example.com", "", "", now)
		w.a, w.b = st.Identities[googleIssuer+"|a"], st.Identities[googleIssuer+"|b"]
		w.oa, w.ob = st.Members[w.a].Owner, st.Members[w.b].Owner
		w.attempt = &googleAttempt{CurrentHash: hashToken(w.sa), Exp: now.Add(time.Minute)}
		return w
	}
	full := func(w *world) {
		for i := len(w.st.Members); i < activeMembers; i++ {
			w.st.Members[randomToken()] = &Member{Active: true}
		}
	}
	reauth := func(w *world) { w.attempt.Member, w.attempt.Back = w.a, "/home/agents" }
	recheck := func(w *world) { w.attempt.Member = w.a } // /home/legacy and the web app send no next
	remote := func(owned bool) func(*world) {
		return func(w *world) {
			p := &remoteAttempt{Exp: now.Add(time.Minute)}
			if owned {
				p.Owner, w.attempt.Member = w.oa, w.a
			}
			w.st.remote().Attempts["att"] = p
			w.attempt.Remote = "att"
		}
	}
	device := func(owned bool) func(*world) {
		return func(w *world) {
			c := &Connection{Device: true, State: "requested", Exp: now.Add(time.Minute)}
			if owned {
				c.Owner, w.attempt.Member = w.oa, w.a
			}
			w.st.Connections["conn"] = c
			w.attempt.Connection = "conn"
		}
	}
	ended := func(w *world) { delete(w.st.Sessions, hashToken(w.sa)) }
	late := func(w *world) { w.attempt.Exp = now.Add(-time.Second) }
	stop := func(owner func(*world) string) func(*world) {
		return func(w *world) { w.st.Owners[owner(w)].Active = false }
	}
	ownerA, ownerB := func(w *world) string { return w.oa }, func(w *world) string { return w.ob }
	for _, c := range []struct {
		row, subject string
		prep         []func(*world)
		page         string // what the way's page offers next
	}{
		{"web expired", "a", []func(*world){late}, `action="/auth/google"`},
		{"web capacity", "x", []func(*world){full}, `action="/auth/google"`},
		{"web inactive", "a", []func(*world){stop(ownerA)}, `action="/auth/google"`},
		{"reauth expired", "a", []func(*world){reauth, late}, `action="/auth/reauth"`},
		{"reauth other", "b", []func(*world){reauth}, `action="/auth/reauth"`},
		{"reauth other", "x", []func(*world){reauth, full}, `action="/auth/reauth"`},
		{"reauth ended", "a", []func(*world){reauth, ended}, `href="/home/agents"`},
		{"reauth ended", "b", []func(*world){reauth, ended}, `href="/home/agents"`},
		{"reauth inactive", "a", []func(*world){reauth, stop(ownerA)}, `href="/home/agents"`},
		{"recheck expired", "a", []func(*world){recheck, late}, `action="/auth/google"`},
		{"recheck other", "b", []func(*world){recheck}, `action="/auth/google"`},
		{"recheck other", "x", []func(*world){recheck, full}, `action="/auth/google"`},
		{"recheck ended", "a", []func(*world){recheck, ended}, `action="/auth/google"`},
		{"recheck inactive", "a", []func(*world){recheck, stop(ownerA)}, `action="/auth/google"`},
		{"remote invalid_auth", "b", []func(*world){remote(true)}, `href="/remote/consent/att"`},
		{"remote invalid_auth", "x", []func(*world){remote(true), full}, `href="/remote/consent/att"`},
		{"remote capacity", "x", []func(*world){remote(false), full}, `href="/remote/consent/att"`},
		{"remote inactive", "b", []func(*world){remote(false), stop(ownerB)}, `href="/remote/consent/att"`},
		{"remote ended", "a", []func(*world){remote(true), ended}, `href="/remote/consent/att"`},
		{"remote inactive_bound", "a", []func(*world){remote(true), stop(ownerA)}, `href="/remote/consent/att"`},
		{"device inactive", "b", []func(*world){device(false), stop(ownerB)}, `action="/auth/google"`},
		{"device ended", "a", []func(*world){device(true), ended}, `action="/auth/google"`},
		{"device inactive_bound", "a", []func(*world){device(true), stop(ownerA)}, `action="/auth/google"`},
	} {
		w := fresh()
		for _, prep := range c.prep {
			prep(w)
		}
		result := w.st.finishGoogleLogin(w.attempt, c.subject, c.subject+"@example.com", now)
		if text, _ := connectFailure(w.attempt, result.Problem); text != "" || result.Session != "" {
			t.Fatal(c.row, c.subject, "did not reach the refusal", result)
		}
		want, text := signInRefusals[c.row], signInRefusal(w.attempt, result)
		if want == "" || text != want {
			t.Fatal(c.row, c.subject, result, text)
		}
		for _, leak := range []string{"@", "capacity", "inactive", "identity_mismatch", "invalid_auth", "expired", "한도", "자리"} {
			if strings.Contains(text, leak) || strings.Contains(tr("en", text), leak) {
				t.Fatal(c.row, "names", leak)
			}
		}
		s := &Service{Google: &GoogleLogin{}}
		ko, en := refusalPages(t, func(rec *httptest.ResponseRecorder) { s.googleStopped(rec, w.attempt, 403, text) })
		for _, page := range []struct {
			rec  *httptest.ResponseRecorder
			text string
		}{{ko, text}, {en, tr("en", text)}} {
			if page.rec.Code != 403 || !strings.Contains(page.rec.Body.String(), page.text) || !strings.Contains(page.rec.Body.String(), c.page) {
				t.Fatal(c.row, c.subject, page.rec.Code, page.text, page.rec.Body)
			}
		}
		if tr("en", text) == text {
			t.Fatal(c.row, "untranslated")
		}
		// A next step names only what the page offers: the re-check and way-back buttons, the consent link.
		for step, offer := range map[string]string{"하던 화면": `action="/auth/reauth"`, "다시 확인하세요": `action="/auth/reauth"`, "다시 확인하면서": `action="/auth/reauth"`, "연결 화면을 다시 열고": `href="/remote/consent/`} {
			if strings.Contains(text, step) && !strings.Contains(ko.Body.String(), offer) {
				t.Fatal(c.row, c.subject, "asks for", step, "on a page without", offer)
			}
		}
	}
	seen := map[string]string{}
	for row, text := range signInRefusals {
		if other, dup := seen[text]; dup && !strings.HasSuffix(row, "inactive_bound") {
			t.Fatal(row, "reads the same as", other)
		}
		seen[text] = row
	}
	for _, r := range []verifyResult{{Problem: "surprise"}, {Problem: "capacity"}, {Problem: "invalid_auth"}} {
		if text := signInRefusal(&googleAttempt{Member: "m", Back: "/home"}, r); text != signInRefused {
			t.Fatal("unknown refusal guessed", r, text)
		}
	}
}
