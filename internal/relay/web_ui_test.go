// The embedded web app answers browser page loads and its hashed files; everything else stays on the relay pages.
package relay

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestWebUI(t *testing.T) {
	stub := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(299) })
	app := fstest.MapFS{"index.html": {Data: []byte("<!doctype html>app")}, "assets/index-a1.js": {Data: []byte("1")}}
	h := (&Service{WebUI: app}).webUI(stub)
	get := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	for _, path := range []string{"/", "/home/agents", "/auth/verify", "/connect/x", "/remote/consent/x", "/lang/en"} {
		w := get("GET", path)
		if w.Code != 200 || w.Body.String() != "<!doctype html>app" || w.Header().Get("Content-Security-Policy") != webUICSP || w.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("GET %s: %d %q %v", path, w.Code, w.Body, w.Header())
		}
	}
	if w := get("GET", "/assets/index-a1.js"); w.Code != 200 || w.Body.String() != "1" || w.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" || w.Header().Get("Content-Security-Policy") != webUICSP {
		t.Fatalf("asset: %d %v", w.Code, w.Header())
	}
	for _, path := range []string{"/assets/missing.js", "/assets/"} {
		if w := get("GET", path); w.Code != 404 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET %s: %d %v", path, w.Code, w.Header())
		}
	}
	// Writes, APIs, OAuth, policy pages and the Google callback keep the relay stack.
	for _, c := range [][2]string{{"POST", "/home/agents"}, {"GET", "/v1/registry"}, {"GET", "/auth/google/callback"}, {"GET", "/privacy"}, {"GET", "/owner"}, {"GET", "/oauth/authorize"}} {
		if w := get(c[0], c[1]); w.Code != 299 {
			t.Fatalf("%s %s served by the app: %d", c[0], c[1], w.Code)
		}
	}
	// An app without index.html is not served at all.
	w := httptest.NewRecorder()
	(&Service{WebUI: fstest.MapFS{}}).webUI(stub).ServeHTTP(w, httptest.NewRequest("GET", "/home", nil))
	if w.Code != 299 {
		t.Fatalf("app without index served: %d", w.Code)
	}
}
