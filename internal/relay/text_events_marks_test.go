// Marked arrival frames: each queued ID's short hash beside the unchanged queue digest, bounded for the plugin buffer.
package relay

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"testing"
)

// A marks client also sees each queued ID's own sorted short hash, beside the unchanged digest, never the IDs.
func TestMarkedArrivalFrame(t *testing.T) {
	mark := func(id string) string { sum := sha256.Sum256([]byte(id)); return fmt.Sprintf("%x", sum[:4]) }
	marks := []string{mark("a"), mark("b")}
	sort.Strings(marks)
	want := strings.TrimSuffix(arrivalFrame("a,b", true), "\n") + "queued: " + strings.Join(marks, ",") + "\n\n"
	if got := markedArrivalFrame("a,b"); got != want || strings.Contains(got, "a,b") {
		t.Fatalf("marked frame %q, want %q", got, want)
	}
	if markedArrivalFrame("b") != strings.TrimSuffix(arrivalFrame("b", true), "\n")+"queued: "+mark("b")+"\n\n" {
		t.Fatal("single mark")
	}
	many := make([]string, arrivalMarks+1)
	for i := range many {
		many[i] = fmt.Sprint("m", i)
	}
	if pending := strings.Join(many, ","); markedArrivalFrame(pending) != arrivalFrame(pending, true) {
		t.Fatal("oversized set must fall back to the digest frame")
	}
}
