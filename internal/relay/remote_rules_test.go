// What the tool list and the refusals tell an agent about its arguments must be what the server checks.
package relay

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

// catalogLimit is what the owner allows the whole tool list to take of an agent's context.
const catalogLimit = 16000

func argumentRules(t *testing.T, path string, schema map[string]any, out map[string]string) {
	properties, _ := schema["properties"].(map[string]any)
	for name, v := range properties {
		p := v.(map[string]any)
		rule, _ := p["description"].(string)
		if strings.TrimSpace(rule) == "" {
			t.Error("argument without a rule", path+name)
		}
		out[path+name] = rule
		argumentRules(t, path+name+".", p, out)
	}
}

func catalogRules(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("../../mcp/testdata/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > catalogLimit {
		t.Error("tool list takes", len(raw), "bytes")
	}
	var catalog struct {
		Tools []struct {
			Name   string         `json:"name"`
			Schema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatal(err)
	}
	rules := map[string]string{}
	for _, tool := range catalog.Tools {
		argumentRules(t, tool.Name+" ", tool.Schema, rules)
	}
	return rules
}

// Every limit an argument's rule names is taken from the rule itself, then tried on the server: the value at the limit
// passes the argument check, the next one is refused.
func TestArgumentRulesAreTheServersOwn(t *testing.T) {
	rules := catalogRules(t)
	st, _, now := grantFixture(t)
	_, i, _, _ := remoteFixture(t, st, "owner_1", now)
	s := &Service{DataKeys: testSealer(t, 8), Memory: DefaultMemoryLimits, Files: DefaultFileSettings}
	s.Files.Dir = t.TempDir()
	reason := func(tool string, args map[string]any) string {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"name": tool, "arguments": args})
		v, err := s.remoteToolCall(st, i, raw, "", now)
		if strings.HasPrefix(tool, memoryToolPrefix) { // it checks its arguments after the commit; every case here is refused
			_, err = runAfterCommit(context.Background(), v, err)
		}
		if err != nil {
			return err.Error()
		} else if c, refused := v.(remoteChoice); refused {
			return c["state"].(string)
		}
		return ""
	}
	keys := 0
	key := func() string { keys++; return "0123456789abcdef" + strconv.Itoa(keys) }
	limit := func(argument string, want int64) int {
		t.Helper()
		if !strings.Contains(rules[argument], " "+strconv.FormatInt(want, 10)+" ") {
			t.Fatalf("%s: %q does not name %d", argument, rules[argument], want)
		}
		return int(want)
	}
	x := func(n int) string { return strings.Repeat("x", n) }
	send := func(text, key string) map[string]any {
		return map[string]any{"to": "orca", "text": text, "idempotency_key": key}
	}
	file := func(set map[string]any) map[string]any {
		f := map[string]any{"name": "a.txt", "mimeType": "text/plain", "size": 1}
		for k, v := range set {
			f[k] = v
		}
		return map[string]any{"to": "orca", "file": f}
	}
	hash := func(n int) map[string]any {
		return map[string]any{"digest": map[string]any{"algorithm": "sha-256", "value": base64.RawURLEncoding.EncodeToString(make([]byte, n))}}
	}
	form := func(n int) map[string]any { // canonical {"text":"x…"} of n bytes
		return map[string]any{"to": "orca", "kind": "orca.task.v1", "body": map[string]any{"text": x(n - len(`{"text":""}`))}, "idempotency_key": key()}
	}
	text, name := limit("knowslink_send text", 4096), limit("knowslink_file_send file.name", 200)
	body, size := limit("knowslink_send body", grantBodyLimit), limit("knowslink_file_send file.size", DefaultFileSettings.ItemBytes)
	inline := limit("knowslink_file_send file.data", DefaultFileSettings.InlineBytes)
	limit("knowslink_file_receive inline", DefaultFileSettings.InlineBytes)
	limit("knowslink_memory_save text", DefaultMemoryLimits.ItemBytes)
	limit("knowslink_memory_update text", DefaultMemoryLimits.ItemBytes)
	const id = "019b0000-0000-7000-8000-000000000001"
	for _, c := range []struct {
		what, tool string
		args       map[string]any
		want       string
	}{
		{"text at the limit", "knowslink_send", send(x(text), key()), ""},
		{"text over it", "knowslink_send", send(x(text+1), key()), "invalid_schema"},
		{"text counted in bytes", "knowslink_send", send(strings.Repeat("가", text/3+1), key()), "invalid_schema"},
		{"blank text", "knowslink_send", send(" ", key()), "invalid_schema"},
		{"key of 16", "knowslink_send", send("a", x(16)), ""},
		{"key of 15", "knowslink_send", send("a", x(15)), "invalid_schema"},
		{"key of 128", "knowslink_send", send("a", x(128)), ""},
		{"key of 129", "knowslink_send", send("a", x(129)), "invalid_schema"},
		{"form at the limit", "knowslink_send", form(body), "approval_required"},
		{"form over it", "knowslink_send", form(body + 1), "invalid_schema"},
		{"kind without body", "knowslink_send", map[string]any{"to": "orca", "kind": "orca.task.v1", "idempotency_key": key()}, "invalid_schema"},
		{"name at the limit", "knowslink_file_send", file(map[string]any{"name": x(name)}), ""},
		{"name over it", "knowslink_file_send", file(map[string]any{"name": x(name + 1)}), "file_name_invalid"},
		{"name with a path", "knowslink_file_send", file(map[string]any{"name": "a/b.txt"}), "file_name_invalid"},
		{"type without a slash", "knowslink_file_send", file(map[string]any{"mimeType": "text"}), "invalid_schema"},
		{"size at the limit", "knowslink_file_send", file(map[string]any{"size": size}), ""},
		{"size over it", "knowslink_file_send", file(map[string]any{"size": size + 1}), "file_too_large"},
		{"data at the limit", "knowslink_file_send", file(map[string]any{"size": inline, "data": "eA=="}), ""},
		{"data over it", "knowslink_file_send", file(map[string]any{"size": inline + 1, "data": "eA=="}), "file_too_large"},
		{"a label of any form", "knowslink_file_send", file(map[string]any{"id": "mine"}), ""},
		{"32 hash bytes", "knowslink_file_send", file(hash(32)), ""},
		{"31 hash bytes", "knowslink_file_send", file(hash(31)), "invalid_schema"},
		{"blank memory", "knowslink_memory_save", map[string]any{"scope": "user", "text": " "}, "invalid_schema"},
		{"blank query", "knowslink_memory_search", map[string]any{"scope": "user", "query": " "}, "invalid_schema"},
		{"made-up cursor", "knowslink_memory_list", map[string]any{"scope": "user", "cursor": "2"}, "invalid_schema"},
		{"unknown scope", "knowslink_memory_list", map[string]any{"scope": "all"}, "invalid_schema"},
		{"made-up message id", "knowslink_ack", map[string]any{"id": "first"}, "invalid_schema"},
		{"made-up file id", "knowslink_file_ack", map[string]any{"id": "first"}, "invalid_schema"},
		{"unknown file id", "knowslink_file_receive", map[string]any{"id": id, "inline": true}, "file_not_found"},
	} {
		if got := reason(c.tool, c.args); got != c.want {
			t.Errorf("%s: %s answered %q, want %q", c.what, c.tool, got, c.want)
		}
	}
}

// A refusal for size or count names the numbers this server is set to, also when they are not the defaults.
func TestRefusalNamesTheConfiguredLimit(t *testing.T) {
	st, _, now := grantFixture(t)
	_, i, _, _ := remoteFixture(t, st, "owner_1", now)
	s := &Service{DataKeys: testSealer(t, 8), Memory: MemoryLimits{ItemBytes: 11, OwnerBytes: 2222, OwnerItems: 33}, Files: FileSettings{Dir: t.TempDir(), ItemBytes: 5555, InlineBytes: 44, TTL: messageRetention}}
	message := func(tool, args string) string {
		t.Helper()
		v, err := s.remoteToolCall(st, i, json.RawMessage(`{"name":"`+tool+`","arguments":`+args+`}`), "", now)
		if _, err = runAfterCommit(context.Background(), v, err); err == nil {
			t.Fatal("accepted", tool, args)
		}
		return remoteErrorObject(err)["message"].(string)
	}
	quota := func(err error) string {
		return remoteErrorObject(s.refusalLimits(remoteExplained("", err)))["message"].(string)
	}
	for _, c := range []struct {
		message string
		numbers []string
	}{
		{message("knowslink_memory_save", `{"scope":"user","text":"twelve bytes"}`), []string{" 11 "}},
		{message("knowslink_file_send", `{"to":"orca","file":{"name":"a.txt","mimeType":"text/plain","size":5556}}`), []string{" 44 ", " 5555 "}},
		{quota(errMemoryQuota), []string{" 33 ", " 2222 "}},
		{quota(errFileQuota), []string{" " + strconv.Itoa(ownerFileLimit) + " ", " " + strconv.Itoa(fileLimit) + " "}},
	} {
		for _, n := range c.numbers {
			if !strings.Contains(c.message, n) {
				t.Errorf("%q does not name%s", c.message, n)
			}
		}
	}
	for key, text := range remoteNext {
		if left := s.refusalLimits(remoteRefusal{-32602, text, fault("x")}).(remoteRefusal).message; strings.ContainsAny(left, "{}") {
			t.Errorf("%s shows a placeholder: %s", key, left)
		}
	}
}

// Names other people chose come back marked as untrusted, in the answer and in the tool's description.
func TestNamesOfOthersAreMarkedUntrusted(t *testing.T) {
	st, _, now := grantFixture(t)
	_, i, _, _ := remoteFixture(t, st, "owner_1", now)
	s := &Service{DataKeys: testSealer(t, 8), Memory: DefaultMemoryLimits, Files: DefaultFileSettings}
	s.Files.Dir = t.TempDir()
	for tool, args := range map[string]string{
		"knowslink_status":    `{}`,
		"knowslink_send":      `{"to":"nobody here","text":"x","idempotency_key":"0123456789abcdef"}`,
		"knowslink_file_send": `{"to":"nobody here","file":{"name":"a.txt","mimeType":"text/plain","size":1}}`,
	} {
		v, err := s.remoteToolCall(st, i, json.RawMessage(`{"name":"`+tool+`","arguments":`+args+`}`), "", now)
		if err != nil {
			t.Fatal(tool, err)
		}
		if raw := mustJSON(v); !bytes.Contains(raw, []byte(`"untrusted":true`)) || !bytes.Contains(raw, []byte(`"name":`)) {
			t.Errorf("%s answers names without the mark: %s", tool, raw)
		}
		for _, d := range remoteTools() {
			if d := d.(map[string]any); d["name"] == tool && !strings.Contains(d["description"].(string), "untrusted data") {
				t.Error(tool, "does not say that names are untrusted data")
			}
		}
	}
}

// A database clock that stepped back refuses every call until it catches up; the answer says that waiting is enough.
func TestClockRefusalSaysToTryAgain(t *testing.T) {
	if m := remoteErrorObject(fault("abnormal_clock"))["message"].(string); !strings.Contains(m, "Try again shortly") {
		t.Error(m)
	}
}
