// Keeps the web app dictionary (web/src/i18n/dict.json, badges.json) equal to the Go English table and badge labels.
package relay

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The web app (web/) shows the template text: it reads the English table from web/src/i18n/dict.json (English pages
// only) and the badge labels from badges.json. This test keeps both equal to en and badges; KL_WEB_DICT=write
// regenerates them.
func TestWebDictionary(t *testing.T) {
	for name, table := range map[string]any{"dict.json": map[string]any{"en": en}, "badges.json": badges} {
		var want bytes.Buffer
		enc := json.NewEncoder(&want)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", " ")
		if err := enc.Encode(table); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join("..", "..", "web", "src", "i18n", name)
		if os.Getenv("KL_WEB_DICT") == "write" {
			if err := os.WriteFile(path, want.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want.Bytes()) {
			t.Fatalf("web/src/i18n/%s differs from the Go dictionary; run KL_WEB_DICT=write go test ./internal/relay -run TestWebDictionary", name)
		}
	}
}
