// Keeps the web app dictionary (web/src/i18n/dict.json) equal to the Go English table and badge labels.
package relay

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The web app (web/) shows the template text: it reads the English table and badge labels from
// web/src/i18n/dict.json, which this test keeps equal to en and badges. KL_WEB_DICT=write regenerates the file.
func TestWebDictionary(t *testing.T) {
	var want bytes.Buffer
	enc := json.NewEncoder(&want)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(map[string]any{"en": en, "badges": badges}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("..", "..", "web", "src", "i18n", "dict.json")
	if os.Getenv("KL_WEB_DICT") == "write" {
		if err := os.WriteFile(path, want.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want.Bytes()) {
		t.Fatal("web/src/i18n/dict.json differs from the Go dictionary; run KL_WEB_DICT=write go test ./internal/relay -run TestWebDictionary")
	}
}
