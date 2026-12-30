//go:build integration

// Ways a file could be lost, cut or doubled on real Postgres, Redis, disk and TCP: a cut download, a record or a disk that
// refuses the save, the cleanup beside a transfer, a restarted relay, one address used twice at once, and a full list.
package relay

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// restarted is the same fixture served by a relay process that has just started: the same stores, disk and configuration,
// and nothing in memory.
func (f *memoryFixture) restarted() *memoryFixture {
	f.t.Helper()
	s := secondRelay(f.t, f.s)
	s.DataKeys, s.Memory, s.Files = dataKeys(f.t, "1:", 8), f.s.Memory, f.s.Files
	server := httptest.NewServer(s.Handler())
	f.t.Cleanup(server.Close)
	b, out := *f.blackbox, *f
	b.s, b.public, b.mcp = s, server.URL, server.URL+"/mcp"
	out.blackbox = &b
	return &out
}

func randomBytes(n int) []byte {
	raw := make([]byte, n)
	_, _ = rand.Read(raw)
	return raw
}

// halfUpload starts a PUT of raw and returns once a part of file id is on disk; finish sends the rest and returns the answer.
func (f *memoryFixture) halfUpload(id, put string, raw []byte) (finish func() (int, string)) {
	f.t.Helper()
	body, w := io.Pipe()
	req, _ := http.NewRequest("PUT", f.public+strings.TrimPrefix(put, blackboxOrigin), body)
	req.ContentLength = int64(len(raw))
	type answer struct {
		status int
		body   string
	}
	done := make(chan answer, 1)
	f.t.Cleanup(func() { _ = w.CloseWithError(io.ErrClosedPipe) }) // a test that fails half way must not hold the server open
	go func() {
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			done <- answer{0, err.Error()}
			return
		}
		defer res.Body.Close()
		out, _ := io.ReadAll(res.Body)
		done <- answer{res.StatusCode, string(out)}
	}()
	_, _ = w.Write(raw[:len(raw)/2])
	f.soon("a stored part", func() bool {
		info, err := os.Stat(filepath.Join(f.s.Files.Dir, id))
		return err == nil && info.Size() > 0
	})
	return func() (int, string) {
		_, _ = w.Write(raw[len(raw)/2:]) // fails when the relay has already refused
		_ = w.Close()
		a := <-done
		return a.status, a.body
	}
}

// address asks for a new download address of file id.
func (f *memoryFixture) address(id string) string {
	f.t.Helper()
	v, _ := f.file(f.b, "receive", `{"id":"`+id+`"}`)
	return v["download"].(map[string]any)["url"].(string)
}

func (f *memoryFixture) downloads(id string, want []byte, when string) {
	f.t.Helper()
	if status, _, got := f.transfer("GET", f.address(id), nil); status != 200 || !bytes.Equal(got, want) {
		f.t.Fatal(when, "the file is", status, len(got), "bytes, want", len(want))
	}
}

// A download that ends early never looks whole to the recipient, whichever side ended it, and a new address gives it all.
func TestFileDownloadCutOff(t *testing.T) {
	f := newFileFixture(t)
	raw := randomBytes(8 * fileChunk)
	id, put := f.upload("cut.bin", raw)
	if status, _, body := f.transfer("PUT", put, raw); status != 200 {
		t.Fatal("upload", status, string(body))
	}
	get := func() *http.Response {
		t.Helper()
		res, err := http.Get(f.public + strings.TrimPrefix(f.address(id), blackboxOrigin))
		if err != nil {
			t.Fatal("download", err)
		}
		t.Cleanup(func() { _ = res.Body.Close() })
		if res.StatusCode != 200 || res.ContentLength != int64(len(raw)) {
			t.Fatal("download", res.Status, res.ContentLength)
		}
		return res
	}
	// The relay finds a later part unreadable after it has sent the earlier ones.
	path := filepath.Join(f.s.Files.Dir, id)
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	parts := bytes.SplitAfter(stored, []byte("\n"))
	parts[5] = []byte("damaged\n")
	if err = os.WriteFile(path, bytes.Join(parts, nil), 0o600); err != nil {
		t.Fatal(err)
	}
	res := get()
	got, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err == nil || !bytes.Equal(got, raw[:len(got)]) {
		t.Fatal("a partial file ended as if it were whole:", len(got), "of", len(raw), err)
	}
	if err = os.WriteFile(path, stored, 0o600); err != nil {
		t.Fatal(err)
	}
	idle := func() bool { _, busy := f.s.transferring.Load(f.owner); return !busy }
	f.soon("the end of the damaged transfer", idle)
	f.downloads(id, raw, "after the damaged transfer")

	// The recipient's connection ends after the first bytes.
	res = get()
	if _, err = io.ReadFull(res.Body, make([]byte, 1000)); err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	f.soon("the end of the cut transfer", idle)
	if list := f.waiting(f.b); !slices.Equal(list, []string{id}) {
		t.Fatal("list after the cut", list)
	}
	f.downloads(id, raw, "after the cut")
}

// Bytes on disk whose record cannot be saved are not a sent file: the sender is told, and nothing is left to receive.
func TestFileRecordSaveFails(t *testing.T) {
	f := newFileFixture(t)
	raw := randomBytes(4 * fileChunk)
	for _, late := range []bool{false, true} {
		id, put := f.upload("record.bin", raw)
		finish := f.halfUpload(id, put, raw)
		stop := f.refuseSaves("UPDATE ON relay_state", "true", late)
		status, body := finish()
		stop()
		if status != 503 || !strings.Contains(body, "unavailable") || strings.Contains(body, "sent") {
			t.Fatal("the sender is told", status, body, "at commit", late)
		}
		if list := f.waiting(f.b); len(list) != 0 || f.onDisk() != 0 || f.usage(f.owner) != `[]` {
			t.Fatal("left behind", list, f.onDisk(), f.usage(f.owner))
		}
		f.fileRefused(f.b, "receive", `{"id":"`+id+`"}`, "file_not_found")
		if got := received(t, f.post(f.b, receiveCall)); len(got) != 0 {
			t.Fatal("notice of a file that was not sent", got)
		}
	}
	id, put := f.upload("record.bin", raw)
	if status, _, body := f.transfer("PUT", put, raw); status != 200 {
		t.Fatal("upload after the failure", status, string(body))
	}
	f.downloads(id, raw, "after the failure")
}

// A disk that takes a part and then no more leaves no part behind, and the file can be sent once there is room.
func TestFileDiskFull(t *testing.T) {
	f := newFileFixture(t)
	raw := randomBytes(6 * fileChunk)
	id, put := f.upload("full.bin", raw)
	finish := f.halfUpload(id, put, raw)
	free := fullDisk(t, filepath.Join(f.s.Files.Dir, id))
	status, body := finish()
	free()
	if status != 503 || !strings.Contains(body, "unavailable") {
		t.Fatal("the sender is told", status, body)
	}
	f.noTrace(id)
	id, put = f.upload("full.bin", raw)
	if status, _, body := f.transfer("PUT", put, raw); status != 200 {
		t.Fatal("upload with room again", status, string(body))
	}
	f.downloads(id, raw, "with room again")
}

// The cleanup, in this relay and in another on the same disk, takes only what has no record: never a file being
// uploaded or one that waits.
func TestFileCleanupBesideTransfers(t *testing.T) {
	f := newFileFixture(t)
	other := f.restarted()
	waits, raw := []byte("this one waits"), randomBytes(4*fileChunk)
	waiting := f.sendSmall(f.a, f.agentB, "waits.txt", waits)
	id, put := f.upload("moving.bin", raw)
	finish := f.halfUpload(id, put, raw)
	leftover := filepath.Join(f.s.Files.Dir, "00000000-0000-7000-8000-000000000001")
	if err := os.WriteFile(leftover, waits, 0o600); err != nil {
		t.Fatal(err)
	}
	clean := func(left int) {
		t.Helper()
		for _, s := range []*Service{f.s, other.s, f.s} {
			if err := s.cleanup(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
		if f.onDisk() != left {
			t.Fatal("on disk", f.onDisk(), "want", left)
		}
	}
	clean(2)
	// The last part is on disk and closed while a cleanup that listed the file is about to judge it, before its record says
	// it is complete: the row lock held here puts the cleanup first and the record second.
	ctx := context.Background()
	hold, err := f.s.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hold.Rollback(ctx) }()
	if _, err = hold.Exec(ctx, "SELECT FROM relay_state FOR UPDATE"); err != nil {
		t.Fatal(err)
	}
	cleaned, uploaded := make(chan error, 1), make(chan string, 1)
	go func() { cleaned <- other.s.cleanup(ctx) }()
	f.lockWaiters(1)
	go func() { status, body := finish(); uploaded <- fmt.Sprint(status, " ", body) }()
	f.lockWaiters(2)
	if err = hold.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-cleaned; err != nil {
		t.Fatal("cleanup", err)
	}
	if answer := <-uploaded; !strings.HasPrefix(answer, "200 ") {
		t.Fatal("the upload the cleanup met", answer)
	}
	clean(2)
	f.downloads(id, raw, "after the cleanup")
	f.downloads(waiting, waits, "after the cleanup")
}

// A file sent before the relay restarted is received whole after it, by address and in the answer itself.
func TestFileSurvivesARelayRestart(t *testing.T) {
	f := newFileFixture(t)
	raw := randomBytes(3*fileChunk + 7)
	id, put := f.upload("restart.bin", raw)
	if status, _, body := f.transfer("PUT", put, raw); status != 200 {
		t.Fatal("upload", status, string(body))
	}
	small := []byte("작은 파일 🙂")
	inline := f.sendSmall(f.a, f.agentB, "small.txt", small)
	usage := f.usage(f.owner)

	next := f.restarted()
	if list := next.waiting(f.b); !slices.Equal(list, []string{id, inline}) {
		t.Fatal("list after the restart", list)
	}
	next.downloads(id, raw, "after the restart")
	v, block := next.file(f.b, "receive", `{"id":"`+inline+`","inline":true}`)
	got, _ := base64.StdEncoding.DecodeString(block["resource"].(map[string]any)["blob"].(string))
	if !bytes.Equal(got, small) || v["file"].(map[string]any)["name"] != "small.txt" {
		t.Fatal("inline after the restart", string(got), v)
	}
	if got := next.usage(f.owner); got != usage {
		t.Fatal("usage after the restart", got, "want", usage)
	}
	next.file(f.b, "ack", `{"id":"`+id+`"}`)
	if list := f.waiting(f.b); !slices.Equal(list, []string{inline}) || f.onDisk() != 1 {
		t.Fatal("after the acknowledgement", list, f.onDisk())
	}
}

// One address takes one upload, even when several start together on two relays: one is stored whole and announced once.
func TestFileAddressUsedTwiceAtOnce(t *testing.T) {
	f := newFileFixture(t)
	other := f.restarted()
	const size = 2 * fileChunk
	open := func() (id, put string) {
		t.Helper()
		// Without a digest nothing but the address tells the uploads apart.
		v, _ := f.file(f.a, "send", fmt.Sprintf(`{"to":%q,"file":{"name":"one.bin","mimeType":"text/plain","size":%d}}`, f.agentB, size))
		return v["file"].(map[string]any)["id"].(string), v["upload"].(map[string]any)["url"].(string)
	}
	stored := func(id string, want []byte) {
		t.Helper()
		if list := f.waiting(f.b); !slices.Equal(list, []string{id}) || f.onDisk() != 1 {
			t.Fatal("stored", list, f.onDisk())
		}
		f.downloads(id, want, "after two uploads")
		if got := received(t, f.post(f.b, receiveCall)); len(got) != 1 {
			t.Fatal("notices", got)
		} else {
			for notice := range got {
				f.named(f.b, "knowslink_ack", `{"id":"`+notice+`"}`)
			}
		}
		f.file(f.b, "ack", `{"id":"`+id+`"}`)
	}
	// The second starts while the first is half done.
	id, put := open()
	first, second := randomBytes(size), randomBytes(size)
	finish := f.halfUpload(id, put, first)
	for _, relay := range []*memoryFixture{f, other} {
		if status, _, body := relay.transfer("PUT", put, second); status != 404 || !strings.Contains(string(body), "file_link_invalid") {
			t.Fatal("the second upload", status, string(body))
		}
	}
	if status, body := finish(); status != 200 {
		t.Fatal("the first upload", status, body)
	}
	stored(id, first)

	// All start together.
	id, put = open()
	type answer struct {
		status int
		raw    []byte
	}
	const uploads = 4
	answers, start := make(chan answer, uploads), make(chan struct{})
	for n := range uploads {
		raw := randomBytes(size)
		go func() {
			<-start
			req, _ := http.NewRequest("PUT", []string{f.public, other.public}[n%2]+strings.TrimPrefix(put, blackboxOrigin), bytes.NewReader(raw))
			res, err := http.DefaultClient.Do(req)
			if err != nil { // the relay refused before it read the body and closed the connection
				answers <- answer{}
				return
			}
			_ = res.Body.Close()
			answers <- answer{res.StatusCode, raw}
		}()
	}
	close(start)
	var won [][]byte
	for range uploads {
		if a := <-answers; a.status == 200 {
			won = append(won, a.raw)
		} else if a.status != 0 && a.status != 404 && a.status != 429 {
			t.Error("a second upload answers", a.status)
		}
	}
	if len(won) != 1 {
		t.Fatal(len(won), "uploads of one address were accepted")
	}
	stored(id, won[0])
}

// An owner's full list refuses a new file and leaves every earlier one; room comes back with an acknowledgement.
func TestFileWaitingLimitKeepsEarlierFiles(t *testing.T) {
	f := newFileFixture(t)
	body := func(n int) []byte { return []byte(fmt.Sprintf("file number %02d", n)) }
	ids := []string{}
	for n := range ownerFileLimit {
		ids = append(ids, f.sendSmall(f.a, f.agentB, fmt.Sprintf("%02d.txt", n), body(n)))
	}
	f.fileRefused(f.a, "send", sendArgs(f.agentB, "over.txt", []byte("one too many"), true), "file_quota")
	f.fileRefused(f.a, "send", sendArgs(f.agentB, "over.txt", []byte("one too many"), false), "file_quota")
	if list := f.waiting(f.b); !slices.Equal(list, ids) || f.onDisk() != ownerFileLimit {
		t.Fatal("after the refusal", len(list), f.onDisk())
	}
	for n, id := range ids {
		_, block := f.file(f.b, "receive", `{"id":"`+id+`","inline":true}`)
		if got, _ := base64.StdEncoding.DecodeString(block["resource"].(map[string]any)["blob"].(string)); !bytes.Equal(got, body(n)) {
			t.Fatal("file", n, "holds", string(got))
		}
	}
	f.file(f.b, "ack", `{"id":"`+ids[0]+`"}`)
	last := f.sendSmall(f.a, f.agentB, "room.txt", []byte("there is room"))
	if list := f.waiting(f.b); !slices.Equal(list, append(ids[1:], last)) {
		t.Fatal("after an acknowledgement", list)
	}
}
