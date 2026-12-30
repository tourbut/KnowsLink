//go:build integration

// Black-box /mcp compatibility (SAR-MCP-RUST-001): MCP-level answers (status, JSON keys, codes, data.reason,
// WWW-Authenticate) over real HTTP. KNOWSLINK_MCP_URL points the /mcp checks at another implementation (the Rust shell),
// which must call this relay's internal listener at KNOWSLINK_MCP_INTERNAL_ADDR with KNOWSLINK_MCP_INTERNAL_SECRET;
// by default the Go relay's own /mcp is the target. Tokens are minted and revoked through the shared test DB.
package relay

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

const blackboxOrigin = "https://relay.example"

type blackbox struct {
	t      *testing.T
	s      *Service
	public string // the Go relay's public listener
	mcp    string // the /mcp under test
}

type mcpReply struct {
	status int
	header http.Header
	raw    string
	body   map[string]any
}

func newBlackbox(t *testing.T) *blackbox {
	t.Helper()
	s, _ := identityService(t, messagePool(t))
	s.Mail = nil
	s.Google = &GoogleLogin{config: oauth2.Config{RedirectURL: blackboxOrigin + "/auth/google/callback"}}
	s.Sealer = testSealer(t, 7)
	public := httptest.NewServer(s.Handler())
	t.Cleanup(public.Close)
	b := &blackbox{t: t, s: s, public: public.URL, mcp: os.Getenv("KNOWSLINK_MCP_URL")}
	if b.mcp == "" {
		b.mcp = public.URL + "/mcp"
	} else {
		ln, err := net.Listen("tcp", os.Getenv("KNOWSLINK_MCP_INTERNAL_ADDR"))
		if err != nil {
			t.Fatal(err)
		}
		internal := &http.Server{Handler: s.InternalHandler(os.Getenv("KNOWSLINK_MCP_INTERNAL_SECRET"))}
		go func() { _ = internal.Serve(ln) }()
		t.Cleanup(func() { _ = internal.Close() })
	}
	return b
}

// mint approves a fresh installation (its own agent, so its own 40/minute member bucket) and returns its access token.
func (b *blackbox) mint() string {
	b.t.Helper()
	var token string
	b.s.mutateState(b.t, func(st *State) {
		owner := "owner_" + randomToken()[:12]
		st.Owners[owner] = &Owner{Active: true}
		st.Members[owner] = &Member{Owner: owner, Active: true}
		_, _, token, _ = remoteFixture(b.t, st, owner, time.Now().UTC())
	})
	return token
}

func (b *blackbox) do(method, target, token, body string, headers ...string) mcpReply {
	b.t.Helper()
	r, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		if headers[i+1] != "" {
			r.Header.Set(headers[i], headers[i+1])
		}
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := mcpReply{status: res.StatusCode, header: res.Header, raw: string(raw)}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func (b *blackbox) post(token, body string, headers ...string) mcpReply {
	return b.do("POST", b.mcp, token, body, headers...)
}

// modern sends a 2026-07-28 request with matching metadata headers; caps is the clientCapabilities JSON.
func (b *blackbox) modern(token, method, name, params, caps string) mcpReply {
	b.t.Helper()
	meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":` + caps + `}`
	return b.post(token, `{"jsonrpc":"2.0","id":9,"method":"`+method+`","params":{`+params+meta+`}}`, "MCP-Protocol-Version", "2026-07-28", "Mcp-Method", method, "Mcp-Name", name)
}

func jsonKeys(m map[string]any) []string { return slices.Sorted(maps.Keys(m)) }

func (r mcpReply) fail(t *testing.T, why string) {
	t.Helper()
	t.Fatalf("%s: %d %s", why, r.status, r.raw)
}

// result checks a JSON-RPC success: envelope keys, then each want as a substring of the raw body, none of absent.
func (r mcpReply) result(t *testing.T, want []string, absent ...string) map[string]any {
	t.Helper()
	res, ok := r.body["result"].(map[string]any)
	if r.status != 200 || !ok || !slices.Equal(jsonKeys(r.body), []string{"id", "jsonrpc", "result"}) || r.body["jsonrpc"] != "2.0" {
		r.fail(t, "not a JSON-RPC result")
	}
	for i, s := range append(want, absent...) {
		if strings.Contains(r.raw, s) != (i < len(want)) {
			r.fail(t, "body (want present: first "+fmt.Sprint(len(want))+") "+s)
		}
	}
	return res
}

// rpcError checks a JSON-RPC error: HTTP status, envelope and error keys, code, message and data.reason ("" = no data).
func (r mcpReply) rpcError(t *testing.T, status int, code float64, message, reason string) map[string]any {
	t.Helper()
	e, ok := r.body["error"].(map[string]any)
	if r.status != status || !ok || !slices.Equal(jsonKeys(r.body), []string{"error", "id", "jsonrpc"}) || e["code"] != code || e["message"] != message {
		r.fail(t, "error shape")
	}
	wantKeys := []string{"code", "message"}
	if reason != "" || e["data"] != nil {
		wantKeys = []string{"code", "data", "message"}
	}
	if !slices.Equal(jsonKeys(e), wantKeys) {
		r.fail(t, "error keys")
	}
	if reason != "" {
		d, _ := e["data"].(map[string]any)
		if !slices.Equal(jsonKeys(d), []string{"reason"}) || d["reason"] != reason {
			r.fail(t, "data.reason")
		}
	}
	return e
}

// plain checks a non-JSON-RPC HTTP answer such as {"error":"invalid_token"}.
func (r mcpReply) plain(t *testing.T, status int, body string) {
	t.Helper()
	if r.status != status || strings.TrimSpace(r.raw) != body {
		r.fail(t, "plain answer")
	}
}

func remoteChallenge() string {
	return `Bearer resource_metadata="` + blackboxOrigin + `/.well-known/oauth-protected-resource", scope="` + remoteScope + `", error="invalid_token", error_description="Connect your Google account"`
}

func TestMCPBlackboxLegacy(t *testing.T) {
	b := newBlackbox(t)
	token := b.mint()
	for _, v := range []string{"2025-03-26", "2025-06-18", "2025-11-25"} {
		res := b.post(token, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"`+v+`","capabilities":{},"clientInfo":{"name":"legacy","version":"1"}}}`).result(t, nil, "resultType", "ttlMs")
		if !slices.Equal(jsonKeys(res), []string{"capabilities", "protocolVersion", "serverInfo"}) || res["protocolVersion"] != v {
			t.Fatal("initialize", v, res)
		}
	}
	// 2024-11-05 is not served: initialize answers the default revision.
	b.post(token, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`).result(t, []string{`"protocolVersion":"2025-11-25"`})
	if r := b.post(token, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, "MCP-Protocol-Version", "2025-06-18"); r.status != 202 || r.raw != "" {
		r.fail(t, "notification")
	}
	b.post(token, `{"jsonrpc":"2.0","id":2,"method":"ping"}`).result(t, []string{`"result":{}`})
	b.post(token, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, "MCP-Protocol-Version", "2025-06-18").result(t, []string{"knowslink_status", "knowslink_send", "knowslink_receive", "knowslink_ack", `"additionalProperties":false`}, "resultType", "ttlMs", "cacheScope")
	b.post(token, `{"jsonrpc":"2.0","id":3,"method":"resources/list"}`).rpcError(t, 200, -32602, "Request refused", "unsupported_method")
	b.post(token, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"knowslink_status","arguments":{}}}`).result(t, []string{"automatic_send", `"isError":false`, `"structuredContent"`}, "resultType")
	b.post(token, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"knowslink_nope","arguments":{}}}`).rpcError(t, 200, -32602, "Request refused", "unsupported_method")
	// Unknown fields are refused at every level: tool arguments, tools/call params and the envelope.
	b.post(token, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"knowslink_status","arguments":{"x":1}}}`).rpcError(t, 200, -32602, "Request refused: this tool takes no arguments.", "invalid_schema")
	b.post(token, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"knowslink_status","arguments":{},"extra":1}}`).rpcError(t, 200, -32602, "Request refused", "invalid_schema")
	b.post(token, `{"jsonrpc":"2.0","id":6,"method":"ping","extra":1}`).plain(t, 400, `{"error":"invalid_request"}`)
	b.post(token, `{"jsonrpc":"1.0","id":6,"method":"ping"}`).plain(t, 400, `{"error":"invalid_request"}`)
	b.post(token, `{"jsonrpc":"2.0","id":6,"method":"tools/list"`).plain(t, 400, `{"error":"invalid_request"}`)
	// A 4096-byte text JSON-escaped as \uXXXX exceeds 8 KiB but stays within the raw envelope budget; past it, the body is refused.
	long := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"knowslink_send","arguments":{"to":"agent_unknown","text":"` + strings.Repeat(`\ud55c`, 1365) + `x","idempotency_key":"remote-long-key-01"}}}`
	if len(long) <= 8192 || len(long) > rawEnvelopeLimit {
		t.Fatal("long fixture size", len(long))
	}
	if r := b.post(token, long); r.status != 200 || r.body["jsonrpc"] != "2.0" {
		r.fail(t, "long text")
	}
	b.post(token, `{"jsonrpc":"2.0","id":8,"method":"ping","params":{"pad":"`+strings.Repeat("x", rawEnvelopeLimit)+`"}}`).plain(t, 422, `{"error":"invalid_json"}`)
	// OpenAI-format subscribe to a non-public callback fails verification with -32015 and the reason.
	b.post(token, `{"jsonrpc":"2.0","id":4,"method":"events/subscribe","params":{"name":"knowslink.text.arrived","arguments":{},"delivery":{"mode":"webhook","url":"https://127.0.0.1/callback","secret":"whsec_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}}}`).rpcError(t, 200, -32015, "Callback verification failed", "")
	b.post(token, `{"jsonrpc":"2.0","id":4,"method":"events/subscribe","params":{"name":"knowslink.text.arrived","arguments":{},"delivery":{"mode":"webhook","url":"http://callback.example/x","secret":"x"}}}`).rpcError(t, 200, -32602, "Request refused", "invalid_schema")
	b.post(token, `{"jsonrpc":"2.0","id":3,"method":"events/list"}`).result(t, []string{remoteEvent, `"delivery":["webhook"]`})
}

func TestMCPBlackboxModern(t *testing.T) {
	b := newBlackbox(t)
	token := b.mint()
	b.modern(token, "server/discover", "", "", "{}").result(t, []string{"untrusted data", `"supportedVersions":["2026-07-28"]`, `"events":{}`, `"extensions":{"io.modelcontextprotocol/events":{}}`, `"resultType":"complete"`, `"ttlMs":300000`, `"cacheScope":"public"`, `"io.modelcontextprotocol/serverInfo":{"name":"knowslink","version":"1.0.0"}`}, "io.modelcontextprotocol/skills", `"resources"`)
	b.modern(token, "ping", "", "", "{}").result(t, []string{`"resultType":"complete"`}, "ttlMs")
	b.modern(token, "tools/list", "", "", "{}").result(t, []string{`"resultType":"complete"`, `"ttlMs":300000`, `"cacheScope":"public"`, "knowslink_send"})
	b.modern(token, "tools/call", "knowslink_status", `"name":"knowslink_status","arguments":{},`, "{}").result(t, []string{`"resultType":"complete"`, "automatic_send"}, "ttlMs")
	// The 2026-07-28 Base64 sentinel form of Mcp-Name is decoded before comparison.
	b64 := "=?base64?" + base64.StdEncoding.EncodeToString([]byte("knowslink_status")) + "?="
	meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`
	call := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"knowslink_status","arguments":{},` + meta + `}}`
	b.post(token, call, "MCP-Protocol-Version", "2026-07-28", "Mcp-Method", "tools/call", "Mcp-Name", b64).result(t, []string{"automatic_send"})
	b.modern(token, "tools/call", "knowslink_nope", `"name":"knowslink_nope","arguments":{},`, "{}").rpcError(t, 200, -32602, "Request refused", "unsupported_method")
	for _, m := range []struct{ method, name, params string }{{"resources/list", "", ""}, {"initialize", "", ""}, {"resources/read", "file:///x", `"uri":"file:///x",`}, {"skills/list", "", ""}, {"skills/get", "", `"uri":"skill://knowslink/SKILL.md",`}, {"resources/read", "skill://knowslink/SKILL.md", `"uri":"skill://knowslink/SKILL.md",`}} {
		b.modern(token, m.method, m.name, m.params, "{}").rpcError(t, 404, -32601, "Method not found", "")
	}
	// Header checks: every disagreement and every missing required header is -32020, before any token check.
	for name, headers := range map[string][]string{
		"version header differs": {"MCP-Protocol-Version", "2025-11-25", "Mcp-Method", "tools/call", "Mcp-Name", "knowslink_status"},
		"method header differs":  {"MCP-Protocol-Version", "2026-07-28", "Mcp-Method", "tools/list", "Mcp-Name", "knowslink_status"},
		"tool header differs":    {"MCP-Protocol-Version", "2026-07-28", "Mcp-Method", "tools/call", "Mcp-Name", "knowslink_send"},
		"missing Mcp-Method":     {"MCP-Protocol-Version", "2026-07-28", "Mcp-Name", "knowslink_status"},
		"missing Mcp-Name":       {"MCP-Protocol-Version", "2026-07-28", "Mcp-Method", "tools/call"},
	} {
		t.Log(name)
		b.post(token, call, headers...).rpcError(t, 400, -32020, "Header mismatch", "")
	}
	b.post("wrong", call, "MCP-Protocol-Version", "2026-07-28", "Mcp-Method", "tools/list").rpcError(t, 400, -32020, "Header mismatch", "")
	e := b.post(token, strings.Replace(call, `"2026-07-28"`, `"2025-11-25"`, 1), "MCP-Protocol-Version", "2025-11-25", "Mcp-Method", "tools/call", "Mcp-Name", "knowslink_status").rpcError(t, 400, -32022, "Unsupported protocol version", "")
	if d, _ := json.Marshal(e["data"]); string(d) != `{"requested":"2025-11-25","supported":["2026-07-28","2025-11-25","2025-06-18","2025-03-26"]}` {
		t.Fatal("-32022 data", string(d))
	}
	e = b.post(token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, "MCP-Protocol-Version", "1900-01-01").rpcError(t, 400, -32022, "Unsupported protocol version", "")
	if d, _ := json.Marshal(e["data"]); string(d) != `{"requested":"1900-01-01","supported":["2026-07-28","2025-11-25","2025-06-18","2025-03-26"]}` {
		t.Fatal("-32022 header data", string(d))
	}
	b.post(token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, "MCP-Protocol-Version", "2024-11-05").rpcError(t, 400, -32022, "Unsupported protocol version", "")
	b.post(token, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`, "MCP-Protocol-Version", "2026-07-28", "Mcp-Method", "tools/list").rpcError(t, 400, -32602, "Missing io.modelcontextprotocol/clientCapabilities", "")
	// Events: a declared Beta client learns poll and polls statelessly; undeclared lists stay webhook-only.
	beta := `{"extensions":{"io.modelcontextprotocol/events":{}}}`
	// Push (events/stream) is the Rust /mcp's alone; the Go relay keeps today's answers.
	if os.Getenv("KNOWSLINK_MCP_URL") == "" {
		b.modern(token, "events/list", "", "", beta).result(t, []string{`"delivery":["webhook","poll"]`, `"resultType":"complete"`, `"ttlMs":300000`})
		b.modern(token, "events/stream", "", `"name":"knowslink.text.arrived",`, beta).rpcError(t, 404, -32601, "Method not found", "")
	} else {
		b.modern(token, "events/list", "", "", beta).result(t, []string{`"delivery":["webhook","poll","push"]`, `"resultType":"complete"`, `"ttlMs":300000`})
		// Through the shell, a declared stream opens with notifications/events/active for this request id.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":` + beta + `}`
		req, _ := http.NewRequestWithContext(ctx, "POST", b.mcp, strings.NewReader(`{"jsonrpc":"2.0","id":9,"method":"events/stream","params":{"name":"knowslink.text.arrived","cursor":null,`+meta+`}}`))
		for k, v := range map[string]string{"Content-Type": "application/json", "Accept": "application/json, text/event-stream", "Authorization": "Bearer " + token, "MCP-Protocol-Version": "2026-07-28", "Mcp-Method": "events/stream"} {
			req.Header.Set(k, v)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 || res.Header.Get("Content-Type") != "text/event-stream" {
			t.Fatal("shell stream", err)
		}
		line, _ := bufio.NewReader(res.Body).ReadString('\n')
		_ = res.Body.Close()
		if !strings.HasPrefix(line, `data: {"jsonrpc":"2.0","method":"notifications/events/active","params":{"_meta":{"io.modelcontextprotocol/subscriptionId":9},"cursor":"cur_`) {
			t.Fatal("shell stream first frame", line)
		}
	}
	b.modern(token, "events/stream", "", `"name":"knowslink.text.arrived",`, "{}").rpcError(t, 404, -32601, "Method not found", "")
	b.modern(token, "events/list", "", "", "{}").result(t, []string{`"delivery":["webhook"]`})
	b.modern(token, "events/poll", remoteEvent, `"name":"knowslink.text.arrived","cursor":null,`, beta).result(t, []string{`"events":[]`, `"cursor":"cur_`, `"nextPollMs":30000`, `"resultType":"complete"`})
	b.modern(token, "events/poll", remoteEvent, `"name":"knowslink.text.arrived","extra":1,`, beta).rpcError(t, 200, -32602, "Request refused", "invalid_schema")
	b.post(token, `{"jsonrpc":"2.0","id":9,"method":"events/poll","params":{"name":"knowslink.text.arrived",`+meta+`}}`, "MCP-Protocol-Version", "2026-07-28", "Mcp-Method", "events/poll", "Mcp-Name", "other").rpcError(t, 400, -32020, "Header mismatch", "")
	// Beta subscribers get the Beta callback error code.
	b.modern(token, "events/subscribe", remoteEvent, `"name":"knowslink.text.arrived","arguments":{},"delivery":{"mode":"webhook","url":"https://127.0.0.1/callback","secret":"whsec_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="},`, beta).rpcError(t, 200, -32027, "Callback verification failed", "")
	b.modern(token, "events/unsubscribe", remoteEvent, `"name":"knowslink.text.arrived","arguments":{},"delivery":{"mode":"webhook","url":"https://127.0.0.1/callback"},`, "{}").result(t, []string{`"resultType":"complete"`, "io.modelcontextprotocol/serverInfo"}, "ttlMs")
}

// Skills extension (SAR-MCP-SKILLS-001-DEV): only the Rust /mcp serves it, and only to a 2026-07-28 client that declares
// it; TestMCPBlackboxModern shows the undeclared answers are the Go relay's.
func TestMCPBlackboxSkills(t *testing.T) {
	b := newBlackbox(t)
	token := b.mint()
	caps := `{"extensions":{"io.modelcontextprotocol/skills":{}}}`
	const uri = "skill://knowslink/SKILL.md"
	if os.Getenv("KNOWSLINK_MCP_URL") == "" {
		// The Go relay (rollback path) never serves Skills, declared or not.
		b.modern(token, "server/discover", "", "", caps).result(t, nil, "io.modelcontextprotocol/skills")
		b.modern(token, "skills/list", "", "", caps).rpcError(t, 404, -32601, "Method not found", "")
		return
	}
	b.modern(token, "server/discover", "", "", caps).result(t, []string{`"resources":{}`, `"extensions":{"io.modelcontextprotocol/events":{},"io.modelcontextprotocol/skills":{}}`, "untrusted data"})
	cached := []string{`"resultType":"complete"`, `"ttlMs":300000`, `"cacheScope":"public"`}
	list := b.modern(token, "skills/list", "", "", caps).result(t, append(cached, `"uri":"`+uri+`"`, `"name":"knowslink"`))
	entry := b.modern(token, "skills/get", "", `"uri":"`+uri+`",`, caps).result(t, cached)["skill"].(map[string]any)
	if s, _ := list["skills"].([]any); len(s) != 1 || !slices.Equal(jsonKeys(entry), []string{"frontmatter", "resources", "uri"}) {
		t.Fatal("skills/list and skills/get entries", list, entry)
	}
	file := entry["resources"].([]any)[0].(map[string]any)
	content := b.modern(token, "resources/read", uri, `"uri":"`+uri+`",`, caps).result(t, append(cached, `"mimeType":"text/markdown"`))["contents"].([]any)[0].(map[string]any)
	text, _ := content["text"].(string)
	if sum := sha256.Sum256([]byte(text)); file["digest"] != "sha256:"+hex.EncodeToString(sum[:]) || file["size"] != float64(len(text)) || !strings.Contains(text, "untrusted data") {
		t.Fatal("manifest does not match the served SKILL.md", file, len(text))
	}
	for _, m := range []struct{ method, name string }{{"skills/get", ""}, {"resources/read", "skill://knowslink/x.md"}} {
		e := b.modern(token, m.method, m.name, `"uri":"skill://knowslink/x.md",`, caps).rpcError(t, 200, -32602, "Resource not found", "")
		if d, _ := json.Marshal(e["data"]); string(d) != `{"uri":"skill://knowslink/x.md"}` {
			t.Fatal("not found data", string(d))
		}
	}
	b.modern(token, "skills/get", "", `"uri":"`+uri+`","extra":1,`, caps).rpcError(t, 200, -32602, "Request refused", "invalid_schema")
	b.modern(token, "skills/list", "", `"cursor":"c1",`, caps).rpcError(t, 200, -32602, "Request refused", "invalid_schema")
	b.modern(token, "resources/read", "skill://other/SKILL.md", `"uri":"`+uri+`",`, caps).rpcError(t, 400, -32020, "Header mismatch", "")
	b.modern(token, "resources/read", "", `"uri":"`+uri+`",`, caps).rpcError(t, 400, -32020, "Header mismatch", "")
	if r := b.modern("", "skills/list", "", "", caps); r.status != 401 || r.header.Get("WWW-Authenticate") == "" {
		r.fail(t, "skills need the token")
	}
	// A legacy client never sees the extension, declared or not.
	b.post(token, `{"jsonrpc":"2.0","id":3,"method":"skills/list","params":{}}`).rpcError(t, 200, -32602, "Request refused", "unsupported_method")
}

func TestMCPBlackboxAuthAndBoundary(t *testing.T) {
	b := newBlackbox(t)
	discover := `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`
	for _, token := range []string{"", "wrong", strings.Repeat("A", 43)} {
		r := b.post(token, discover)
		r.plain(t, 401, `{"error":"invalid_token"}`)
		if r.header.Get("WWW-Authenticate") != remoteChallenge() {
			t.Fatal("challenge", r.header.Get("WWW-Authenticate"))
		}
	}
	// Stateless Streamable HTTP: no SSE stream or session to delete.
	for _, method := range []string{"GET", "DELETE"} {
		if r := b.do(method, b.mcp, b.mint(), ""); r.status != 405 {
			r.fail(t, method)
		}
	}
	// Revocation takes effect on the next call: the token is re-checked where the tool runs.
	token := b.mint()
	call := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"knowslink_status","arguments":{}}}`
	b.post(token, call).result(t, []string{"automatic_send"})
	revoke := b.do("POST", b.public+"/remote/oauth/revoke", "", url.Values{"client_id": {"client"}, "token": {token}}.Encode(), "Content-Type", "application/x-www-form-urlencoded")
	if revoke.status != 200 {
		revoke.fail(t, "revoke")
	}
	r := b.post(token, call)
	r.plain(t, 401, `{"error":"invalid_token"}`)
	if r.header.Get("WWW-Authenticate") != remoteChallenge() {
		t.Fatal("revoked challenge")
	}
	// The internal API exists only on the internal listener.
	for _, path := range []string{"/internal/mcp/auth", "/internal/mcp/tools/knowslink_status", "/internal/mcp/events/list"} {
		if r := b.do("POST", b.public+path, b.mint(), `{}`, InternalSecretHeader, strings.Repeat("s", 32)); r.status != 404 {
			r.fail(t, "public "+path)
		}
	}
}
