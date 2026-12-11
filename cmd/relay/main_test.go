// Readiness checks prove DB failure is safe and the probe leaks no error text.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tourbut/KnowsLink/internal/relay"
	"github.com/tourbut/KnowsLink/web"
)

func TestReadiness(t *testing.T) {
	for _, test := range []struct {
		method, path string
		pingError    error
		status       int
	}{
		{http.MethodGet, "/healthz", nil, http.StatusOK},
		{http.MethodGet, "/healthz", errors.New("example-secret"), http.StatusServiceUnavailable},
		{http.MethodPost, "/healthz", nil, http.StatusMethodNotAllowed},
	} {
		response := httptest.NewRecorder()
		healthHandler(func(context.Context) error { return test.pingError }).ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
		if response.Code != test.status || strings.Contains(response.Body.String(), "example-secret") {
			t.Fatalf("%s %s: unexpected response %d %s", test.method, test.path, response.Code, response.Body.String())
		}
	}
}

// SAR-MCP-RUST-001: the internal /mcp listener starts only with a strong shared secret.
func TestInternalServer(t *testing.T) {
	if s, err := internalServer(nil, "", ""); s != nil || err != nil {
		t.Fatal("no secret must leave the listener off", err)
	}
	if _, err := internalServer(nil, "short", ""); err == nil || strings.Contains(err.Error(), "short") {
		t.Fatal("weak secret accepted or echoed", err)
	}
	if _, err := internalServer(nil, strings.Repeat("s", 32), "nohost"); err == nil {
		t.Fatal("address without port accepted")
	}
	if s, err := internalServer(&relay.Service{}, strings.Repeat("s", 32), ""); err != nil || s.Addr != ":8081" {
		t.Fatal("default internal address", err)
	}
}

func TestWebUISetting(t *testing.T) {
	for _, v := range []string{"", "0"} {
		if app, err := webUI(v); app != nil || err != nil {
			t.Fatalf("KNOWSLINK_WEB_UI=%q: %v %v", v, app, err)
		}
	}
	for _, v := range []string{"true", "on"} {
		if _, err := webUI(v); err == nil {
			t.Fatalf("KNOWSLINK_WEB_UI=%q accepted", v)
		}
	}
	// "1" in a binary without the app (no -tags webui) stops startup instead of serving templates.
	_, built := web.Dist()
	if app, err := webUI("1"); (err == nil) != (built == nil) || (err == nil) != (app != nil) {
		t.Fatalf("KNOWSLINK_WEB_UI=1: %v %v (built: %v)", app, err, built)
	}
}

func TestOwnerStorage(t *testing.T) {
	key := func(fill string) string {
		return base64.StdEncoding.EncodeToString([]byte(strings.Repeat(fill, 32)))
	}
	set := func(keys, sealKey, items string) (*relay.Service, error) {
		t.Setenv("KNOWSLINK_DATA_KEYS", keys)
		t.Setenv("KNOWSLINK_SEAL_KEY", sealKey)
		t.Setenv("KNOWSLINK_MEMORY_OWNER_ITEMS", items)
		s := &relay.Service{}
		return s, ownerStorage(s)
	}
	if s, err := set("", key("s"), ""); err != nil || s.DataKeys != nil || s.Memory != relay.DefaultMemoryLimits {
		t.Fatal("unset storage", s.Memory, err)
	}
	if s, err := set("2:"+key("b")+",1:"+key("a"), key("s"), "7"); err != nil || s.DataKeys == nil || s.Memory.OwnerItems != 7 {
		t.Fatal("storage", err)
	}
	for _, bad := range [][3]string{{key("a"), "", ""}, {"1:" + key("s"), key("s"), ""}, {"1:" + key("s"), "2:" + key("s"), ""}, {"2:" + key("b") + ",1:" + key("s"), "3:" + key("c") + ",4:" + key("s"), ""}, {"1:x", "", ""}, {"1:" + key("a"), "", "0"}, {"1:" + key("a"), "", "x"}} {
		if _, err := set(bad[0], bad[1], bad[2]); err == nil || strings.Contains(err.Error(), key("a")) {
			t.Fatal("accepted or echoed", bad, err)
		}
	}
}

func TestFileSettings(t *testing.T) {
	set := func(dir, inline, seconds, keep string) (relay.FileSettings, error) {
		t.Setenv("KNOWSLINK_FILE_DIR", dir)
		t.Setenv("KNOWSLINK_FILE_INLINE_BYTES", inline)
		t.Setenv("KNOWSLINK_FILE_TTL_SECONDS", seconds)
		t.Setenv("KNOWSLINK_FILE_KEEP_ACKED", keep)
		s := &relay.Service{}
		err := fileSettings(s)
		return s.Files, err
	}
	if f, err := set("", "", "", ""); err != nil || f != relay.DefaultFileSettings {
		t.Fatal("unset", f, err)
	}
	dir := t.TempDir()
	if f, err := set(dir, "1000", "60", "1"); err != nil || f != (relay.FileSettings{Dir: dir, ItemBytes: 10 << 20, InlineBytes: 1000, TTL: time.Minute, KeepAcked: true}) {
		t.Fatal("set", f, err)
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Fatal("the write check leaves a file", err)
	}
	for _, bad := range [][4]string{{dir + "/none", "", "", ""}, {dir, "1048577", "", ""}, {dir, "0", "", ""}, {dir, "", "3601", ""}, {dir, "", "", "yes"}} {
		if _, err := set(bad[0], bad[1], bad[2], bad[3]); err == nil {
			t.Fatal("accepted", bad)
		}
	}
}
