// The web API adapter reshapes pages, redirects, session expiry and refusals into JSON without touching handler logic.
package relay

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func webAPIUnit(t *testing.T, method, path, contentType, body string, header ...string) (int, map[string]any) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /home/agents", func(w http.ResponseWriter, r *http.Request) {
		render(w, 200, "human-agents", map[string]any{"Title": "내 에이전트", "Own": []humanAgent{{ID: "agent_x", Name: "도우미"}}})
	})
	mux.HandleFunc("GET /home/gone", expired)
	mux.HandleFunc("POST /home/profile", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("name") != "웹 이름" || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			refused(w, "대화", refusal{status: 422, problem: "입력을 확인하세요."})
			return
		}
		http.Redirect(w, r, "/home", 303)
	})
	mux.HandleFunc("POST /home/agents", func(w http.ResponseWriter, r *http.Request) {
		refused(w, "내 에이전트", refusal{403, safeProblem(fault("reauth_required")), true, false})
	})
	mux.HandleFunc("GET /owner", func(w http.ResponseWriter, r *http.Request) { t.Fatal("owner page reached through /web/api") })
	req := httptest.NewRequest(method, webAPIPrefix+path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	protected := crossOrigin.Handler(mux)
	// Stands in for boundedHTTP's web API steps: the body conversion and, past admission, the path refusal. It hands
	// handlers a langMarks wrapper; render must still find the API writer under it.
	bounded := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := webBody(w, r)
		if err != nil {
			respond(langMarks{w}, nil, err)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		if !webAPIPath(r.URL.Path) {
			apiOf(w).fail(404, "", "", nil)
			return
		}
		protected.ServeHTTP(langMarks{w}, r)
	})
	webAPI(bounded).ServeHTTP(w, req)
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("%s %s content type %q: %s", method, path, got, w.Body)
	}
	out := map[string]any{}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s body %s", method, path, w.Body)
	}
	return w.Code, out
}

func errorCode(out map[string]any) string {
	e, _ := out["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

func TestWebAPIAdapter(t *testing.T) {
	status, out := webAPIUnit(t, "GET", "/home/agents", "", "")
	if data, _ := out["data"].(map[string]any); status != 200 || out["page"] != "human-agents" || data["Own"] == nil {
		t.Fatalf("page: %d %v", status, out)
	}
	if status, out = webAPIUnit(t, "POST", "/home/profile", "application/json", `{"name":"웹 이름"}`); status != 200 || out["next"] != "/home" {
		t.Fatalf("redirect: %d %v", status, out)
	}
	if status, out = webAPIUnit(t, "GET", "/home/gone", "", ""); status != 401 || errorCode(out) != "invalid_auth" {
		t.Fatalf("expired session: %d %v", status, out)
	}
	if status, out = webAPIUnit(t, "POST", "/home/agents", "application/json", `{}`); status != 403 || errorCode(out) != "reauth_required" {
		t.Fatalf("reauth: %d %v", status, out)
	}
	for _, c := range []struct{ contentType, body, code string }{
		{"application/x-www-form-urlencoded", "name=%EC%9B%B9", "invalid_json"},
		{"application/json", `{"name":"a","name":"b"}`, "invalid_json"},
		{"application/json", `{"name":1}`, "invalid_schema"},
		{"application/json", `{"name":"웹 이름"} {}`, "invalid_json"},
		{"application/json", `{"name":"` + strings.Repeat("a", webAPIBodyLimit) + `"}`, "invalid_json"},
	} {
		if status, out = webAPIUnit(t, "POST", "/home/profile", c.contentType, c.body); status != 422 || errorCode(out) != c.code {
			t.Fatalf("strict body %q: %d %v", c.body[:min(len(c.body), 40)], status, out)
		}
	}
	if status, out = webAPIUnit(t, "POST", "/home/profile", "application/json", `{"name":"웹 이름"}`, "Sec-Fetch-Site", "cross-site"); status != 403 || errorCode(out) != "forbidden" {
		t.Fatalf("cross-site write: %d %v", status, out)
	}
	for _, path := range []string{"/owner", "/v1/registry", "/auth/google/callback", "//home/agents"} {
		if status, out = webAPIUnit(t, "GET", path, "", ""); status != 404 || errorCode(out) != "not_found" {
			t.Fatalf("%s outside the web API: %d %v", path, status, out)
		}
	}
}
