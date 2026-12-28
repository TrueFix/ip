package httpapi

import (
	"cmp"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/TrueFix/myip/internal/geo"
)

type fakeStore struct {
	ready bool
	err   error
}

type timedStore struct{ fakeStore }

func (t timedStore) Lookup(ip netip.Addr) (geo.Response, error) {
	r, err := t.fakeStore.Lookup(ip)
	r.Timings = geo.LookupTimings{Total: 10 * time.Microsecond, MaxMind: 2 * time.Microsecond, DBIP: 3 * time.Microsecond, IPInfo: time.Microsecond, MaxMindCalled: true, DBIPCalled: true, IPInfoCalled: true, Lists: time.Microsecond, ListsCalled: true}
	r.IPInfoUsed, r.TimezoneFromMap = true, true
	return r, err
}

func TestServerTimingAndIPInfoAttribution(t *testing.T) {
	c := testConfig(t)
	c.Provider = "maxmind"
	c.CORSOrigin = "*"
	s := New(c, timedStore{fakeStore{ready: true}})
	w := request(s.Handler(), "/1.1.1.1")
	for _, source := range []string{"lookup", "maxmind", "dbip", "ipinfo", "lists"} {
		if !strings.Contains(w.Header().Get("Server-Timing"), source+";dur=") {
			t.Fatal("missing stage timing")
		}
	}
	if !strings.Contains(w.Header().Get("Link"), "https://ipinfo.io/") || !strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), "Server-Timing") {
		t.Fatal("missing IPinfo attribution or exposed timing header")
	}
	if !strings.Contains(w.Header().Get("Link"), "https://www.openstreetmap.org/copyright") {
		t.Fatal("missing timezone map attribution")
	}
	metrics := request(s.MetricsHandler(), "/metrics").Body.String()
	for _, metric := range []string{`lookup_duration_seconds_count{source="ipinfo"} 1`, `lookup_duration_seconds_count{source="lists"} 1`} {
		if !strings.Contains(metrics, "myip_geoip_"+metric) {
			t.Fatal("missing source timing metric")
		}
	}
	if !strings.Contains(metrics, `myip_database_checked_timestamp_seconds{edition="hosting",provider="aws"} 0`) {
		t.Fatal("missing address list metric")
	}
}

func (f fakeStore) Ready() bool { return f.ready }
func (f fakeStore) Lookup(ip netip.Addr) (geo.Response, error) {
	image := "/flags/in.svg"
	return geo.Response{IP: ip.String(), Success: true, Flag: geo.Flag{Image: &image}}, f.err
}
func testConfig(t *testing.T) Config {
	t.Helper()
	return Config{Provider: "dbip", ProxyHeader: "X-Forwarded-For", DataDir: t.TempDir()}
}
func request(h http.Handler, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	r.RemoteAddr = "8.8.8.8:12345"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

type namedStore struct{ fakeStore }

func (namedStore) Lookup(ip netip.Addr) (geo.Response, error) {
	org := "AT&T <Services>"
	return geo.Response{IP: ip.String(), Success: true, Connection: geo.Connection{Org: &org}}, nil
}

func TestJSONIsReadableWithoutFormatting(t *testing.T) {
	s := New(testConfig(t), namedStore{fakeStore{ready: true}})
	for path, want := range map[string]string{
		"/8.8.8.8":  "{\n    \"ip\": \"8.8.8.8\",\n    \"success\": true,\n",
		"/healthz":  "{\n    \"success\": true\n}\n",
		"/10.0.0.1": "{\n    \"success\": false,\n    \"code\": \"reserved_ip\",\n    \"message\": \"Reserved or non-public IP address\"\n}\n",
		"/docs":     "{\n    \"build\": {\n        ",
	} {
		if body := request(s.Handler(), path).Body.String(); !strings.HasPrefix(body, want) {
			t.Errorf("%s: unexpected formatting:\n%s", path, body)
		}
	}
	if body := request(s.Handler(), "/8.8.8.8").Body.String(); !strings.Contains(body, "\n        \"org\": \"AT&T <Services>\"") {
		t.Errorf("nested value not readable:\n%s", body)
	}
	if body := request(s.MetricsHandler(), "/databases").Body.String(); !strings.HasPrefix(body, "{\n    \"") {
		t.Errorf("/databases: unexpected formatting:\n%s", body)
	}
}

func TestRequestsAreNotLimited(t *testing.T) {
	h := New(testConfig(t), fakeStore{ready: true}).Handler()
	for range 1000 {
		if w := request(h, "/8.8.8.8"); w.Code != http.StatusOK {
			t.Fatalf("repeated request rejected: %d %s", w.Code, w.Body.String())
		}
	}
}

func TestRoutes(t *testing.T) {
	s := New(testConfig(t), fakeStore{ready: true})
	h := s.Handler()
	for _, tc := range []struct {
		path string
		code int
	}{{"/", 200}, {"/1.1.1.1", 200}, {"/2606:4700:4700::1111", 200}, {"/healthz", 200}, {"/metrics", 404}, {"/docs", 200}, {"/flags/in.svg", 200}, {"/flags/zz.svg", 404}, {"/country-data.json", 200}, {"/invalid", 400}, {"/127.0.0.1", 400}, {"/a/b", 404}} {
		w := request(h, tc.path)
		if w.Code != tc.code {
			t.Errorf("%s: got %d want %d (%s)", tc.path, w.Code, tc.code, w.Body.String())
		}
	}
	w := request(h, "/")
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("personalized response cacheable")
	}
	if !strings.Contains(w.Header().Get("Link"), "https://db-ip.com/") {
		t.Fatal("missing attribution")
	}
	var payload map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["ip"] != "8.8.8.8" {
		t.Fatal(payload)
	}
	r := httptest.NewRequest("POST", "/1.1.1.1", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	w = request(s.MetricsHandler(), "/metrics")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "myip_http_requests_total") {
		t.Fatal("metrics missing")
	}
	if strings.Contains(w.Body.String(), "1.1.1.1") {
		t.Fatal("IP leaked to metrics")
	}
	private := request(s.MetricsHandler(), "/databases")
	if private.Code != 200 || !strings.Contains(private.Body.String(), "updater_status_available") {
		t.Fatal("private inventory endpoint missing")
	}
	public := request(h, "/databases")
	if public.Code != 404 {
		t.Fatalf("public inventory status = %d, want 404", public.Code)
	}
}
func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		method, path, host, forwarded string
		err                           error
		status                        int
		code                          string
	}{
		{path: "/nonsense", status: 400, code: "invalid_ip"},
		{path: "/10.0.0.1", status: 400, code: "reserved_ip"},
		{path: "/", forwarded: "nonsense", status: 400, code: "invalid_client_ip"},
		{path: "/", host: "bad/host", status: 400, code: "invalid_origin"},
		{path: "/a/b", status: 404, code: "not_found"},
		{path: "/flags/zz.svg", status: 404, code: "not_found"},
		{path: "/docs/missing.js", status: 404, code: "not_found"},
		{path: "/metrics", status: 404, code: "not_found"},
		{path: "/1.1.1.1", err: geo.ErrNotFound, status: 404, code: "ip_not_found"},
		{path: "/1.1.1.1", method: "DELETE", status: 405, code: "method_not_allowed"},
		{path: "/1.1.1.1", err: errors.New("private detail"), status: 500, code: "internal_error"},
		{path: "/1.1.1.1", err: geo.ErrUnavailable, status: 503, code: "unavailable"},
		{path: "/healthz", status: 503, code: "unavailable"},
	} {
		c := testConfig(t)
		c.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("8.8.8.8/32")}
		r := httptest.NewRequest(cmp.Or(tc.method, "GET"), tc.path, nil)
		r.RemoteAddr = "8.8.8.8:12345"
		r.Host = cmp.Or(tc.host, r.Host)
		if tc.forwarded != "" {
			r.Header.Set("X-Forwarded-For", tc.forwarded)
		}
		w := httptest.NewRecorder()
		New(c, fakeStore{err: tc.err}).Handler().ServeHTTP(w, r)
		var body struct {
			Success       *bool
			Code, Message string
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || body.Code != tc.code || body.Success == nil || *body.Success || body.Message == "" || strings.Contains(body.Message, "private") {
			t.Errorf("%s %s: got %d %s, want %d %s", tc.method, tc.path, w.Code, w.Body.String(), tc.status, tc.code)
		}
	}
}
func TestHybridAttribution(t *testing.T) {
	c := testConfig(t)
	c.Provider = "maxmind"
	s := New(c, fakeStore{ready: true})
	w := request(s.Handler(), "/1.1.1.1")
	link := w.Header().Get("Link")
	if !strings.Contains(link, "https://www.maxmind.com/") || !strings.Contains(link, "https://db-ip.com/") {
		t.Fatal("hybrid response missing provider attribution")
	}
	c.Provider = "dbip"
	s = New(c, fakeStore{ready: true})
	w = request(s.Handler(), "/1.1.1.1")
	if strings.Contains(w.Header().Get("Link"), "maxmind.com") {
		t.Fatal("DB-IP-only response credits unused provider")
	}
}
func TestProxiesAreNotTrustedByDefault(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "")
	c, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.TrustedProxies) != 0 {
		t.Fatal("trusted proxies enabled by default")
	}
}

func TestPublicMonitoringPathsAlwaysHidden(t *testing.T) {
	s := New(testConfig(t), fakeStore{ready: false})
	for _, path := range []string{"/metrics", "/databases"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			r := httptest.NewRequest(method, path, nil)
			r.RemoteAddr = "8.8.8.8:12345"
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if w.Code != http.StatusNotFound {
				t.Errorf("%s %s: status %d, want 404", method, path, w.Code)
			}
		}
	}
}
