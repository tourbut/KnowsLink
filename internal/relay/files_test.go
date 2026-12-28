// What a file may be called, and the one-time addresses that carry it (SAR-FILES-001 F2, F3).
package relay

import (
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFileNames(t *testing.T) {
	for _, name := range []string{"a", "보고서.pdf", "a b (1).txt", ".env", "con.x.txt2"[4:], "console.log", "com10.txt", "naïve–π.md", strings.Repeat("가", 66)} {
		if strings.HasPrefix(name, ".") != !fileNameOK(name) {
			t.Errorf("%q: %t", name, fileNameOK(name))
		}
	}
	for _, name := range []string{"", ".", "..", "../x", "a/b", `a\b`, "C:x", "a:b", "x\x00", "a\nb", "a\x1b[2J", "x‮fdp.exe", "a​b", "a b", "\xff", "NUL", "nul.txt", "Com1.log", "con .txt", "lpt¹", "conin$", "a.", "a ", " a", "a*", "a?", "a|b", `a"b`, "<a>", strings.Repeat("가", 67)} {
		if fileNameOK(name) {
			t.Errorf("%q accepted", name)
		}
	}
}

func TestFileNameProblems(t *testing.T) {
	for name, want := range map[string]string{
		"": "empty", strings.Repeat("a", 201): "200 bytes", "../evil.txt": "path separator", `a\b`: "path separator", "a:b": "one of",
		"a\nb": "invisible", "x\u202efdp.exe": "invisible", "..": "dot or a space", " a": "dot or a space", "NUL.txt": "Windows",
	} {
		if got := fileNameProblem(name); !strings.Contains(got, want) {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

func TestFileAddresses(t *testing.T) {
	keys, err := NewSealer("1:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	if err != nil {
		t.Fatal(err)
	}
	s, now := &Service{DataKeys: keys, Files: FileSettings{Dir: "x"}}, time.Now()
	token := func(f *File, op string, at time.Time) string {
		return strings.TrimPrefix(s.fileLink(f, op, at, false)["path"].(string), "/files/")
	}
	f := &File{ID: remoteUUID(now), Owner: "owner_" + strings.Repeat("a", 43)}
	put := token(f, "put", now)
	if v, ok := s.openFileLink(put, "put", now); !ok || v.ID != f.ID || v.Owner != f.Owner || f.Link != hashToken(put) {
		t.Fatal("own address", v, ok)
	}
	if len(put) < 64 || len(put) > 512 {
		t.Fatal("the public ingress rule admits 64 to 512 characters", len(put))
	}
	for name, ok := range map[string]bool{
		"other method": second(s.openFileLink(put, "get", now)),
		"HEAD":         second(s.openFileLink(put, "head", now)),
		"expired":      second(s.openFileLink(put, "put", now.Add(fileLinkTTL))),
		"changed":      second(s.openFileLink("A"+put[1:], "put", now)),
		"made up":      second(s.openFileLink(base64.RawURLEncoding.EncodeToString([]byte(`{"Op":"put"}`)), "put", now)),
		"turned off":   second((&Service{DataKeys: keys}).openFileLink(put, "put", now)),
	} {
		if ok {
			t.Error(name, "address works")
		}
	}
	// A download address never outlives its file.
	f.Ready, f.Exp = true, now.Add(time.Minute)
	if get := token(f, "get", now); !second(s.openFileLink(get, "get", now)) || second(s.openFileLink(get, "get", f.Exp)) {
		t.Fatal("download address")
	}
}

// An overlapping transfer is refused with the retry instant clients tell apart from a full message store by.
func TestBusyTransferSaysWhenToRetry(t *testing.T) {
	keys, err := NewSealer("1:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	f := &File{ID: remoteUUID(now), Owner: "owner_a"}
	for name, busy := range map[string]func(*Service){
		"same owner": func(s *Service) { s.transferring.Store(f.Owner, nil) },
		"all places": func(s *Service) { s.transfers.Add(fileTransfers) },
	} {
		s := &Service{DataKeys: keys, Files: FileSettings{Dir: "x"}}
		path := s.fileLink(f, "put", now, false)["path"].(string)
		busy(s)
		r, w := httptest.NewRequest("PUT", path, strings.NewReader("x")), httptest.NewRecorder()
		r.SetPathValue("token", strings.TrimPrefix(path, "/files/"))
		s.fileTransfer(w, r)
		var body struct {
			Error   string    `json:"error"`
			RetryAt time.Time `json:"retry_at"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 429 || w.Header().Get("Retry-After") != "1" || body.Error != "capacity" || body.RetryAt.Before(now.Truncate(time.Second)) || body.RetryAt.After(time.Now().Add(time.Second)) {
			t.Errorf("%s: %d %s %v", name, w.Code, w.Body, err)
		}
	}
}

func second[T any](_ T, ok bool) bool { return ok }
