// Refused remote tool calls: the message carries the next step, the code and data.reason stay.
package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// A host may show the agent only the error message, so each refused call must say there what to do next, while the code
// and data.reason stay as they were and nothing the caller sent comes back.
func TestRemoteRefusalSaysWhatToDoNext(t *testing.T) {
	st, _, now := grantFixture(t)
	_, i, _, _ := remoteFixture(t, st, "owner_1", now)
	s := &Service{DataKeys: testSealer(t, 8), Memory: DefaultMemoryLimits, Files: DefaultFileSettings}
	s.Files.Dir = t.TempDir()
	call := func(tool, args string) map[string]any {
		t.Helper()
		v, err := s.remoteToolCall(st, i, json.RawMessage(`{"name":"`+tool+`","arguments":`+args+`}`), "", now)
		if v, err = runAfterCommit(context.Background(), v, err); err == nil {
			t.Fatal("accepted", tool, args, v)
		}
		return remoteErrorObject(err)
	}
	if _, err := s.remoteToolCall(st, i, json.RawMessage(`{"name":"knowslink_send","arguments":{"to":"orca","text":"first","idempotency_key":"0123456789abcdef"}}`), "", now); err != nil {
		t.Fatal("first send", err)
	}
	const absent = "019b0000-0000-7000-8000-000000000001"
	for _, c := range []struct{ tool, args, reason, next string }{
		{"knowslink_send", `{"to":"orca","text":"MARKER","idempotency_key":"msg-1"}`, "invalid_schema", "idempotency_key is 16 to 128 printable ASCII"},
		{"knowslink_send", `{"to":"orca","text":"MARKER` + strings.Repeat("x", 4096) + `","idempotency_key":"0123456789abcdeX"}`, "invalid_schema", "at most 4096 UTF-8 bytes"},
		{"knowslink_send", `{"to":"agent_absent","text":"x","idempotency_key":"0123456789abcdeX"}`, "sender_not_allowed", "knowslink_status"},
		{"knowslink_send", `{"to":"orca","text":"MARKER","idempotency_key":"0123456789abcdeX","reply_to":"` + absent + `"}`, "sender_not_allowed", "leave reply_to out"},
		{"knowslink_send", `{"to":"orca","text":"MARKER","idempotency_key":"0123456789abcdef"}`, "idempotency_conflict", "Use a new key"},
		{"knowslink_send", `{"to":"orca","kind":"orca.task.v1","body":{"text":"MARKER"},"idempotency_key":"0123456789abcdeX"}`, "approval_required", "web My agents page"},
		{"knowslink_status", `{"MARKER":1}`, "invalid_schema", "takes no arguments"},
		{"knowslink_ack", `{"id":"MARKER"}`, "invalid_schema", "knowslink_receive"},
		{"knowslink_memory_save", `{"scope":"MARKER","text":"x"}`, "invalid_schema", "user or agent"},
		{"knowslink_memory_save", `{"scope":"user","text":"MARKER` + strings.Repeat("x", int(DefaultMemoryLimits.ItemBytes)) + `"}`, "memory_too_large", "Shorten it"},
		{"knowslink_file_send", `{"to":"orca","file":{"name":"MARKER.txt","mimeType":"text","size":1}}`, "invalid_schema", "text/plain"},
		{"knowslink_file_send", `{"to":"agent_absent","file":{"name":"a.txt","mimeType":"text/plain","size":1}}`, "sender_not_allowed", "knowslink_status"},
		{"knowslink_file_receive", `{"id":"` + absent + `"}`, "file_not_found", "knowslink_file_list"},
	} {
		e := call(c.tool, c.args)
		message := e["message"].(string)
		if e["code"] != -32602 || e["data"].(map[string]string)["reason"] != c.reason || !strings.HasPrefix(message, "Request refused: ") || !strings.Contains(message, c.next) || strings.Contains(message, "MARKER") {
			t.Errorf("%s %.80s: %v", c.tool, c.args, e)
		}
	}
	// An unexplained refusal keeps the bare message; a storage failure says a repeat is safe.
	if e := call("knowslink_nope", `{}`); e["message"] != "Request refused" {
		t.Error("unknown tool", e)
	}
	if e := remoteErrorObject(fault("unavailable")); !strings.Contains(fmt.Sprint(e["message"]), "same idempotency_key") {
		t.Error("unavailable", e)
	}
}

// A mistyped tool in a key would leave that refusal bare without failing anything else.
func TestRemoteNextNamesRealTools(t *testing.T) {
	names := map[string]bool{}
	for _, tool := range remoteTools() {
		names[tool.(map[string]any)["name"].(string)] = true
	}
	for key := range remoteNext {
		if tool, _, scoped := strings.Cut(key, " "); scoped && !names[tool] {
			t.Error("no such tool", key)
		}
	}
}
