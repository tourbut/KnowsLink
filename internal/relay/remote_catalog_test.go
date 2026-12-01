// The Rust /mcp shell (mcp/) answers discovery and tools/list itself; this golden file keeps its copy equal to ours.
package relay

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestRemoteCatalogGolden(t *testing.T) {
	const path = "../../mcp/testdata/catalog.json"
	var want bytes.Buffer
	if err := json.NewEncoder(&want).Encode(map[string]any{"instructions": remoteInstructions, "serverInfo": remoteServerInfo, "tools": remoteTools()}); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_MCP_CATALOG") == "1" {
		if err := os.WriteFile(path, want.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want.Bytes()) {
		t.Fatalf("%s differs from the relay's catalog; rerun with UPDATE_MCP_CATALOG=1 and update mcp/src/catalog.rs to match", path)
	}
}
