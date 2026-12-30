//go:build integration

// Internal MCP API (SAR-MCP-RUST-API-001-DEV) over real HTTP, using the black-box fixture.
package relay

import (
	"context"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// The internal listener: shared-secret gate, Bearer re-verification, {result}/{error} answers and CF-Connecting-IP trust.
func TestInternalMCPAPI(t *testing.T) {
	b := newBlackbox(t)
	secret := strings.Repeat("k", 40)
	internal := httptest.NewServer(b.s.InternalHandler(secret))
	defer internal.Close()
	token := b.mint()
	call := func(path, token, body string, headers ...string) mcpReply {
		t.Helper()
		return b.do("POST", internal.URL+path, token, body, append([]string{InternalSecretHeader, secret}, headers...)...)
	}
	for _, wrong := range []string{"", "wrong", secret + "x"} {
		r := b.do("POST", internal.URL+"/internal/mcp/auth", token, `{}`, InternalSecretHeader, wrong)
		r.plain(t, 403, `{"error":"internal_auth"}`)
	}
	closed := httptest.NewServer(b.s.InternalHandler(""))
	defer closed.Close()
	if r := b.do("POST", closed.URL+"/internal/mcp/auth", token, `{}`); r.status != 403 {
		r.fail(t, "empty secret must refuse everything")
	}
	answer := func(r mcpReply, key string) map[string]any {
		t.Helper()
		v, ok := r.body[key].(map[string]any)
		if r.status != 200 || !ok || !slices.Equal(jsonKeys(r.body), []string{key}) {
			r.fail(t, "internal "+key)
		}
		return v
	}
	answer(call("/internal/mcp/auth", token, ``), "result")
	r := call("/internal/mcp/auth", "wrong", ``)
	r.plain(t, 401, `{"error":"invalid_token"}`)
	if r.header.Get("WWW-Authenticate") != remoteChallenge() {
		t.Fatal("internal challenge")
	}
	v := answer(call("/internal/mcp/tools/knowslink_status", token, `{"name":"knowslink_status","arguments":{}}`), "result")
	if v["isError"] != false || v["structuredContent"].(map[string]any)["automatic_send"] != false {
		t.Fatal("internal tool", v)
	}
	for body, reason := range map[string]string{
		`{"name":"knowslink_send","arguments":{}}`:             "invalid_schema", // path and params.name disagree
		`{"name":"knowslink_status","arguments":{},"extra":1}`: "invalid_schema",
		`{"name":"knowslink_status","arguments":{"x":1}}`:      "invalid_schema",
		`{"name":"knowslink_status","arguments":{}} trailing`:  "invalid_schema",
		``: "invalid_schema",
	} {
		e := answer(call("/internal/mcp/tools/knowslink_status", token, body), "error")
		message := "Request refused" // the call itself is malformed, so no tool's rule explains it
		if strings.Contains(body, `"x":1`) {
			message = "Request refused: this tool takes no arguments."
		}
		if e["code"] != float64(-32602) || e["message"] != message || e["data"].(map[string]any)["reason"] != reason {
			t.Fatal("internal refusal", body, e)
		}
	}
	e := answer(call("/internal/mcp/tools/knowslink_nope", token, `{"name":"knowslink_nope","arguments":{}}`), "error")
	if e["data"].(map[string]any)["reason"] != "unsupported_method" {
		t.Fatal("unknown tool", e)
	}
	meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/events":{}}}}`
	if v := answer(call("/internal/mcp/events/list", token, `{`+meta+`}`), "result"); !strings.Contains(string(mustJSON(v)), `"delivery":["webhook","poll","push"]`) {
		t.Fatal("internal events/list beta", v)
	}
	if v := answer(call("/internal/mcp/events/list", token, ``), "result"); !strings.Contains(string(mustJSON(v)), `"delivery":["webhook"]`) {
		t.Fatal("internal events/list legacy", v)
	}
	if v := answer(call("/internal/mcp/events/poll", token, `{"name":"knowslink.text.arrived","cursor":null,`+meta+`}`), "result"); v["nextPollMs"] != float64(30000) {
		t.Fatal("internal poll", v)
	}
	e = answer(call("/internal/mcp/events/subscribe", token, `{"name":"knowslink.text.arrived","arguments":{},"delivery":{"mode":"webhook","url":"https://127.0.0.1/callback","secret":"whsec_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="},`+meta+`}`), "error")
	if e["code"] != float64(-32027) || e["message"] != "Callback verification failed" {
		t.Fatal("internal subscribe", e)
	}
	answer(call("/internal/mcp/events/unsubscribe", token, `{"name":"knowslink.text.arrived","arguments":{},"delivery":{"url":"https://127.0.0.1/callback"}}`), "result")
	if r := call("/internal/mcp/events/subscribe", "wrong", `{}`); r.status != 401 {
		r.fail(t, "internal subscribe without token")
	}
	e = answer(call("/internal/mcp/events/nope", token, `{}`), "error")
	if e["data"].(map[string]any)["reason"] != "unsupported_method" {
		t.Fatal("unknown events op", e)
	}
	// Revocation is seen by the very next internal call.
	if r := b.do("POST", b.public+"/remote/oauth/revoke", "", url.Values{"client_id": {"client"}, "token": {token}}.Encode(), "Content-Type", "application/x-www-form-urlencoded"); r.status != 200 {
		r.fail(t, "revoke")
	}
	if r := call("/internal/mcp/tools/knowslink_status", token, `{"name":"knowslink_status","arguments":{}}`); r.status != 401 || r.header.Get("WWW-Authenticate") != remoteChallenge() {
		r.fail(t, "revoked internal call")
	}
	// Anonymous internal calls are rate-keyed by the forwarded client IP; the public listener ignores the header.
	b.s.ClientIPHeader = ""
	forwarded := httptest.NewRequest("POST", "/internal/mcp/auth", nil)
	forwarded.Header.Set("CF-Connecting-IP", "203.0.113.9")
	if got := b.s.clientIP(forwarded); got == "203.0.113.9" {
		t.Fatal("public request trusted CF-Connecting-IP")
	}
	if got := b.s.clientIP(forwarded.WithContext(context.WithValue(forwarded.Context(), internalListener{}, true))); got != "203.0.113.9" {
		t.Fatal("internal request ignored CF-Connecting-IP", got)
	}
}
