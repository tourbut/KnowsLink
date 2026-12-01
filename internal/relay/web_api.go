// /web/api serves the session pages and their form actions as JSON for the web app. Each request runs the same
// route, admission budget, cross-origin (CSRF) check, session, re-check and handler as the HTML form; only the
// request body and the response are reshaped, so no page or action logic is duplicated here.
package relay

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
)

const webAPIPrefix = "/web/api"

// webAPIBodyLimit is the largest form body any session action reads (conversation text, HP-10).
const webAPIBodyLimit = 16384

// webAPIPath lists the browser routes the web app may reach. Agent, owner, install and OAuth token APIs stay off
// this prefix, and the Google callback stays a top-level browser redirect.
func webAPIPath(p string) bool {
	if p == "/" || strings.HasPrefix(p, "/lang/") {
		return true
	}
	if p == "/auth/google/callback" {
		return false
	}
	for _, prefix := range []string{"/auth/", "/home", "/connect/", "/remote/consent/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// webAPI strips the prefix and hands the request to the HTML stack with a writer that answers in JSON. It reads
// nothing: boundedHTTP receives and converts the body (webForm) and the stack refuses paths outside webAPIPath, so
// both pass admission and get the shared security headers. A refused path keeps its prefix so no route matches it.
func webAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if path := strings.TrimPrefix(r.URL.Path, webAPIPrefix); webAPIPath(path) {
			r = r.Clone(r.Context())
			r.URL.Path, r.URL.RawPath = path, ""
		}
		next.ServeHTTP(&apiWriter{ResponseWriter: w}, r)
	})
}

// webBody receives a web API request body under its limit; a POST's JSON object becomes the urlencoded form body.
func webBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, webAPIBodyLimit))
	if err != nil {
		return nil, fault("invalid_json")
	}
	if r.Method != "POST" {
		return raw, nil
	}
	return webForm(r, raw)
}

// webForm turns a strict JSON object of strings into the urlencoded body the form handlers already parse. JSON is
// required, so a cross-site page cannot send it without a CORS preflight this server never grants.
func webForm(r *http.Request, raw []byte) ([]byte, error) {
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
		return nil, fault("invalid_json")
	}
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	fields := map[string]string{}
	if err := Strict(raw, &fields); err != nil {
		return nil, err
	}
	form := url.Values{}
	for k, v := range fields {
		form.Set(k, v)
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return []byte(form.Encode()), nil
}

// apiWriter answers in JSON what the HTML handler writes: a rendered page (see render), a redirect, or a bare status.
type apiWriter struct {
	http.ResponseWriter
	sent bool
}

func (w *apiWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// WriteHeader reshapes a response the handler did not render: a redirect becomes the next page to open, any other
// status a bare error object.
func (w *apiWriter) WriteHeader(status int) {
	if w.sent {
		return
	}
	if status >= 300 && status < 400 {
		next := w.Header().Get("Location")
		w.Header().Del("Location")
		w.send(200, map[string]any{"next": next})
		return
	}
	w.fail(status, "", "", nil)
}

// Write drops the HTML or text body; the JSON answer went out with the status.
func (w *apiWriter) Write(b []byte) (int, error) {
	if !w.sent {
		w.WriteHeader(200)
	}
	return len(b), nil
}

func (w *apiWriter) send(status int, body any) {
	raw, err := json.Marshal(body)
	if err != nil {
		status, raw = 500, []byte(`{"error":{"code":"internal","message":"","data":null}}`)
	}
	h := w.Header()
	h.Del(langSavedHeader)
	h.Del(langUnsavedHeader)
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.sent = true
	w.ResponseWriter.WriteHeader(status)
	_, _ = w.ResponseWriter.Write(raw)
}

// The error object has the internal API's keys (code, message, data). code is the server's reason string, the value the
// internal API carries in data.reason: a refused page's Reason, a JSON refusal's error, or else this status code.
var statusCodes = map[int]string{400: "invalid_json", 401: "invalid_auth", 403: "forbidden", 404: "not_found", 405: "method_not_allowed", 409: "conflict", 410: "gone", 413: "too_large", 422: "invalid_input", 429: "rate_limited", 503: "unavailable"}

func (w *apiWriter) fail(status int, code, message string, data any) {
	if status < 400 {
		status = 500 // a body written without a page or redirect is never a success
	}
	if code == "" {
		code = statusCodes[status]
	}
	if code == "" {
		code = "error"
	}
	w.send(status, map[string]any{"error": map[string]any{"code": code, "message": message, "data": data}})
}

// view answers a rendered page: its view data on success, or the refusal with the same status, problem and kept input.
func (w *apiWriter) view(status int, name string, v map[string]any) {
	if status < 400 {
		w.send(status, map[string]any{"page": name, "data": v})
		return
	}
	code, _ := v["Reason"].(string) // "Code" is the member's friend code in person views
	if reauth, _ := v["Reauth"].(bool); reauth {
		code = "reauth_required"
	}
	message, _ := v["Problem"].(string)
	w.fail(status, code, message, map[string]any{"page": name, "view": v})
}

// apiOf finds the web API writer under the response wrappers, or nil for an HTML request.
func apiOf(w http.ResponseWriter) *apiWriter {
	for {
		switch v := w.(type) {
		case *apiWriter:
			return v
		case interface{ Unwrap() http.ResponseWriter }:
			w = v.Unwrap()
		default:
			return nil
		}
	}
}
