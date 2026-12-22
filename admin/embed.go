// Package admin embeds the static operator console served under /admin/.
package admin

import (
	"embed"
	"net/http"
	"strconv"
)

//go:embed index.html app.js styles.css
var assets embed.FS

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

type asset struct {
	file        string
	contentType string
}

var files = map[string]asset{
	"/":           {file: "index.html", contentType: "text/html; charset=utf-8"},
	"/index.html": {file: "index.html", contentType: "text/html; charset=utf-8"},
	"/app.js":     {file: "app.js", contentType: "text/javascript; charset=utf-8"},
	"/styles.css": {file: "styles.css", contentType: "text/css; charset=utf-8"},
}

// Handler serves the console's static assets with a restrictive CSP. Paths
// are whitelisted so directory listings and traversal attempts are rejected.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		a, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		data, err := assets.ReadFile(a.file)
		if err != nil {
			http.Error(w, "asset unavailable", http.StatusInternalServerError)
			return
		}
		h.Set("Content-Type", a.contentType)
		h.Set("Content-Length", strconv.Itoa(len(data)))
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	})
}
