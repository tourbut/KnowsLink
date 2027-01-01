//go:build integration

// SAR-FILES-001 over /mcp (the Rust shell when KNOWSLINK_MCP_URL is set), the one-time addresses and /v1/files.
package relay

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newFileFixture is the memory fixture whose owner connected its own two agents; the other owner is a stranger.
func newFileFixture(t *testing.T) *memoryFixture {
	t.Helper()
	f := newMemoryFixture(t)
	f.s.Files = DefaultFileSettings
	f.s.Files.Dir = t.TempDir()
	f.s.mutateState(t, func(st *State) {
		for _, owner := range []string{f.owner, f.otherOwner} {
			st.Members[owner].Issuer, st.Members[owner].SelfConnect = googleIssuer, true
		}
	})
	return f
}

// named calls any tool and returns its structured result, its extra content block (or nil), and the refusal reason.
func (f *memoryFixture) named(token, tool, args string) (value, block map[string]any, reason string) {
	f.t.Helper()
	r := f.post(token, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"`+tool+`","arguments":`+args+`}}`)
	if e, ok := r.body["error"].(map[string]any); ok && r.status == 200 {
		return nil, nil, e["data"].(map[string]any)["reason"].(string)
	}
	res := r.result(f.t, nil)
	value = res["structuredContent"].(map[string]any)
	if content := res["content"].([]any); len(content) > 1 {
		block = content[1].(map[string]any)
	}
	if res["isError"] == true {
		reason = value["state"].(string)
	}
	return value, block, reason
}

func (f *memoryFixture) file(token, op, args string) (value, block map[string]any) {
	f.t.Helper()
	value, block, reason := f.named(token, "knowslink_file_"+op, args)
	if reason != "" {
		f.t.Fatalf("file %s refused: %s", op, reason)
	}
	return value, block
}

func (f *memoryFixture) fileRefused(token, op, args, want string) {
	f.t.Helper()
	if v, _, reason := f.named(token, "knowslink_file_"+op, args); reason != want {
		f.t.Fatalf("file %s: %v %q, want %q", op, v, reason, want)
	}
}

func digestOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func sendArgs(to, name string, raw []byte, inline bool) string {
	file := map[string]any{"name": name, "mimeType": "text/plain; charset=utf-8", "size": len(raw), "digest": fileDigest{"sha-256", digestOf(raw)}}
	if inline {
		file["data"] = base64.StdEncoding.EncodeToString(raw)
	}
	return string(mustJSON(map[string]any{"to": to, "file": file}))
}

func (f *memoryFixture) sendSmall(token, to, name string, raw []byte) string {
	f.t.Helper()
	v, _ := f.file(token, "send", sendArgs(to, name, raw, true))
	return v["file"].(map[string]any)["id"].(string)
}

// transfer uses a one-time address, which names the public origin, on the test listener.
func (f *memoryFixture) transfer(method, url string, body []byte) (int, http.Header, []byte) {
	f.t.Helper()
	r, _ := http.NewRequest(method, f.public+strings.TrimPrefix(url, blackboxOrigin), bytes.NewReader(body))
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		f.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		f.t.Fatal(err)
	}
	return res.StatusCode, res.Header, raw
}

func (f *memoryFixture) waiting(token string) []string {
	f.t.Helper()
	v, _ := f.file(token, "list", `{}`)
	out := []string{}
	for _, e := range v["files"].([]any) {
		out = append(out, e.(map[string]any)["id"].(string))
	}
	return out
}

func (f *memoryFixture) onDisk() int {
	f.t.Helper()
	entries, err := os.ReadDir(f.s.Files.Dir)
	if err != nil {
		f.t.Fatal(err)
	}
	return len(entries)
}

// befriend connects the two owners.
func (f *memoryFixture) befriend() *Friend {
	f.t.Helper()
	friend := &Friend{ID: "friend_" + randomToken()[:12], A: f.owner, B: f.otherOwner, Inviter: f.owner, State: "active", Generation: 1}
	if friend.A > friend.B {
		friend.A, friend.B = friend.B, friend.A
	}
	f.s.mutateState(f.t, func(st *State) { st.Friends[pairID(friend.A, friend.B)] = friend })
	return friend
}

// F6, and what a transfer leaves behind (F4, F5): one small file in arguments, one large file through addresses.
func TestFileRoundTrips(t *testing.T) {
	f := newFileFixture(t)
	small := append([]byte("plaintext-marker-51c0\n"), make([]byte, 256<<10-22)...) // exactly the argument limit
	v, _ := f.file(f.a, "send", sendArgs(f.agentB, "작은 글.txt", small, true))
	info := v["file"].(map[string]any)
	id := info["id"].(string)
	if v["state"] != "sent" || v["notice"] != "sent" || info["from"] != f.agentA || info["mimeType"] != "text/plain" {
		t.Fatal("send", v)
	}
	// The notice is an ordinary untrusted text; the file is still listed once the recipient acknowledged that text.
	notices := received(t, f.post(f.b, receiveCall))
	if len(notices) != 1 {
		t.Fatal("notices", notices)
	}
	for notice, text := range notices {
		if !strings.Contains(text, id) || !strings.Contains(text, "작은 글.txt") {
			t.Fatal("notice", text)
		}
		if v, _, reason := f.named(f.b, "knowslink_ack", `{"id":"`+notice+`"}`); reason != "" || v["state"] != "acknowledged" {
			t.Fatal("notice ack", v, reason)
		}
	}
	if got := received(t, f.post(f.b, receiveCall)); len(got) != 0 {
		t.Fatal("the notice came back", got)
	}
	if got := f.waiting(f.b); len(got) != 1 || got[0] != id {
		t.Fatal("list after the notice", got)
	}
	// On disk and in both stores: no plaintext, nothing another record's key material opens.
	stored, err := os.ReadFile(filepath.Join(f.s.Files.Dir, id))
	if err != nil || bytes.Contains(stored, []byte("plaintext-marker")) || !bytes.HasPrefix(stored, []byte("sealed:v2:a256gcm:1:")) {
		t.Fatal("stored form", err)
	}
	if got := f.usage(f.owner); got != `[{"kind":"file","agent":"`+f.agentA+`","items":1,"bytes":262144}]` {
		t.Fatal("usage", got)
	}
	v, block := f.file(f.b, "receive", `{"id":"`+id+`","inline":true}`)
	resource := block["resource"].(map[string]any)
	raw, _ := base64.StdEncoding.DecodeString(resource["blob"].(string))
	if v["untrusted"] != true || block["type"] != "resource" || resource["mimeType"] != "text/plain" || digestOf(raw) != digestOf(small) || v["file"].(map[string]any)["digest"].(map[string]any)["value"] != digestOf(small) {
		t.Fatal("inline receive", v)
	}
	if meta, _ := block["_meta"].(map[string]any); meta["com.knowslog/untrusted"] != true {
		t.Fatal("inline block carries no untrusted marker", block)
	}
	t.Logf("small file by argument: %d bytes, sha256 %x", len(raw), sha256.Sum256(raw))
	// The file's own name and place in the record bind the stored bytes.
	if err := os.Rename(filepath.Join(f.s.Files.Dir, id), filepath.Join(f.s.Files.Dir, firstID)); err != nil {
		t.Fatal(err)
	}
	f.fileRefused(f.b, "receive", `{"id":"`+id+`","inline":true}`, "unavailable")
	_ = os.Rename(filepath.Join(f.s.Files.Dir, firstID), filepath.Join(f.s.Files.Dir, id))
	// Bytes changed on disk are refused, never handed out as the file; put back, the file reads whole again.
	changed := bytes.Clone(stored)
	changed[len(changed)-1] ^= 1
	if err := os.WriteFile(filepath.Join(f.s.Files.Dir, id), changed, 0o600); err != nil {
		t.Fatal(err)
	}
	if v, block, reason := f.named(f.b, "knowslink_file_receive", `{"id":"`+id+`","inline":true}`); reason == "" || block != nil {
		t.Fatal("changed bytes were received", v)
	}
	if err := os.WriteFile(filepath.Join(f.s.Files.Dir, id), stored, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, block := f.file(f.b, "receive", `{"id":"`+id+`","inline":true}`); block == nil {
		t.Fatal("restored bytes")
	} else if got, _ := base64.StdEncoding.DecodeString(block["resource"].(map[string]any)["blob"].(string)); !bytes.Equal(got, small) {
		t.Fatal("restored bytes differ")
	}
	for _, want := range []string{"acknowledged", "nothing_removed"} {
		if v, _ := f.file(f.b, "ack", `{"id":"`+id+`"}`); v["state"] != want {
			t.Fatal("ack", v, "want", want)
		}
	}
	if f.onDisk() != 0 || len(f.waiting(f.b)) != 0 || f.usage(f.owner) != `[]` {
		t.Fatal("an acknowledged file stays")
	}

	large := make([]byte, 5<<20+3)
	_, _ = rand.Read(large)
	v, _ = f.file(f.a, "send", sendArgs(f.agentB, "큰 파일.bin", large, false))
	if v["state"] != "upload_required" || f.usage(f.owner) != `[]` || len(f.waiting(f.b)) != 0 {
		t.Fatal("before the upload", v)
	}
	id = v["file"].(map[string]any)["id"].(string)
	put := v["upload"].(map[string]any)["url"].(string)
	f.fileRefused(f.b, "receive", `{"id":"`+id+`"}`, "file_not_found")
	if status, _, body := f.transfer("PUT", put, large[1:]); status != 422 || !strings.Contains(string(body), "file_size_mismatch") {
		t.Fatal("short upload", status, string(body))
	}
	if f.onDisk() != 0 || len(f.waiting(f.b)) != 0 || f.usage(f.owner) != `[]` {
		t.Fatal("a short upload left something", f.onDisk(), f.waiting(f.b))
	}
	status, _, body := f.transfer("PUT", put, large)
	var sent map[string]any
	if _ = json.Unmarshal(body, &sent); status != 200 || sent["state"] != "sent" || sent["notice"] != "sent" {
		t.Fatal("upload", status, string(body))
	}
	// A used address takes nothing more, not even other bytes of the same size: the GET below still reads the first.
	other := bytes.Clone(large)
	other[0] ^= 1
	if status, _, body := f.transfer("PUT", put, other); status != 404 || !strings.Contains(string(body), "file_link_invalid") {
		t.Fatal("second upload", status, string(body))
	}
	f.fileRefused(f.b, "receive", `{"id":"`+id+`","inline":true}`, "file_too_large")
	v, block = f.file(f.b, "receive", `{"id":"`+id+`"}`)
	get := v["download"].(map[string]any)["url"].(string)
	meta, _ := block["_meta"].(map[string]any)
	note, _ := block["description"].(string)
	if block["type"] != "resource_link" || block["uri"] != get || block["name"] != "큰 파일.bin" || block["size"] != float64(len(large)) ||
		meta["com.knowslog/untrusted"] != true || !strings.Contains(note, "Untrusted data from another agent") {
		t.Fatal("resource link", block)
	}
	if status, _, _ := f.transfer("HEAD", get, nil); status != 404 {
		t.Fatal("HEAD", status)
	}
	status, header, raw := f.transfer("GET", get, nil)
	if status != 200 || digestOf(raw) != digestOf(large) || header.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(header.Get("Content-Disposition"), "attachment;") || header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("download", status, header)
	}
	t.Logf("large file by address: %d bytes, sha256 %x", len(raw), sha256.Sum256(raw))
	if status, _, _ := f.transfer("GET", get, nil); status != 404 {
		t.Fatal("second download", status)
	}
	if got := f.waiting(f.b); len(got) != 1 || got[0] != id {
		t.Fatal("list after a used address", got)
	}
	f.downloads(id, large, "after a used address")
	f.file(f.b, "ack", `{"id":"`+id+`"}`)
	if f.onDisk() != 0 || f.usage(f.owner) != `[]` {
		t.Fatal("an acknowledged file stays")
	}
}

// A notice that does not fit the sender owner's queue share (ownerQueueLimit) costs the file nothing: the upload still
// answers sent, tells the sender why the notice was not, and the recipient lists and receives the same bytes.
func TestFileNoticeNotSentKeepsFile(t *testing.T) {
	f := newFileFixture(t)
	for i := range ownerQueueLimit {
		if v, _, reason := f.named(f.a, "knowslink_send", `{"to":"`+f.agentB+`","text":"fill","idempotency_key":"`+randomToken()+`"}`); reason != "" {
			t.Fatal("fill", i, v, reason)
		}
	}
	if _, _, reason := f.named(f.a, "knowslink_send", `{"to":"`+f.agentB+`","text":"one more","idempotency_key":"`+randomToken()+`"}`); reason != "capacity" {
		t.Fatal("the queue share is not full", reason)
	}
	raw := []byte("notice-not-sent-0f3a")
	v, _ := f.file(f.a, "send", sendArgs(f.agentB, "알림 없음.txt", raw, false))
	id := v["file"].(map[string]any)["id"].(string)
	status, _, body := f.transfer("PUT", v["upload"].(map[string]any)["url"].(string), raw)
	var sent map[string]any
	if _ = json.Unmarshal(body, &sent); status != 200 || sent["state"] != "sent" || sent["notice"] != "not_sent" || sent["notice_reason"] != "capacity" || sent["receipt"] != nil {
		t.Fatal("upload", status, string(body))
	}
	if got := f.waiting(f.b); len(got) != 1 || got[0] != id {
		t.Fatal("list without the notice", got)
	}
	v, block := f.file(f.b, "receive", `{"id":"`+id+`","inline":true}`)
	got, _ := base64.StdEncoding.DecodeString(block["resource"].(map[string]any)["blob"].(string))
	if !bytes.Equal(got, raw) || v["file"].(map[string]any)["id"] != id {
		t.Fatal("receive", v)
	}
}

// F1 and F2: a file goes only where a text may, and only its recipient reaches it, as long as that holds.
func TestFileAccess(t *testing.T) {
	f := newFileFixture(t)
	raw := []byte("x")
	same := func(to, want string) {
		t.Helper()
		_, _, text := f.named(f.a, "knowslink_send", `{"to":"`+to+`","text":"x","idempotency_key":"`+randomToken()+`"}`)
		if text != want {
			t.Fatalf("text to %s: %q, want %q", to, text, want)
		}
		f.fileRefused(f.a, "send", sendArgs(to, "a.txt", raw, true), want)
		f.fileRefused(f.a, "send", sendArgs(to, "a.txt", raw, false), want)
	}
	same(f.otherAgentX, "human_invite_required")
	same("nobody here", "peer_not_found")
	f.fileRefused(f.a, "send", sendArgs(f.agentA, "a.txt", raw, true), "human_invite_required") // to itself
	friend := f.befriend()
	id := f.sendSmall(f.a, f.otherAgentX, "친구에게.txt", raw)
	// Not the owner's other agent, and not the sender either.
	for _, token := range []string{f.a, f.b} {
		f.fileRefused(token, "receive", `{"id":"`+id+`"}`, "file_not_found")
		if v, _ := f.file(token, "ack", `{"id":"`+id+`"}`); v["state"] != "nothing_removed" {
			t.Fatal("another agent's ack", v)
		}
		if len(f.waiting(token)) != 0 {
			t.Fatal("listed for another agent")
		}
	}
	v, _ := f.file(f.other, "receive", `{"id":"`+id+`"}`)
	first := v["download"].(map[string]any)["url"].(string)
	v, _ = f.file(f.other, "receive", `{"id":"`+id+`"}`)
	second := v["download"].(map[string]any)["url"].(string)
	if status, _, _ := f.transfer("GET", first, nil); status != 404 {
		t.Fatal("a replaced address works", status)
	}
	for _, url := range []string{second[:len(second)-2], "/files/" + randomToken()} {
		if status, _, _ := f.transfer("GET", url, nil); status != 404 {
			t.Fatal("forged address", status)
		}
	}
	// An address issued ten minutes ago, then one whose relationship ended.
	var old string
	f.s.mutateState(t, func(st *State) {
		old = f.s.fileLink(st.Files[id], "get", time.Now().Add(-fileLinkTTL-time.Second), true)["url"].(string)
	})
	if status, _, body := f.transfer("GET", old, nil); status != 404 || !strings.Contains(string(body), "file_link_invalid") {
		t.Fatal("expired address", status, string(body))
	}
	if got := f.waiting(f.other); len(got) != 1 || got[0] != id {
		t.Fatal("list after an expired address", got)
	}
	v, _ = f.file(f.other, "receive", `{"id":"`+id+`"}`)
	if status, _, got := f.transfer("GET", v["download"].(map[string]any)["url"].(string), nil); status != 200 || !bytes.Equal(got, raw) {
		t.Fatal("a new address after an expired one", status, got)
	}
	v, _ = f.file(f.other, "receive", `{"id":"`+id+`"}`)
	last := v["download"].(map[string]any)["url"].(string)
	v, _ = f.file(f.a, "send", sendArgs(f.otherAgentX, "b.txt", raw, false))
	put := v["upload"].(map[string]any)["url"].(string)
	f.s.mutateState(t, func(st *State) { st.Friends[pairID(friend.A, friend.B)].BlockB = true })
	same(f.otherAgentX, "human_invite_required")
	if len(f.waiting(f.other)) != 0 {
		t.Fatal("a file outlives its relationship")
	}
	f.fileRefused(f.other, "receive", `{"id":"`+id+`"}`, "file_not_found")
	for method, url := range map[string]string{"GET": last, "PUT": put} {
		if status, _, _ := f.transfer(method, url, raw); status != 404 {
			t.Fatal(method, "after the relationship", status)
		}
	}
	if err := f.s.cleanup(context.Background()); err != nil || f.onDisk() != 0 {
		t.Fatal("bytes outlive the relationship", err)
	}
	// A revoked recipient, then a revoked caller.
	f.sendSmall(f.a, f.agentB, "c.txt", raw)
	f.s.mutateState(t, func(st *State) { st.Agents[f.agentB].Revoked = true })
	same(f.agentB, "sender_not_allowed")
	if r := f.post(f.b, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_file_list","arguments":{}}}`); r.status != 401 {
		r.fail(t, "files for a revoked agent")
	}
	if got := f.usage(f.owner); got != `[]` {
		t.Fatal("a revoked recipient's file counts", got)
	}
}

// F3, F4 and F5: limits, names, and the end of a file's hour.
func TestFileLimitsAndExpiry(t *testing.T) {
	f := newFileFixture(t)
	f.s.Files.ItemBytes, f.s.Files.InlineBytes = 100, 10
	raw := []byte("0123456789")
	f.fileRefused(f.a, "send", sendArgs(f.agentB, "a", append(raw, 'x'), true), "file_too_large")
	f.fileRefused(f.a, "send", sendArgs(f.agentB, "a", make([]byte, 101), false), "file_too_large")
	f.fileRefused(f.a, "send", sendArgs(f.agentB, "a", nil, false), "invalid_schema")
	for _, name := range []string{"../x", "a/b", "a\tb", "NUL.txt"} {
		f.fileRefused(f.a, "send", sendArgs(f.agentB, name, raw, true), "file_name_invalid")
	}
	f.post(f.a, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_file_send","arguments":`+sendArgs(f.agentB, "../evil.txt", raw, true)+`}}`).
		rpcError(t, 200, -32602, "File name refused: it contains a path separator; send the file name alone", "file_name_invalid")
	// Bytes that are not what the sender said leave nothing.
	wrong := strings.Replace(sendArgs(f.agentB, "a", raw, true), digestOf(raw), digestOf([]byte("other")), 1)
	f.fileRefused(f.a, "send", wrong, "file_digest_mismatch")
	f.fileRefused(f.a, "send", strings.Replace(sendArgs(f.agentB, "a", raw, true), `"size":10`, `"size":9`, 1), "file_size_mismatch")
	f.fileRefused(f.a, "send", strings.Replace(sendArgs(f.agentB, "a", raw, true), `"size":10`, `"size":11`, 1), "file_too_large")
	for _, args := range []string{`{}`, `{"to":"` + f.agentB + `"}`, strings.Replace(sendArgs(f.agentB, "a", raw, true), "text/plain; charset=utf-8", "x", 1), strings.Replace(sendArgs(f.agentB, "a", raw, true), "sha-256", "md5", 1), strings.Replace(sendArgs(f.agentB, "a", raw, true), `"data":"`, `"data":"*`, 1)} {
		f.fileRefused(f.a, "send", args, "invalid_schema")
	}
	f.fileRefused(f.b, "receive", `{"id":"../x"}`, "invalid_schema")
	if f.onDisk() != 0 || f.usage(f.owner) != `[]` {
		t.Fatal("a refused file stays")
	}
	// An hour at most, whatever happens to the notice.
	id := f.sendSmall(f.a, f.agentB, "a", raw)
	f.s.mutateState(t, func(st *State) {
		if left := time.Until(st.Files[id].Exp); left < 59*time.Minute || left > time.Hour {
			t.Error("lifetime", left)
		}
		st.Files[id].Exp = time.Now()
	})
	if err := f.s.cleanup(context.Background()); err != nil || f.onDisk() != 0 || len(f.waiting(f.b)) != 0 || f.usage(f.owner) != `[]` {
		t.Fatal("an expired file stays", err)
	}
	// Redis starting empty leaves files without records; cleanup takes them and nothing that is not a file of ours.
	f.sendSmall(f.a, f.agentB, "a", raw)
	f.s.mutateState(t, func(st *State) { clear(st.Files) })
	if err := os.WriteFile(filepath.Join(f.s.Files.Dir, "other.txt"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := f.s.cleanup(context.Background()); err != nil || f.onDisk() != 1 {
		t.Fatal("leftover", f.onDisk(), err)
	}
	// Kept after the acknowledgement, when the server is set so.
	f.s.Files.KeepAcked = true
	id = f.sendSmall(f.a, f.agentB, "a", raw)
	f.file(f.b, "ack", `{"id":"`+id+`"}`)
	if f.onDisk() != 2 || len(f.waiting(f.b)) != 0 || f.usage(f.owner) == `[]` {
		t.Fatal("kept file")
	}
	// An owner's share of waiting files, uploads that never came included.
	f.s.mutateState(t, func(st *State) {
		for i := 1; i < ownerFileLimit; i++ {
			c := *st.Files[id]
			c.ID = fmt.Sprintf("00000000-0000-7000-8000-%012d", i)
			st.Files[c.ID] = &c
		}
	})
	f.fileRefused(f.a, "send", sendArgs(f.agentB, "a", raw, false), "file_quota")
	f.s.Files.Dir = ""
	f.fileRefused(f.b, "list", `{}`, "storage_unavailable")
}

// A slow recipient holds its own owner's one transfer, never the sender's.
func TestFileTransferOwner(t *testing.T) {
	f := newFileFixture(t)
	f.befriend()
	raw := []byte("x")
	id := f.sendSmall(f.a, f.otherAgentX, "a.txt", raw)
	v, _ := f.file(f.other, "receive", `{"id":"`+id+`"}`)
	get := v["download"].(map[string]any)["url"].(string)
	v, _ = f.file(f.a, "send", sendArgs(f.agentB, "b.txt", raw, false))
	put := v["upload"].(map[string]any)["url"].(string)
	// want tries one address while owner's transfer runs.
	want := func(owner, method, url string, want int) {
		t.Helper()
		f.s.transferring.Store(owner, nil)
		defer f.s.transferring.Delete(owner)
		if status, _, body := f.transfer(method, url, raw); status != want {
			t.Errorf("%s: %d %s, want %d", method, status, body, want)
		}
	}
	want(f.otherOwner, "GET", get, 429)
	want(f.owner, "PUT", put, 429)
	want(f.owner, "GET", get, 200)
	want(f.otherOwner, "PUT", put, 200)
}

// An address that no longer works, or is used wrongly, costs no transaction however often it is tried.
func TestFileAddressRefusalsAreFree(t *testing.T) {
	f := newFileFixture(t)
	raw := []byte("0123456789")
	v, _ := f.file(f.a, "send", sendArgs(f.agentB, "a.txt", raw, false))
	put := v["upload"].(map[string]any)["url"].(string)
	free := func(method, url string, body []byte, want int) {
		t.Helper()
		before := f.s.live.Load().epoch
		for range 3 {
			if status, _, _ := f.transfer(method, url, body); status != want {
				t.Errorf("%s: %d, want %d", method, status, want)
			}
		}
		if n := f.s.live.Load().epoch - before; n != 0 {
			t.Errorf("%s answered %d after %d transactions", method, want, n)
		}
	}
	free("PUT", put, raw[1:], 422)
	if status, _, body := f.transfer("PUT", put, raw); status != 200 {
		t.Fatal("upload", status, string(body))
	}
	free("PUT", put, raw, 404)
	id := f.waiting(f.b)[0]
	address := func() string {
		v, _ := f.file(f.b, "receive", `{"id":"`+id+`"}`)
		return v["download"].(map[string]any)["url"].(string)
	}
	replaced, get := address(), address()
	free("GET", replaced, nil, 404)
	// A snapshot from before the address, like another process's, refuses nothing.
	now := f.s.live.Load()
	old := *now
	old.st, old.at = newState(), now.at.Add(-time.Minute)
	f.s.live.Store(&old)
	if status, _, got := f.transfer("GET", get, nil); status != 200 || !bytes.Equal(got, raw) {
		t.Fatal("download", status)
	}
	free("GET", get, nil, 404)
	before := f.s.live.Load().epoch
	if f.usage(f.owner) == `[]` || f.s.live.Load().epoch != before {
		t.Error("counting files took the relay row lock")
	}
}

// The local adapter's routes: the same operations, with paths instead of absolute addresses and no server notice.
func TestFileRoutes(t *testing.T) {
	f := newFileFixture(t)
	token, local := randomToken(), "agent_local_"+strings.ToLower(randomToken()[:6])
	local = strings.NewReplacer("-", "_").Replace(local)
	f.s.mutateState(t, func(st *State) {
		st.Agents[local] = &Agent{Owner: f.owner, Keys: map[string]*Key{"k1": {Public: make([]byte, 32), Credential: hashToken(token)}}}
	})
	call := func(token, op, body string, want int) map[string]any {
		t.Helper()
		r := f.do("POST", f.public+"/v1/files/"+op, token, body)
		if r.status != want {
			r.fail(t, op)
		}
		return r.body
	}
	raw := []byte("from a local agent")
	call("", "list", `{}`, 401)
	call(token, "send", sendArgs(f.otherAgentX, "a", raw, false), 403)
	v := call(token, "send", sendArgs(f.agentB, "로컬.txt", raw, false), 200)
	path := v["upload"].(map[string]any)["path"].(string)
	status, _, body := f.transfer("PUT", path, raw)
	if status != 200 || !strings.Contains(string(body), `"expiresAt"`) || strings.Contains(string(body), "notice") {
		t.Fatal("upload", status, string(body))
	}
	if got := f.waiting(f.b); len(got) != 1 {
		t.Fatal("remote list", got)
	}
	id := f.sendSmall(f.a, local, "원격.txt", raw)
	if list := call(token, "list", `{}`, 200)["files"].([]any); len(list) != 1 || list[0].(map[string]any)["id"] != id {
		t.Fatal("local list", list)
	}
	v = call(token, "receive", `{"id":"`+id+`"}`, 200)
	if status, _, got := f.transfer("GET", v["download"].(map[string]any)["path"].(string), nil); status != 200 || !bytes.Equal(got, raw) {
		t.Fatal("download", status)
	}
	call(token, "ack", `{"id":"`+id+`"}`, 200)
	call(token, "receive", `{"id":"`+id+`"}`, 404)
}
