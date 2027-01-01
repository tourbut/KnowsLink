//go:build integration

// 5b-15: a Redis that comes back empty under a relay that restarts too loses every file record (they live only there,
// ephemeral.go); cleanup then takes the bytes nobody can reach and nothing else.
package relay

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/redis/go-redis/v9"
)

// ownRedis is a logical Redis database only this test writes, so its FLUSHDB empties nothing another test holds.
func ownRedis(t *testing.T) *redis.Client {
	t.Helper()
	options := *testRedis().Options()
	options.DB = 15
	if testRedis().Options().DB == 15 {
		options.DB = 14
	}
	rdb := redis.NewClient(&options)
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

func TestFileBytesLeftByAnEmptiedRedis(t *testing.T) {
	f := newFileFixture(t)
	rdb := ownRedis(t)
	ctx := context.Background()
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	f.s.Redis = rdb // the next commit finds its copy missing here and writes it back from this process (keptEphemeral)
	dir := f.s.Files.Dir

	// Two files uploaded through their one-time addresses and one small file in the call, all over real HTTP.
	first, second := randomBytes(2*fileChunk+5), randomBytes(fileChunk/2)
	var before []string
	for i, raw := range [][]byte{first, second} {
		id, put := f.upload([]string{"one.bin", "two.bin"}[i], raw)
		if status, _, body := f.transfer("PUT", put, raw); status != 200 {
			t.Fatal("upload", status, string(body))
		}
		before = append(before, id)
	}
	before = append(before, f.sendSmall(f.a, f.agentB, "small.txt", []byte("작은 파일")))
	if list := f.waiting(f.b); !slices.Equal(list, before) || f.onDisk() != 3 {
		t.Fatal("before", list, f.onDisk())
	}
	// Files in the folder that are not ours: cleanup must leave their names and contents.
	foreign := map[string][]byte{"other.txt": []byte("not a relay file"), filepath.Join("notes", "keep.md"): []byte("# kept")}
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, raw := range foreign {
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Redis restarts empty and so does the relay: a new service and HTTP server over the same Postgres and folder.
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	s := &Service{Redis: rdb, Pool: messagePool(t), Google: f.s.Google, Sealer: f.s.Sealer}
	s.DataKeys, s.Memory, s.Files = dataKeys(t, "1:", 8), f.s.Memory, f.s.Files
	server := httptest.NewServer(s.Handler())
	t.Cleanup(server.Close)
	b, next := *f.blackbox, *f
	b.s, b.public, b.mcp = s, server.URL, server.URL+"/mcp"
	next.blackbox = &b

	if list := next.waiting(f.b); len(list) != 0 {
		t.Fatal("records survived the empty Redis", list)
	}
	after := randomBytes(fileChunk + 3)
	kept, put := next.upload("after.bin", after)
	if status, _, body := next.transfer("PUT", put, after); status != 200 {
		t.Fatal("upload after the flush", status, string(body))
	}

	if err := s.cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range before {
		if _, err := os.Stat(filepath.Join(dir, id)); !os.IsNotExist(err) {
			t.Fatal("bytes without a record stay", id, err)
		}
		next.fileRefused(f.b, "receive", `{"id":"`+id+`"}`, "file_not_found")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if want := []string{kept, "notes", "other.txt"}; !slices.Equal(names, want) {
		t.Fatal("folder after cleanup", names, "want", want)
	}
	for name, raw := range foreign {
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || !bytes.Equal(got, raw) {
			t.Fatal("a file that is not ours changed", name, err)
		}
	}
	// The file sent after the flush is still whole: listed, under its name, with the bytes that were sent.
	if list := next.waiting(f.b); !slices.Equal(list, []string{kept}) {
		t.Fatal("list after cleanup", list)
	}
	if v, _ := next.file(f.b, "receive", `{"id":"`+kept+`"}`); v["file"].(map[string]any)["name"] != "after.bin" {
		t.Fatal("name after cleanup", v)
	}
	next.downloads(kept, after, "after cleanup")
}
