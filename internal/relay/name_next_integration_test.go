//go:build integration

// A person asked to sign in or for a name on the way to the friends page lands back there, and nowhere else.
package relay

import (
	"context"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

func TestNameReturnsToFriends(t *testing.T) {
	if os.Getenv("TEST_SYNTHETIC_DATABASE") != "1" || os.Getenv("TEST_DATABASE_URL") == "" {
		t.Fatal("isolated database required")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s, mail := identityService(t, pool)
	h := s.Handler()
	signIn := func(ip, email string) *browser {
		b := &browser{t, h, ip, map[string]string{}}
		expect(t, b.do("POST", "/auth/start", url.Values{"email": {email}}), 303)
		expect(t, b.do("POST", "/auth/verify", url.Values{"code": {mail.code(email)}}), 303)
		return b
	}
	location := func(b *browser, method, path string, form url.Values, want string) {
		t.Helper()
		w := b.do(method, path, form)
		expect(t, w, 303)
		if got := w.Header().Get("Location"); got != want {
			t.Fatalf("%s %s goes to %q, want %q", method, path, got, want)
		}
	}

	a := signIn("192.0.2.31", "friends@namenext.invalid")
	location(a, "GET", "/home/friends", nil, "/home/name?next=friends")
	expect(t, a.do("GET", "/home/name?next=friends", nil), 200, `name="next" value="friends"`, "저장하고 친구 화면으로 이동")
	// A refused name keeps the way back.
	expect(t, a.do("POST", "/home/profile", url.Values{"name": {""}, "next": {"friends"}}), 422, `name="next" value="friends"`)
	location(a, "POST", "/home/profile", url.Values{"name": {"합성 회원 a"}, "next": {"friends"}}, "/home/friends")
	expect(t, a.do("GET", "/home/friends", nil), 200, "친구 코드로 요청 보내기")

	// Any other value is dropped: it is neither shown nor followed.
	b := signIn("192.0.2.32", "other@namenext.invalid")
	w := b.do("GET", "/home/name?next=https://evil.invalid", nil)
	expect(t, w, 200, "저장하고 대화로 이동")
	location(b, "POST", "/home/profile", url.Values{"name": {"합성 회원 b"}, "next": {"https://evil.invalid"}}, "/home")

	// Signed out, the link survives both ways to sign in.
	s.Google = &GoogleLogin{config: oauth2.Config{ClientID: "synthetic", RedirectURL: "https://example.com/auth/google/callback"}}
	c, email, hidden := &browser{t, h, "192.0.2.33", map[string]string{}}, "signedout@namenext.invalid", `name="next" value="friends"`
	location(c, "GET", "/home/friends", nil, "/?n=expired&next=friends")
	if body := c.do("GET", "/?n=expired&next=friends", nil).Body.String(); strings.Count(body, hidden) != 2 {
		t.Fatal("the landing drops the way back", strings.Count(body, hidden))
	}
	location(c, "POST", "/auth/start", url.Values{"email": {email}, "next": {"friends"}}, "/auth/verify?next=friends")
	if body := c.do("GET", "/auth/verify?next=friends", nil).Body.String(); strings.Count(body, hidden) != 2 {
		t.Fatal("the code page drops the way back", strings.Count(body, hidden))
	}
	expect(t, c.do("POST", "/auth/verify", url.Values{"code": {"000000x"}, "next": {"friends"}}), 401, hidden)
	location(c, "POST", "/auth/verify", url.Values{"code": {mail.code(email)}, "next": {"friends"}}, "/home/friends")
	attempt := func(next string) (friends bool) {
		// Not browser.do: it refuses Lax cookies, which this one has to be.
		r := httptest.NewRequest("POST", "/auth/google", strings.NewReader(url.Values{"next": {next}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		expect(t, w, 303)
		s.mutateState(t, func(st *State) { friends = st.GoogleAttempts[hashToken(w.Result().Cookies()[0].Value)].Friends })
		return friends
	}
	if !attempt("friends") || attempt("https://evil.invalid") {
		t.Fatal("Google sign-in keeps the wrong way back")
	}

	// Another address in the link is neither shown nor followed.
	d, email := &browser{t, h, "192.0.2.35", map[string]string{}}, "evil@namenext.invalid"
	for _, path := range []string{"/?next=https://evil.invalid", "/?next=//evil.invalid"} {
		if body := d.do("GET", path, nil).Body.String(); strings.Contains(body, "evil.invalid") || strings.Contains(body, `name="next"`) {
			t.Fatal("the landing shows an address from the link")
		}
	}
	location(d, "POST", "/auth/start", url.Values{"email": {email}, "next": {"https://evil.invalid"}}, "/auth/verify")
	location(d, "POST", "/auth/verify", url.Values{"code": {mail.code(email)}, "next": {"https://evil.invalid"}}, "/home")
}
