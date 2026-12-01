// The web app is served from the relay itself when WebUI is set: a browser opening a page path gets the app shell,
// which reads the same path through /web/api. The server-rendered pages stay behind it as the rollback path.
package relay

import (
	"io/fs"
	"log"
	"net/http"
	"strings"
)

// webUICSP lets the app load only its own built scripts and styles and call only this origin.
const webUICSP = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

// webUI answers browser page loads and the hashed build files from WebUI, and hands every other request to pages.
// Static files skip admission: they read no state, and one page load fetches several chunks that would otherwise
// spend the member's request budget.
func (s *Service) webUI(pages http.Handler) http.Handler {
	if s.WebUI == nil {
		return pages
	}
	index, err := fs.ReadFile(s.WebUI, "index.html")
	if err != nil {
		log.Printf("web ui disabled: %v", err)
		return pages
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := webAPIPath(r.URL.Path)
		asset := strings.HasPrefix(r.URL.Path, "/assets/")
		if (r.Method != "GET" && r.Method != "HEAD") || (!page && !asset) {
			pages.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", webUICSP)
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		if asset {
			name := strings.TrimPrefix(r.URL.Path, "/")
			if f, err := fs.Stat(s.WebUI, name); err != nil || f.IsDir() {
				h.Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
			h.Set("Cache-Control", "public, max-age=31536000, immutable") // file names carry the content hash
			http.ServeFileFS(w, r, s.WebUI, name)
			return
		}
		h.Set("Cache-Control", "no-cache")
		h.Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
}
