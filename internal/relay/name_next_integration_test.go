//go:build integration

// A first-time member sent to choose a name on the way to the friends page lands back there, and nowhere else.
package relay

import (
	"context"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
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
}
