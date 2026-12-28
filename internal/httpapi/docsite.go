package httpapi

import (
	"bytes"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"
)

// Set types explicitly: the container image has no system MIME database, and
// nosniff makes browsers reject scripts and styles with a wrong type.
var siteTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".svg":   "image/svg+xml",
	".woff2": "font/woff2",
}

// The pages are built with this address wherever they mean the server's own.
const exampleOrigin = "https://ip.example.com"

// Flag URLs follow the request origin, whose scheme can differ behind a proxy.
const sitePolicy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' http: https:; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

func wantsHTML(r *http.Request) bool {
	return strings.Contains(strings.Join(r.Header.Values("Accept"), ","), "text/html")
}

// servePage reports whether the website has the page.
func (s *Server) servePage(w http.ResponseWriter, status int, name, origin string) bool {
	if s.site == nil {
		return false
	}
	page, err := fs.ReadFile(s.site, name)
	if err != nil {
		return false
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", sitePolicy)
	w.WriteHeader(status)
	_, _ = w.Write(bytes.ReplaceAll(page, []byte(exampleOrigin), []byte(html.EscapeString(origin))))
	return true
}

// serveDocs gives browsers the documentation website and other clients JSON.
func (s *Server) serveDocs(w http.ResponseWriter, r *http.Request, origin string) {
	w.Header().Add("Vary", "Accept")
	if !wantsHTML(r) || !s.servePage(w, 200, "index.html", origin) {
		s.docs(w)
	}
}

// serveDocsPath serves the other pages of the website and its assets.
func (s *Server) serveDocsPath(w http.ResponseWriter, r *http.Request, origin string) {
	name := strings.TrimPrefix(r.URL.Path, "/docs/")
	if page := strings.TrimSuffix(name, "/"); page != name || page == "" {
		target := url.URL{Path: strings.TrimSuffix("/docs/"+page, "/"), RawQuery: r.URL.RawQuery}
		http.Redirect(w, r, target.String(), http.StatusPermanentRedirect)
		return
	}
	contentType, known := siteTypes[path.Ext(name)]
	if !known {
		if s.servePage(w, 200, "pages/"+name+".html", origin) {
			return
		}
		w.Header().Add("Vary", "Accept")
		if !wantsHTML(r) || !s.servePage(w, 404, "404.html", origin) {
			notFound(w)
		}
		return
	}
	if s.site == nil {
		notFound(w)
		return
	}
	b, err := fs.ReadFile(s.site, name)
	if err != nil {
		notFound(w)
		return
	}
	w.Header().Set("Content-Type", contentType)
	if strings.HasPrefix(name, "assets/") {
		// Built asset names contain a content hash.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	}
	w.WriteHeader(200)
	_, _ = w.Write(b)
}
