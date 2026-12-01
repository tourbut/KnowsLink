// SAR-WEB-NO-DOTS-002: no host guide shows the PowerShell install command; local install is one legacy-guide link, and
// the guide text matches D04 in Korean and English.
package relay

import (
	"bytes"
	"html"
	"html/template"
	"strings"
	"testing"
)

func TestAutosetupGuideOnlyForClaudeAndCodex(t *testing.T) {
	want := map[string]map[string][]string{
		"ko": {
			"claude": {"원격 MCP 또는 이전 방식 자동 설정", "#이전-방식", "이전 방식(지원 종료 예정) 문서"},
			"codex":  {"원격 MCP 또는 이전 방식 자동 설정 · 도착 알림 없음", "Codex 화면에는 도착 알림이 없습니다.", "#이전-방식"},
			"orca":   {"로컬 MCP · 수동 설치", "<code>orca install</code>", "<code>orca bot tools add</code> 한 줄 실행", "#이전-방식"},
			"other":  {"Hermes Agent, 그 밖의 호스트", "아직 시험하지 않았습니다."},
		},
		"en": {
			"claude": {"Remote MCP or legacy automatic setup", "Legacy method (support ending) guide (in Korean)"},
			"codex":  {"Remote MCP or legacy automatic setup · No arrival notice", "Codex shows no arrival notice"},
			"orca":   {"Local MCP · Manual install", "<code>orca install</code>", "run the <code>orca bot tools add</code> line", "Legacy method (support ending) guide (in Korean)"},
			"other":  {"Hermes Agent and other hosts", "it has not been tested yet."},
		},
	}
	for lang, pages := range map[string]*template.Template{"ko": memberPages, "en": memberPagesEN} {
		for _, use := range []string{"web", "grok", "claude", "codex", "orca", "other"} {
			for _, start := range []string{"first", "continue"} {
				v := humanPageFixture()
				v["Use"], v["Start"] = use, start
				var b bytes.Buffer
				if err := pages.ExecuteTemplate(&b, "human-agents", v); err != nil {
					t.Fatal(lang, use, err)
				}
				body := html.UnescapeString(b.String())
				if strings.Contains(body, "knowslink-setup.ps1") || strings.Contains(body, "PowerShell") {
					t.Fatalf("%s %s %s: legacy install command must not be shown", lang, use, start)
				}
				texts := want[lang][use]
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
