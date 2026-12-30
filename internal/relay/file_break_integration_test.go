//go:build integration

// Files that go wrong on real Postgres, Redis, disk and TCP: a cut upload, other bytes than promised, a missed hour.
package relay

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// upload opens a file record for raw and returns its ID and one-time address.
func (f *memoryFixture) upload(name string, raw []byte) (id, put string) {
	f.t.Helper()
	v, _ := f.file(f.a, "send", sendArgs(f.agentB, name, raw, false))
	return v["file"].(map[string]any)["id"].(string), v["upload"].(map[string]any)["url"].(string)
}

// noTrace checks that id left nothing: not for the recipient, on disk, in the owner's storage, or in the waiting-file share.
func (f *memoryFixture) noTrace(id string) {
	f.t.Helper()
	if got := f.waiting(f.b); len(got) != 0 {
		f.t.Fatal("listed", got)
	}
	f.fileRefused(f.b, "receive", `{"id":"`+id+`"}`, "file_not_found")
	if got := received(f.t, f.post(f.b, receiveCall)); len(got) != 0 {
		f.t.Fatal("notice", got)
	}
	if got := f.usage(f.owner); f.onDisk() != 0 || got != `[]` {
		f.t.Fatal("storage", f.onDisk(), got)
	}
	f.s.mutateState(f.t, func(st *State) {
		if len(st.Files) != 0 {
			f.t.Error("a record still takes a place", len(st.Files))
		}
	})
}

// soon waits for what a cut connection makes the relay do on its own.
func (f *memoryFixture) soon(what string, done func() bool) {
	f.t.Helper()
	for end := time.Now().Add(10 * time.Second); !done(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			f.t.Fatal("still waiting: ", what)
		}
	}
}

func TestFileUploadCutOff(t *testing.T) {
	f := newFileFixture(t)
	raw := make([]byte, 4*fileChunk)
	_, _ = rand.Read(raw)
	id, put := f.upload("cut.bin", raw)
	host := strings.TrimPrefix(f.public, "http://")
	conn, err := net.Dial("tcp", host)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	fmt.Fprintf(conn, "PUT %s HTTP/1.1\r\nHost: %s\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n", strings.TrimPrefix(put, blackboxOrigin), host, len(raw))
	if _, err = conn.Write(raw[:len(raw)/2]); err != nil {
		t.Fatal(err)
	}
	// Cut only once a part is on disk; otherwise there would be nothing to clean up.
	f.soon("a stored part", func() bool {
		info, err := os.Stat(filepath.Join(f.s.Files.Dir, id))
		return err == nil && info.Size() > 0
	})
	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}
	f.soon("the end of the cut transfer", func() bool { _, busy := f.s.transferring.Load(f.owner); return !busy })
	f.noTrace(id)
	// An address starts one transfer, so the sender needs a new one; the cut file must not block that.
	if status, _, body := f.transfer("PUT", put, raw); status != 404 || !strings.Contains(string(body), "file_link_invalid") {
		t.Fatal("second use of the address", status, string(body))
	}
	f.noTrace(id)
	id, put = f.upload("cut.bin", raw)
	if status, _, body := f.transfer("PUT", put, raw); status != 200 {
		t.Fatal("upload after the cut", status, string(body))
	}
	if got := f.waiting(f.b); len(got) != 1 || got[0] != id {
		t.Fatal("list", got)
	}
	v, _ := f.file(f.b, "receive", `{"id":"`+id+`"}`)
	if status, _, got := f.transfer("GET", v["download"].(map[string]any)["url"].(string), nil); status != 200 || !bytes.Equal(got, raw) {
		t.Fatal("download", status, len(got))
	}
}

func TestFileUploadWithOtherBytes(t *testing.T) {
	f := newFileFixture(t)
	raw := make([]byte, fileChunk+1000)
	_, _ = rand.Read(raw)
	id, put := f.upload("other.bin", raw)
	other := bytes.Clone(raw)
	other[len(other)-1] ^= 1 // the first part is right and already stored when this one shows
	if status, _, body := f.transfer("PUT", put, other); status != 422 || !strings.Contains(string(body), "file_digest_mismatch") {
		t.Fatal("other bytes", status, string(body))
	}
	f.noTrace(id)
	if status, _, body := f.transfer("PUT", put, raw); status != 404 || !strings.Contains(string(body), "file_link_invalid") {
		t.Fatal("second use of the address", status, string(body))
	}
	f.noTrace(id)
}

func TestFileExpiresBeforeReceipt(t *testing.T) {
	f := newFileFixture(t)
	f.s.Files.TTL = 4 * time.Second
	raw := []byte("nobody came for this")
	address := func(id string) string {
		t.Helper()
		v, _ := f.file(f.b, "receive", `{"id":"`+id+`"}`)
		return v["download"].(map[string]any)["url"].(string)
	}
	id := f.sendSmall(f.a, f.agentB, "missed.txt", raw)
	// The same kind of address works before the deadline, so the refusals below are about time.
	if status, _, got := f.transfer("GET", address(id), nil); status != 200 || !bytes.Equal(got, raw) {
		t.Fatal("download in time", status)
	}
	get := address(id)
	var exp time.Time
	f.s.mutateState(t, func(st *State) { exp = st.Files[id].Exp })
	f.sleepUntil(exp)
	gone := func(when string) {
		t.Helper()
		if status, _, got := f.transfer("GET", get, nil); status != 404 || bytes.Contains(got, raw) {
			t.Fatal(when, "the address gives", status, string(got))
		}
		for _, args := range []string{`{"id":"` + id + `"}`, `{"id":"` + id + `","inline":true}`} {
			f.fileRefused(f.b, "receive", args, "file_not_found")
		}
		if got := f.waiting(f.b); len(got) != 0 {
			t.Fatal(when, "listed", got)
		}
	}
	if gone("before the cleanup"); f.onDisk() != 1 {
		t.Fatal("the cleanup has already run")
	}
	if err := f.s.cleanup(context.Background()); err != nil || f.onDisk() != 0 || f.usage(f.owner) != `[]` {
		t.Fatal("after the cleanup", f.onDisk(), err)
	}
	gone("after the cleanup")
}
