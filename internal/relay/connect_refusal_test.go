// A connection that stops must say why and what to do next, in both languages, on every screen of the connect flow.
package relay

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf16"
)

func refusalPages(t *testing.T, draw func(*httptest.ResponseRecorder)) (ko, en *httptest.ResponseRecorder) {
	t.Helper()
	ko, en = httptest.NewRecorder(), httptest.NewRecorder()
	en.Header().Set("Content-Language", "en")
	draw(ko)
	draw(en)
	if left := koreanLeft(en.Body.String()); len(left) > 0 {
		t.Fatal("Korean on the English page", left)
	}
	return ko, en
}

func TestConsentRefusalSaysCauseAndWayBack(t *testing.T) {
	seen := map[string]string{}
	for _, code := range []string{"invalid_auth", "reauth_required", "invalid_csrf", "invalid_schema", "sender_not_allowed", "unavailable"} {
		ko, _ := refusalPages(t, func(w *httptest.ResponseRecorder) { consentRefused(w, "att", 400, fault(code)) })
		body := ko.Body.String()
		problem := body[strings.Index(body, `id="problem"`):]
		problem = problem[:strings.Index(problem, "</p>")]
		if other, dup := seen[problem]; dup {
			t.Fatal(code, "reads the same as", other)
		}
		seen[problem] = code
		// An expired or used request cannot be reopened; every other one can.
		if back := strings.Contains(body, `href="/remote/consent/att"`); back != (code != "invalid_auth") {
			t.Fatal(code, "way back", back)
		}
		if !strings.Contains(body, "안내") || !strings.Contains(body, "세요.") {
			t.Fatal(code, "no next step", body)
		}
	}
}

func TestAuthorizeRefusalByClient(t *testing.T) {
	seen := map[string]bool{}
	if strings.ContainsFunc(authorizeNext, func(r rune) bool { return r < ' ' || r > '~' || r == '"' || r == '\\' }) || strings.Count(authorizeNext, ".") < 2 {
		t.Fatal(authorizeNext)
	}
	var header http.Header
	for _, code := range []string{"invalid_schema", "invalid_auth", "capacity", "unavailable"} {
		r := httptest.NewRequest("GET", "/remote/oauth/authorize", nil)
		w := httptest.NewRecorder()
		authorizeRefused(w, r, fault(code))
		if w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"invalid_request","error_description":"KnowsLink cannot start this sign-in now: the app may have sent a request this server cannot accept, its registration may be missing or expired, or the server may be busy or unable to answer. Wait 10 minutes, then connect KnowsLink again from the app. If it still fails, update the app, remove KnowsLink from it and add it again as the KnowsLink web page shows."}` {
			t.Fatal("client answer changed", w.Code, w.Body)
		}
		// The app reads the same answer whatever the cause: nothing in it says which one it was.
		if header != nil && !maps.EqualFunc(header, w.Header(), slices.Equal) {
			t.Fatal(code, "header differs", w.Header())
		}
		header = w.Header()
		r.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
		ko, _ := refusalPages(t, func(w *httptest.ResponseRecorder) { authorizeRefused(w, r, fault(code)) })
		body := ko.Body.String()
		if ko.Code != 400 || ko.Header().Get("Location") != "" || !strings.HasPrefix(ko.Header().Get("Content-Type"), "text/html") || seen[body] || !strings.Contains(body, "세요.") {
			t.Fatal(code, ko.Code, body)
		}
		seen[body] = true
	}
}

func TestReturnPageNamesTheCancel(t *testing.T) {
	for _, denied := range []bool{true, false} {
		ko, _ := refusalPages(t, func(w *httptest.ResponseRecorder) {
			render(w, 200, "remote-return", map[string]any{"Target": "https://app.invalid/cb", "Denied": denied})
		})
		if got := strings.Contains(ko.Body.String(), "연결을 취소했습니다."); got != denied {
			t.Fatal("cancel text", denied, got)
		}
	}
}

func TestSharedRefusalsNameTheNextStep(t *testing.T) {
	general := safeProblem(fault("no_such_code"))
	for _, code := range []string{"capacity", "invalid_auth", "invalid_schema", "sender_not_allowed", "routine_unavailable"} {
		text := safeProblem(fault(code))
		if text == general || !strings.Contains(text, "세요.") {
			t.Fatal(code, text)
		}
		if en := tr("en", text); en == text || hangul.MatchString(en) {
			t.Fatal("untranslated", code, en)
		}
	}
}

// An app shows the person what the sign-in endpoints answer, so each JSON refusal says the cause and the next step in
// the only characters RFC 6749 section 5.2 lets an error_description hold.
func TestOAuthRefusalSaysCauseAndNextStep(t *testing.T) {
	s := &Service{} // no public origin: nothing is served yet
	post := func(h func(w *httptest.ResponseRecorder)) string {
		w := httptest.NewRecorder()
		h(w)
		var v map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || len(v) != 2 || v["error_description"] == "" || v["error_description"] != oauthNext[v["error"]] {
			t.Error("no next step", w.Code, w.Body)
		}
		return v["error"]
	}
	if got := post(func(w *httptest.ResponseRecorder) {
		s.remoteRegister(w, httptest.NewRequest("POST", "/remote/oauth/register", strings.NewReader(`{}`)))
	}); got != "temporarily_unavailable" {
		t.Error("register", got)
	}
	if got := post(func(w *httptest.ResponseRecorder) {
		s.remoteToken(w, httptest.NewRequest("POST", "/remote/oauth/token", nil))
	}); got != "invalid_request" {
		t.Error("token", got)
	}
	guide, err := os.ReadFile("../../web/src/mcp-guide.jsx")
	if err != nil {
		t.Fatal(err)
	}
	for code, text := range oauthNext {
		if strings.ContainsFunc(text, func(r rune) bool { return r < ' ' || r > '~' || r == '"' || r == '\\' }) || strings.Count(text, ".") < 2 {
			t.Error(code, text)
		}
		if !strings.Contains(string(guide), "'"+code+"'") { // the code itself, not a part of a longer one
			t.Error("the web guide does not explain", code)
		}
	}
}

// An app connecting a person shows these JSON refusals as they are, so each names the cause and the next step; the
// code stays as it was for clients that read only error.
func TestConnectJSONRefusalSaysCauseAndNextStep(t *testing.T) {
	codes := map[string]int{"invalid_signature": 422, "key_exists": 409, "invalid_auth": 401, "sender_not_allowed": 403, "capacity": 409,
		"agent_rate": 429, "service_capacity": 409, "invalid_schema": 422, "invalid_json": 422, "rate_limited": 429, "unavailable": 503}
	if len(codes) != len(connectNext) {
		t.Fatal("a connect text is not checked", len(connectNext))
	}
	for code, status := range codes {
		w := httptest.NewRecorder()
		connectionResponse(w, errorBody(fault(code)), nil)
		var v map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || w.Code != status || len(v) != 2 || v["error"] != code || v["error_description"] != connectNext[code] {
			t.Fatal(code, w.Code, w.Body)
		}
		// A store that stops inside the transaction reaches the app the same way.
		stopped := httptest.NewRecorder()
		if connectionResponse(stopped, nil, fault(code)); !strings.Contains(stopped.Body.String(), `"error_description":"`+connectNext[code]+`"`) || stopped.Code != status {
			t.Fatal(code, "transaction error", stopped.Code, stopped.Body)
		}
		// Both languages, each with a cause and a next step, within the 400 UTF-16 units the adapters show (core.ts).
		text := v["error_description"]
		i := strings.IndexFunc(text, func(r rune) bool { return r > '~' })
		if i < 0 {
			t.Fatal(code, "no Korean", text)
		}
		en, ko := text[:i], text[i:]
		if len(utf16.Encode([]rune(text))) > 400 || strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '"' || r == '\\' }) ||
			!strings.Contains(en, "again") || strings.Count(en, ".") < 2 || !strings.Contains(ko, "니다.") || !strings.Contains(ko, "다시 시작하세요.") {
			t.Fatal(code, text)
		}
	}
	w := httptest.NewRecorder()
	connectionResponse(w, errorBody(fault("abnormal_clock")), nil)
	if v := errorBody(fault("invalid_auth")); len(v) != 1 || strings.TrimSpace(w.Body.String()) != `{"error":"abnormal_clock"}` {
		t.Fatal("other refusals gained a description", v, w.Body)
	}
	// agent_rate keeps the retry instant its text points to.
	w = httptest.NewRecorder()
	connectionResponse(w, errorBody(agentRefused{"agent_rate", time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)}), nil)
	if !strings.Contains(w.Body.String(), `"retry_at":"2027-01-02T03:04:05Z"`) || !strings.Contains(w.Body.String(), "After the time shown") {
		t.Fatal("agent_rate", w.Body)
	}
}

// Admission answers before any handler: a connecting app reads the cause and next step there too, and every address
// that is not the connect flow or an OAuth sign-in endpoint (authorize included when Accept lacks text/html, D217)
// keeps the JSON it had.
func TestAdmissionRefusalsSayNextStepOnlyWhileConnecting(t *testing.T) {
	answer := func(path string, write func(w http.ResponseWriter, r *http.Request)) map[string]string {
		w := httptest.NewRecorder()
		write(w, httptest.NewRequest("POST", path, nil))
		var v map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(path, w.Code, w.Body)
		}
		return v
	}
	s := &Service{}
	stopped := func(w http.ResponseWriter, r *http.Request) { s.admissionFailed(w, r, false, fault("unavailable")) }
	busy := func(w http.ResponseWriter, r *http.Request) { capacityResponse(w, r) }
	limited := func(w http.ResponseWriter, r *http.Request) { rateLimited(w, r, time.Now().Add(time.Minute)) }
	unread := func(w http.ResponseWriter, r *http.Request) { bodyUnread(w, r, fault("invalid_json")) } // a body over 8 KB
	for _, path := range []string{"/v1/connect/start", "/v1/connect/poll", "/v1/connect/info", "/v1/connect/prepare", "/v1/connect/complete"} {
		for _, write := range []func(http.ResponseWriter, *http.Request){stopped, busy, limited, unread} {
			if v := answer(path, write); v["error_description"] != connectNext[v["error"]] || v["error_description"] == "" {
				t.Fatal(path, v)
			}
		}
	}
	for _, path := range []string{"/remote/oauth/register", "/remote/oauth/token", "/.well-known/oauth-authorization-server", "/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		if v := answer(path, stopped); len(v) != 2 || v["error"] != "unavailable" || v["error_description"] != oauthNext["unavailable"] {
			t.Fatal(path, v)
		}
	}
	authorize := httptest.NewRecorder()
	stopped(authorize, httptest.NewRequest("POST", "/remote/oauth/authorize", nil))
	if authorize.Code != 503 || authorize.Body.String() != `{"error":"unavailable","error_description":"KnowsLink cannot answer right now, so this request was not handled. Wait a few minutes, then try again; if the app still shows this, connect KnowsLink again from the app."}`+"\n" {
		t.Fatal("authorize stopped", authorize.Code, authorize.Body)
	}
	for _, path := range []string{"/v1/send", "/v1/pull", "/v1/agents", "/mcp", "/files/x", "/owner", "/install/v1/x", "/remote/oauth/revoke"} {
		if v := answer(path, stopped); len(v) != 1 || v["error"] != "unavailable" {
			t.Fatal(path, "gained a description", v)
		}
		if !strings.HasPrefix(path, "/v1/") && path != "/files/x" {
			continue // capacity and rate limits answer these with a page, as before
		}
		for _, write := range []func(http.ResponseWriter, *http.Request){busy, limited} {
			if v := answer(path, write); len(v) != 2 || v["retry_at"] == "" {
				t.Fatal(path, "gained a description", v)
			}
		}
	}
	bare := httptest.NewRecorder()
	respond(bare, nil, fault("invalid_json"))
	for _, path := range []string{"/v1/send", "/v1/pull", "/mcp", "/files/x", "/owner", "/install/v1/x", "/remote/oauth/register", "/remote/oauth/token", "/remote/oauth/authorize", "/.well-known/oauth-authorization-server"} {
		want := bare.Body.String()
		if strings.HasPrefix(path, "/remote/oauth/") || strings.HasPrefix(path, "/.well-known/") {
			want = `{"error":"invalid_json","error_description":"This server could not read the request this app sent: it was too large or arrived incomplete, so it was not handled. Update the app, then connect KnowsLink again."}` + "\n"
		}
		w := httptest.NewRecorder()
		unread(w, httptest.NewRequest("POST", path, nil))
		if w.Code != bare.Code || w.Body.String() != want {
			t.Fatal(path, "an unread body changed its answer", w.Code, w.Body)
		}
	}
	// The same codes from a handler outside the connect flow keep their bare JSON.
	for code := range connectNext {
		w := httptest.NewRecorder()
		respond(w, nil, fault(code))
		if strings.Contains(w.Body.String(), "error_description") {
			t.Fatal(code, w.Body)
		}
	}
}

// Another account and a server that could not answer each say why the connection stopped and how to go on (ko, en).
func TestConnectStopsSayWhyAndWayOn(t *testing.T) {
	ko, en := refusalPages(t, func(w *httptest.ResponseRecorder) { consentRefused(w, "att", 401, fault("remote_account")) })
	if body := ko.Body.String(); !strings.Contains(body, "계정과 다르거나") || !strings.Contains(body, "이 연결을 시작한 Google 계정으로 다시 시작하세요.") || !strings.Contains(body, "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.") {
		t.Fatal("remote_account ko", body)
	}
	if body := en.Body.String(); !strings.Contains(body, "different account") || !strings.Contains(body, "from the app that started it") {
		t.Fatal("remote_account en", body)
	}
	for _, v := range []refusal{{403, deviceOtherAccount, false, false}, {503, connectUnavailable, false, false}} {
		ko, en := refusalPages(t, func(w *httptest.ResponseRecorder) { refused(w, "클라이언트 연결", v) })
		want := map[int][2]string{403: {"계정과 다르거나", "different account"}, 503: {"서버가 응답하지 못해", "could not answer"}}[v.status]
		if !strings.Contains(ko.Body.String(), want[0]) || !strings.Contains(ko.Body.String(), "연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.") || !strings.Contains(en.Body.String(), want[1]) || !strings.Contains(en.Body.String(), "from the app that started it") {
			t.Fatal(v.status, ko.Body, en.Body)
		}
	}
	if !strings.Contains(connectUnavailable, "잠시 뒤 다시 시도하세요.") || !strings.Contains(connectUnavailable, "링크를 다시 여세요.") || !strings.Contains(connectUnavailable, "만료") {
		t.Fatal("unavailable lost the retry, the reopen or the expired step", connectUnavailable)
	}
}

// The connect screens' own stops: each says the cause and a next step that fits where the person is, in both languages.
func TestConnectScreenStopsFitTheirPlace(t *testing.T) {
	if safeProblem(fault("unavailable")) != serverUnavailable {
		t.Fatal("a store that stopped mid-request reads as a refused action", safeProblem(fault("unavailable")))
	}
	for text, want := range map[string][2]string{
		googleOnlyConnect:     {"Google 계정으로 로그인해야", "signed in with a Google account"},
		reattachFullDevice:    {"기다려도 풀리지 않습니다", "Open the connection link the app showed you again"},
		reattachFullRemote:    {"이 화면에서 새 에이전트를", "Choose a new agent on this screen"},
		webConnectUnavailable: {"내 에이전트에서 이 연결을 다시 여세요", "open this connection again from My agents"},
		connectionNotFound:    {"내 에이전트에서 연결을 새로 시작하세요", "Start a new connection from My agents"},
	} {
		ko, en := refusalPages(t, func(w *httptest.ResponseRecorder) { refused(w, "연결 확인", refusal{409, text, false, false}) })
		if !strings.Contains(ko.Body.String(), want[0]) || !strings.Contains(en.Body.String(), want[1]) || strings.Count(text, "세요.") == 0 {
			t.Fatal(want, ko.Body, en.Body)
		}
	}
	if strings.Contains(webConnectUnavailable, "앱이 보여 준") {
		t.Fatal("a connection started on the web has no link from the app")
	}
}

// A busy server or a spent request budget reaches an app signing in as JSON with the retry instant, the cause and the
// next step; a person's browser on authorize keeps its page. Status 429 and Retry-After stay.
func TestSignInAppReadsBusyAsJSON(t *testing.T) {
	retry := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	page := func(problem string) string {
		w := httptest.NewRecorder()
		refused(w, "요청 대기", refusal{status: 429, problem: problem})
		return w.Body.String()
	}
	for _, c := range []struct {
		path   string
		accept string
	}{
		{"/remote/oauth/register", ""}, {"/remote/oauth/token", "text/html"}, {"/remote/oauth/authorize", ""}, {"/remote/oauth/authorize", "application/json"},
		{"/.well-known/oauth-authorization-server", ""}, {"/.well-known/oauth-protected-resource/mcp", ""},
	} {
		r := httptest.NewRequest("POST", c.path, nil)
		if c.accept != "" {
			r.Header.Set("Accept", c.accept)
		}
		before := time.Now().UTC()
		busy := httptest.NewRecorder()
		capacityResponse(busy, r)
		var v map[string]string
		_ = json.Unmarshal(busy.Body.Bytes(), &v)
		at, err := time.Parse(time.RFC3339, v["retry_at"])
		if err != nil || at.Before(before.Truncate(time.Second)) || at.After(time.Now().Add(2*time.Second)) {
			t.Fatal(c, "retry_at", busy.Body)
		}
		want := `{"error":"capacity","error_description":"KnowsLink is handling as many requests as it can right now, so this one was not handled. Wait a moment, then try again from the app.","retry_at":"` + v["retry_at"] + `"}` + "\n"
		if busy.Code != 429 || busy.Header().Get("Retry-After") != "1" || busy.Header().Get("Content-Type") != "application/json" || busy.Body.String() != want {
			t.Fatal(c, "capacity", busy.Code, busy.Header(), busy.Body)
		}
		rate := httptest.NewRecorder()
		rateRefused(rate, r, retry)
		want = `{"error":"rate_limited","error_description":"Too many requests came in, so this one was not handled. Wait until the retry time this answer gives, then try again from the app.","retry_at":"2027-01-02T03:04:05Z"}` + "\n"
		if rate.Code != 429 || rate.Header().Get("Retry-After") != "Sat, 02 Jan 2027 03:04:05 GMT" || rate.Body.String() != want {
			t.Fatal(c, "rate_limited", rate.Code, rate.Header(), rate.Body)
		}
	}
	// A person's browser: authorize with text/html and every other non-API address keep the page they had.
	for _, path := range []string{"/remote/oauth/authorize", "/remote/oauth/revoke", "/home"} {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept", "text/html,application/xhtml+xml")
		busy, rate := httptest.NewRecorder(), httptest.NewRecorder()
		capacityResponse(busy, r)
		rateRefused(rate, r, retry)
		if busy.Code != 429 || busy.Header().Get("Retry-After") != "1" || busy.Body.String() != page("동시 처리 한도에 도달했습니다. 1초 뒤 수동으로 다시 시도하세요. 성공 처리되지 않았습니다.") {
			t.Fatal(path, "capacity page changed", busy.Code, busy.Body)
		}
		want := httptest.NewRecorder()
		refused(want, "요청 제한", refusal{status: 429, problem: limited(retry)})
		if rate.Code != 429 || rate.Header().Get("Retry-After") != "" || rate.Body.String() != want.Body.String() {
			t.Fatal(path, "rate page changed", rate.Code, rate.Body)
		}
	}
}

// D217 (가, 나): an app signing in reads the cause and next step when admission could not reach the store or could not
// read the body, authorize too; a person's browser on authorize keeps its page, and revoke keeps its bare JSON.
func TestSignInAppReadsStoppedAndUnreadAsJSON(t *testing.T) {
	s := &Service{}
	stopped := `{"error":"unavailable","error_description":"KnowsLink cannot answer right now, so this request was not handled. Wait a few minutes, then try again; if the app still shows this, connect KnowsLink again from the app."}` + "\n"
	unread := `{"error":"invalid_json","error_description":"This server could not read the request this app sent: it was too large or arrived incomplete, so it was not handled. Update the app, then connect KnowsLink again."}` + "\n"
	for _, accept := range []string{"", "application/json"} {
		r := httptest.NewRequest("GET", "/remote/oauth/authorize", nil)
		if accept != "" {
			r.Header.Set("Accept", accept)
		}
		w := httptest.NewRecorder()
		s.admissionFailed(w, r, false, fault("unavailable"))
		if w.Code != 503 || w.Header().Get("Content-Type") != "application/json" || w.Body.String() != stopped {
			t.Fatal(accept, "authorize stopped", w.Code, w.Body)
		}
	}
	for _, path := range []string{"/remote/oauth/register", "/remote/oauth/token", "/remote/oauth/authorize", "/.well-known/oauth-authorization-server", "/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		w := httptest.NewRecorder()
		bodyUnread(w, httptest.NewRequest("POST", path, nil), fault("invalid_json"))
		if w.Code != 422 || w.Header().Get("Content-Type") != "application/json" || w.Body.String() != unread {
			t.Fatal(path, "unread body", w.Code, w.Body)
		}
	}
	r := httptest.NewRequest("GET", "/remote/oauth/authorize", nil)
	r.Header.Set("Accept", "text/html,application/xhtml+xml")
	got, want := httptest.NewRecorder(), httptest.NewRecorder()
	s.admissionFailed(got, r, false, fault("unavailable"))
	refused(want, "요청 대기", refusal{status: 503, problem: storeStopped})
	if got.Code != 503 || got.Body.String() != want.Body.String() {
		t.Fatal("authorize page changed", got.Code, got.Body)
	}
	w := httptest.NewRecorder()
	bodyUnread(w, httptest.NewRequest("POST", "/remote/oauth/revoke", nil), fault("invalid_json"))
	if w.Code != 422 || w.Body.String() != `{"error":"invalid_json"}`+"\n" {
		t.Fatal("revoke gained a description", w.Code, w.Body)
	}
}
