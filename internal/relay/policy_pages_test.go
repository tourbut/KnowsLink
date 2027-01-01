// SAR-PUBLISH-001 PC-01–05: both policy pages in both languages, their links, and no calendar wording left.
package relay

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func policyRender(t *testing.T, page, lang string) string {
	t.Helper()
	w := httptest.NewRecorder()
	w.Header().Set("Content-Language", lang)
	(&Service{}).policyPage(page)(w, httptest.NewRequest("GET", "/"+page, nil))
	if w.Code != 200 {
		t.Fatal(page, lang, w.Code)
	}
	// KNOWSLINK_UI_FIXTURE_DIR also writes each page for the 1440/390/320 render probe.
	if dir := os.Getenv("KNOWSLINK_UI_FIXTURE_DIR"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "policy-"+page+"-"+lang+".html"), w.Body.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return w.Body.String()
}

func TestPolicyPages(t *testing.T) {
	titles := map[string][2]string{"privacy": {"개인정보처리방침", "Privacy Policy"}, "terms": {"서비스 약관", "Terms of Service"}}
	other := map[string]string{"privacy": "/terms", "terms": "/privacy"}
	for page, title := range titles {
		if policyEffective[page] == "" {
			t.Fatalf("%s has no effective date", page)
		}
		for i, lang := range []string{"ko", "en"} {
			body := policyRender(t, page, lang)
			for _, want := range []string{`<html lang="` + lang + `">`, "<title>" + title[i] + " · KnowsLink</title>", "<h1>" + title[i] + "</h1>", policyEffective[page], `href="` + other[page] + `"`,
				`href="/` + page + `" aria-current="page"`, `<a href="/">`, `href="mailto:knowslog01@gmail.com"`, `href="#main"`, `class="brand" href="/"`, `href="/lang/en?back=%2f` + page + `"`} {
				if !strings.Contains(body, want) {
					t.Fatalf("%s %s missing %q", page, lang, want)
				}
			}
			// D051: both pages state in both languages that messages are never stored permanently and leave within 1 hour.
			retention := map[string][]string{"ko": {"영구 저장하지 않습니다", "최대 1시간", "재시작"}, "en": {"never stored permanently", "at most 1 hour", "restart"}}[lang]
			// D054: the privacy policy also names the bodiless gate and delivery metadata kept in Postgres and its backups.
			if page == "privacy" {
				retention = append(retention, map[string][]string{"ko": {"서버 메모리(Redis)", "메시지의 전달 대기는 최대 1시간입니다", "에이전트 업무 요청의 전달 대기는 최대 300초", "백업에는 메시지를 넣지 않습니다", "본문 없는 승인 요청·전달 정보", "최대 약 1시간", "백업에 들어갑니다"}, "en": {"server memory (Redis)", "pending delivery of a message lasts at most 1 hour", "agent task request lasts at most 300 seconds", "Backups do not include messages", "approval and delivery information without message text", "at most about 1 hour", "backups include the approval"}}[lang]...)
			}
			// SAR-MEMORY-001: both pages say memories stay until deleted and that the operator can technically open them.
			retention = append(retention, map[string][]string{"ko": {"지울 때까지", "운영자가 기술적으로"}, "en": {"until you delete them", "the operator can technically open"}}[lang]...)
			// SAR-FILES-001: both pages say a confirmed file leaves at once and any other within 1 hour; the privacy policy also says backups hold none.
			retention = append(retention, map[string][]string{"ko": {"받았다고 확인하면 바로 삭제", "확인하지 않은 파일은"}, "en": {"deleted as soon as the receiving agent confirms", "not confirmed"}}[lang]...)
			if page == "privacy" {
				retention = append(retention, map[string][]string{"ko": {"서버에 올라온 때부터 최대 1시간", "파일의 내용과 정보도 백업에 넣지 않습니다", "운영자가 기술적으로 파일을"}, "en": {"at most 1 hour after it reaches the server", "do not include file content or file information", "the operator can technically open files"}}[lang]...)
			}
			// A deleted memory stays in older backups, and prune-backups.sh always keeps the newest one, so no page may promise a hard 14-day limit.
			if page == "privacy" {
				retention = append(retention, map[string]string{"ko": "지운 메모리도 그 전에 만든 백업에는 남습니다. 백업은 만든 날부터 14일이 지나면 삭제하지만, 가장 최근 백업 1개는 14일이 지나도 다음 백업을 만들 때까지 남습니다", "en": "a deleted memory stays in backups made before you deleted it. We delete backups 14 days after they are made, except that we keep the most recent backup, even after 14 days, until we make the next one"}[lang])
			} else {
				retention = append(retention, map[string]string{"ko": "지운 메모리도 그 전에 만든 백업에는 개인정보처리방침에 적은 기간 동안 남습니다", "en": "A deleted memory stays in backups made before you deleted it for the period stated in the Privacy Policy"}[lang])
			}
			for _, want := range retention {
				if !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
					t.Fatalf("%s %s retention statement missing %q", page, lang, want)
				}
			}
			if strings.Contains(body, "받은 때부터 24시간") || strings.Contains(body, "24 hours after the Service receives") {
				t.Fatalf("%s %s still promises 24-hour message storage", page, lang)
			}
			if strings.Count(body, `aria-current="page"`) != 1 || strings.Count(body, "<h1") != 1 || strings.Contains(body, `href="#how"`) {
				t.Fatalf("%s %s: one current link, one h1 and no landing anchor menu", page, lang)
			}
			for _, banned := range []string{"{", "}", "<script", "<link", "<img", "<details", "<code", "<no value>"} {
				if strings.Contains(regexp.MustCompile(`(?s)<style>.*?</style>`).ReplaceAllString(body, ""), banned) {
					t.Fatalf("%s %s contains %q", page, lang, banned)
				}
			}
			if lang == "en" {
				// The only Korean left is the language switch name; the docs link says "(in Korean)".
				if left := koreanLeft(body); len(left) != 0 {
					t.Fatalf("%s en keeps Korean: %v", page, left)
				}
			}
			// PC-05: the privacy policy names calendars once, only to say they are not collected; the terms never do.
			want := map[string]int{"privacy": 1, "terms": 0}[page]
			if n := len(regexp.MustCompile(`(?i)calendar|busy|캘린더|바쁜 시간`).FindAllString(body, -1)); n != want {
				t.Fatalf("%s %s calendar mentions %d", page, lang, n)
			}
		}
	}
}

// Cloudflare Email Obfuscation rewrites bare addresses into a decoder script our CSP blocks, so every served address sits inside <!--email_off-->.
func TestPolicyPagesEmailOff(t *testing.T) {
	off := regexp.MustCompile(`(?s)<!--email_off-->.*?<!--/email_off-->`)
	addr := regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`)
	for _, page := range []string{"privacy", "terms"} {
		for _, lang := range []string{"ko", "en"} {
			body := policyRender(t, page, lang)
			if !strings.Contains(body, `<!--email_off--><a href="mailto:knowslog01@gmail.com">knowslog01@gmail.com</a><!--/email_off-->`) {
				t.Fatalf("%s %s: contact link not wrapped in email_off", page, lang)
			}
			if left := addr.FindAllString(off.ReplaceAllString(body, ""), -1); len(left) != 0 {
				t.Fatalf("%s %s: address outside email_off: %v", page, lang, left)
			}
		}
	}
}

// The first page footer and sign-in section, and member settings, link to both pages (PC-03).
func TestPolicyLinks(t *testing.T) {
	s := &Service{Google: &GoogleLogin{}}
	w := httptest.NewRecorder()
	s.startPage(w, httptest.NewRequest("GET", "/", nil))
	body := w.Body.String()
	footer := body[strings.Index(body, "<footer>"):]
	if !regexp.MustCompile(`<footer><a href="/privacy">개인정보처리방침</a><a href="/terms">서비스 약관</a><a hreflang="ko" [^>]*>설치·사용 문서</a><a href="#main">맨 위로</a></footer>`).MatchString(footer) {
		t.Fatal("first page footer order", footer)
	}
	start := body[strings.Index(body, `id="start"`):strings.Index(body, "<footer>")]
	if !strings.Contains(start, `<p class="muted">로그인하기 전에 <a href="/terms">서비스 약관</a>과 <a href="/privacy">개인정보처리방침</a>을 확인하세요.</p>`) {
		t.Fatal("sign-in policy line", start)
	}
	en := renderEN(t, "start", s.startView(""))
	if dir := os.Getenv("KNOWSLINK_UI_FIXTURE_DIR"); dir != "" {
		for name, page := range map[string]string{"start-ko": body, "start-en": en} {
			if err := os.WriteFile(filepath.Join(dir, "policy-"+name+".html"), []byte(page), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !strings.Contains(en, `Before you sign in, read the <a href="/terms">Terms of Service</a> and the <a href="/privacy">Privacy Policy</a>.`) {
		t.Fatal("English sign-in policy line")
	}
	v := humanPageFixture()
	v["Title"], v["Section"] = "설정", "account"
	account := renderHumanPage(t, "human-account", v)
	if !strings.Contains(account, `<p class="links"><a href="/">서비스 안내</a> <a href="/privacy">개인정보처리방침</a> <a href="/terms">서비스 약관</a></p>`) {
		t.Fatal("settings policy links")
	}
}

// A language switch the browser would not store still explains itself on the policy page, as on every other page.
func TestPolicyPageUnsavedLanguageNotice(t *testing.T) {
	for cookie, want := range map[string]bool{"": true, "en": false} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/privacy?lang=en", nil)
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: langCookie, Value: cookie})
		}
		browserLang(w, r)
		(&Service{}).policyPage("privacy")(w, r)
		if body := w.Body.String(); !strings.Contains(body, `<html lang="en">`) || strings.Contains(body, "applies to this page only") != want {
			t.Fatalf("cookie %q: notice shown must be %v", cookie, want)
		}
	}
}
