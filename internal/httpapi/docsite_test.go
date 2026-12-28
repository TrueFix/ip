package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDocsServesWebsiteToBrowsersAndJSONToClients(t *testing.T) {
	s := New(testConfig(t), fakeStore{ready: true})
	get := func(path, accept string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.RemoteAddr = "8.8.8.8:12345"
		if accept != "" {
			r.Header.Set("Accept", accept)
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	const browser = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"

	s.site = nil
	if w := get("/docs", browser); w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("missing website build must fall back to JSON: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	if w := get("/docs/assets/app.js", ""); w.Code != 404 {
		t.Fatalf("asset without website build: %d", w.Code)
	}

	s.site = fstest.MapFS{
		"index.html":          {Data: []byte(`<html data-origin="https://ip.example.com">curl https://ip.example.com/8.8.8.8`)},
		"404.html":            {Data: []byte("no such page")},
		"pages/security.html": {Data: []byte("nine lists")},
		".gitkeep":            {},
		"favicon.svg":         {Data: []byte("<svg/>")},
		"assets/app.js":       {Data: []byte("1")},
		"assets/a.css":        {Data: []byte("a{}")},
		"assets/f.woff2":      {Data: []byte("f")},
		"assets/data.txt":     {Data: []byte("x")},
	}
	for _, tc := range []struct {
		path, accept string
		status       int
		contentType  string
	}{
		{"/docs", browser, 200, "text/html"},
		{"/docs", "", 200, "application/json"},
		{"/docs", "*/*", 200, "application/json"},
		{"/docs", "application/json", 200, "application/json"},
		{"/docs/", browser, 308, ""},
		{"/docs/security", browser, 200, "text/html"},
		{"/docs/security", "*/*", 200, "text/html"},
		{"/docs/security/", browser, 308, ""},
		{"/docs/missing", browser, 404, "text/html"},
		{"/docs/missing", "*/*", 404, "application/json"},
		{"/docs/index", browser, 404, "text/html"},
		{"/docs/pages/security", browser, 404, "text/html"},
		{"/docs/pages/security.html", "*/*", 404, "application/json"},
		{"/docs/%2e%2e/index", "*/*", 404, "application/json"},
		{"/docs/assets/app.js", "*/*", 200, "text/javascript"},
		{"/docs/assets/a.css", "text/css", 200, "text/css"},
		{"/docs/assets/f.woff2", "*/*", 200, "font/woff2"},
		{"/docs/favicon.svg", "image/*", 200, "image/svg+xml"},
		{"/docs/index.html", browser, 404, "text/html"},
		{"/docs/.gitkeep", "*/*", 404, "application/json"},
		{"/docs/assets/data.txt", "*/*", 404, "application/json"},
		{"/docs/assets/missing.js", "*/*", 404, "application/json"},
		{"/docs/assets/%2e%2e/%2e%2e/secret.js", "*/*", 404, "application/json"},
	} {
		w := get(tc.path, tc.accept)
		if w.Code != tc.status || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.contentType) {
			t.Errorf("%s (%q): got %d %s", tc.path, tc.accept, w.Code, w.Header().Get("Content-Type"))
		}
	}
	for _, path := range []string{"/docs", "/docs/security", "/docs/missing"} {
		if w := get(path, browser); w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("unsafe headers on %s: %v", path, w.Header())
		}
	}
	for _, path := range []string{"/docs", "/docs/missing"} {
		if w := get(path, browser); w.Header().Get("Vary") != "Accept" {
			t.Errorf("%s does not say that it depends on Accept: %v", path, w.Header())
		}
	}
	if w := get("/docs", browser); w.Body.String() != `<html data-origin="http://example.com">curl http://example.com/8.8.8.8` {
		t.Errorf("page does not use the address of this server: %s", w.Body.String())
	}
	for path, target := range map[string]string{
		"/docs/":                     "/docs",
		"/docs/security/?ip=1.1.1.1": "/docs/security?ip=1.1.1.1",
		"/docs//attacker.example/":   "/docs/attacker.example/",
	} {
		if got := get(path, browser).Header().Get("Location"); got != target {
			t.Errorf("%s redirects to %q, want %q", path, got, target)
		}
	}
	if w := get("/docs/assets/app.js", "*/*"); !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatal("hashed asset not cacheable")
	}
	if got := route("/docs/assets/app.js"); got != "/docs" {
		t.Fatalf("unbounded metric route %q", got)
	}
}

func TestDocsNameEverySecurityList(t *testing.T) {
	w := request(New(testConfig(t), fakeStore{ready: true}).Handler(), "/docs")
	var docs struct {
		SecurityLists map[string][]string `json:"security_lists"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &docs); err != nil {
		t.Fatal(err)
	}
	lists := docs.SecurityLists
	if len(lists) != 3 || len(lists["tor"]) != 1 || len(lists["relay"]) != 1 || len(lists["hosting"]) != 7 {
		t.Fatalf("unexpected lists: %v", lists)
	}
	for flag, urls := range lists {
		for _, url := range urls {
			if !strings.HasPrefix(url, "https://") {
				t.Errorf("%s has no link to its source: %q", flag, url)
			}
		}
	}
}

func TestDisabledDocs(t *testing.T) {
	c := testConfig(t)
	c.DocsDisabled = true
	s := New(c, fakeStore{ready: true})
	s.site = fstest.MapFS{"index.html": {Data: []byte("page")}, "404.html": {Data: []byte("page")}, "pages/security.html": {Data: []byte("page")}, "favicon.svg": {Data: []byte("<svg/>")}}
	for _, path := range []string{"/docs", "/docs/", "/docs/security", "/docs/security/", "/docs/missing", "/docs/favicon.svg"} {
		for _, accept := range []string{"text/html", "*/*"} {
			r := httptest.NewRequest("GET", path, nil)
			r.RemoteAddr = "8.8.8.8:12345"
			r.Header.Set("Accept", accept)
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if w.Code != 404 {
				t.Errorf("%s (%s): got %d, want 404", path, accept, w.Code)
			}
		}
	}
	w := request(s.Handler(), "/8.8.8.8")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"readme": null`) || w.Header().Get("Link") == "" {
		t.Fatalf("lookup links to disabled docs or lost attribution: %d %s", w.Code, w.Body.String())
	}
}
