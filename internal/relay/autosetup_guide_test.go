// SAR-AUTOSETUP-001 AC-10: the setup command appears only for Claude Code and Codex, carries the page language and the
// released plugin version, and the guide text matches D04 in Korean and English.
package relay

import (
	"bytes"
	"encoding/json"
	"html"
	"html/template"
	"os"
	"strings"
	"testing"
)

func TestAutosetupGuideOnlyForClaudeAndCodex(t *testing.T) {
	var plugin struct{ Version string }
	raw, err := os.ReadFile("../../adapters/.claude-plugin/plugin.json")
	if err != nil || json.Unmarshal(raw, &plugin) != nil || plugin.Version == "" {
		t.Fatal("plugin version", err)
	}
	command := "& ([scriptblock]::Create((irm https://link.knowslog.com/install/" + plugin.Version + "/knowslink-setup.ps1))) -App "
	want := map[string]map[string][]string{
		"ko": {
			"claude": {"원격 MCP 또는 이전 방식 자동 설정", "이 컴퓨터의 PowerShell에서 실행할 명령", "메시지를 받을 세션에서 <code>/knowslink-session on</code>을 실행하세요.", "#이전-방식", "이전 방식(지원 종료 예정) 문서"},
			"codex":  {"원격 MCP 또는 이전 방식 자동 설정 · 도착 알림 없음", "(예: <code>approval_policy = &#34;on-request&#34;</code>)로 Codex를 열고", "Codex 화면에는 도착 알림이 없습니다.", "#이전-방식"},
			"orca":   {"로컬 MCP · 수동 설치", "<code>orca install</code>", "<code>orca bot tools add</code> 한 줄 실행", "#이전-방식"},
			"other":  {"Hermes Agent, 그 밖의 호스트", "아직 시험하지 않았습니다."},
		},
		"en": {
			"claude": {"Remote MCP or legacy automatic setup", "Command to run in PowerShell on this computer", "run <code>/knowslink-session on</code> in the session that should receive messages.", "Legacy method (support ending) guide (in Korean)"},
			"codex":  {"Remote MCP or legacy automatic setup · No arrival notice", "(for example <code>approval_policy = &#34;on-request&#34;</code>) and connect the session.", "Codex shows no arrival notice"},
			"orca":   {"Local MCP · Manual install", "<code>orca install</code>", "run the <code>orca bot tools add</code> line", "Legacy method (support ending) guide (in Korean)"},
			"other":  {"Hermes Agent and other hosts", "it has not been tested yet."},
		},
	}
	for lang, pages := range map[string]*template.Template{"ko": memberPages, "en": memberPagesEN} {
		for _, use := range []string{"web", "grok", "dots", "claude", "codex", "orca", "other"} {
			for _, start := range []string{"first", "continue"} {
				v := humanPageFixture()
				v["Use"], v["Start"] = use, start
				var b bytes.Buffer
				if err := pages.ExecuteTemplate(&b, "human-agents", v); err != nil {
					t.Fatal(lang, use, err)
				}
				body := html.UnescapeString(b.String())
				has := strings.Contains(body, command)
				if (use == "claude" || use == "codex") != has {
					t.Fatalf("%s %s: command shown=%v", lang, use, has)
				}
				if has && !strings.Contains(body, command+use+" -Lang "+lang+"</textarea>") {
					t.Fatalf("%s %s: command must carry app and page language", lang, use)
				}
				if has && !strings.Contains(body, `id="setup-command" class="share" readonly rows="4"`) {
					t.Fatalf("%s %s: setup command box must show all 4 lines at 320px", lang, use)
				}
				texts := want[lang][use]
				if start == "continue" && has {
					texts = []string{map[string]string{"ko": "같은 명령을 실행하면 기존 설치를 갱신합니다. 에이전트·키·친구는 그대로입니다.", "en": "Running the same command updates your existing install. Your agent, key, and friends stay the same."}[lang]}
				}
				for _, text := range texts {
					if !strings.Contains(b.String(), text) && !strings.Contains(body, text) {
						t.Fatalf("%s %s: missing %q", lang, use, text)
					}
				}
				if lang == "en" && strings.Contains(body, "<h3>") && hangul.MatchString(body[strings.Index(body, `id="use-guide"`):strings.Index(body, "</section>")]) {
					t.Fatalf("%s %s: untranslated guide text", lang, use)
				}
			}
		}
	}
}
