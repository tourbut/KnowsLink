// A reattach or a key rotation ends the download addresses given under the old key (SCORE-BOOST-003 low 2).
package relay

import (
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReattachEndsOldDownloadAddress(t *testing.T) {
	endsOldDownloadAddress(t, func(st *State, now time.Time) { st.rekey("agent_b", "new", &Key{}, now) })
}

func TestRotateEndsOldDownloadAddress(t *testing.T) {
	endsOldDownloadAddress(t, func(st *State, now time.Time) { st.rotateLocal("agent_b", "new", now) })
}

func endsOldDownloadAddress(t *testing.T, change func(*State, time.Time)) {
	t.Helper()
	keys, err := NewSealer("1:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	if err != nil {
		t.Fatal(err)
	}
	s, st, now := &Service{DataKeys: keys, Files: FileSettings{Dir: "x"}}, newState(), time.Now()
	st.Agents["agent_b"] = &Agent{Owner: "owner_b", Keys: map[string]*Key{"old": {}}}
	f := &File{ID: remoteUUID(now), To: "agent_b", ToOwner: "owner_b", Ready: true, Exp: now.Add(time.Hour)}
	st.Files = map[string]*File{f.ID: f}
	address := func() (fileToken, string) {
		token := strings.TrimPrefix(s.fileLink(f, "get", now, false)["path"].(string), "/files/")
		link, ok := s.openFileLink(token, "get", now)
		if !ok {
			t.Fatal("address does not open")
		}
		return link, token
	}
	works := func(link fileToken, token string) bool {
		_, err := st.fileAt(link, token, httptest.NewRequest("GET", "/files/"+token, nil))
		return err == nil
	}
	link, token := address()
	if !works(link, token) {
		t.Fatal("first address")
	}
	change(st, now)
	if works(link, token) {
		t.Fatal("the old connection's address still works")
	}
	if st.Files[f.ID] != f || !f.Ready {
		t.Fatal("the file did not stay")
	}
	if link, token = address(); !works(link, token) {
		t.Fatal("the new connection gets no address")
	}
}
