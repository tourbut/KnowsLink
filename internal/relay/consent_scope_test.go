// The consent page names everything a text grant opens, in both languages; an arrival-only one names nothing else.
package relay

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConsentNamesEveryTool(t *testing.T) {
	// The words that tell a person about each family of remote tools; a new family needs its own words on the page.
	words := map[string][2]string{
		"knowslink_status":  {"상대의 이름을 보고", "See the names of your connections"},
		"knowslink_send":    {"메시지와 파일을 주고받습니다", "send and receive messages and files"},
		"knowslink_receive": {"메시지와 파일을 주고받습니다", "send and receive messages and files"},
		"knowslink_ack":     {"메시지와 파일을 주고받습니다", "send and receive messages and files"},
		"knowslink_file_":   {"메시지와 파일을 주고받습니다", "send and receive messages and files"},
		"knowslink_memory_": {"메모리를 저장하고 찾고 고치고 지웁니다. 유저 메모리는 내 모든 에이전트가 함께", "Save, search, change and delete memories. All your agents share user memories"},
	}
	page := func(lang string, events, login bool) string {
		w := httptest.NewRecorder()
		w.Header().Set("Content-Language", lang)
		render(w, 200, "remote", map[string]any{"Name": "test host", "ID": "x", "Events": events, "Login": login})
		return w.Body.String()
	}
	for i, lang := range []string{"ko", "en"} {
		for _, login := range []bool{true, false} {
			text, events := page(lang, false, login), page(lang, true, login)
			for _, tool := range remoteTools() {
				name, said := tool.(map[string]any)["name"].(string), ""
				for prefix, w := range words {
					if name == prefix || strings.HasSuffix(prefix, "_") && strings.HasPrefix(name, prefix) {
						said = w[i]
					}
				}
				if said == "" || !strings.Contains(text, said) {
					t.Errorf("%s consent (login %v) does not tell about %s: %q", lang, login, name, said)
				}
				if said != "" && strings.Contains(events, said) {
					t.Errorf("%s arrival-only consent (login %v) tells about %s", lang, login, name)
				}
			}
		}
	}
}
