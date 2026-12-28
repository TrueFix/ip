package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const maxmindCDN = "https://mm-prod-geoip-databases.a2649acb697e2c09b632799562c076f2.r2.cloudflarestorage.com"

// serveMaxMind imitates the update service, including its redirect to storage.
// It returns nil for requests to other providers.
func serveMaxMind(r *http.Request, database func(edition string) []byte) *http.Response {
	reply := func(status int, body []byte) *http.Response {
		return &http.Response{StatusCode: status, Header: http.Header{"Last-Modified": {"Tue, 03 Nov 2026 08:05:41 GMT"}}, Body: io.NopCloser(bytes.NewReader(body)), Request: r}
	}
	switch {
	case r.URL.Path == "/geoip/updates/metadata":
		edition := r.URL.Query().Get("edition_id")
		sum := md5.Sum(database(edition))
		return reply(200, fmt.Appendf(nil, `{"databases":[{"edition_id":%q,"date":"2026-11-03","md5":%q}]}`, edition, hex.EncodeToString(sum[:])))
	case strings.HasPrefix(r.URL.Path, "/geoip/databases/"):
		response := reply(302, nil)
		response.Header.Set("Location", maxmindCDN+"/"+strings.Split(r.URL.Path, "/")[3]+"?signature=cdn-only")
		return response
	case strings.HasPrefix(r.URL.String(), maxmindCDN):
		edition := strings.TrimPrefix(r.URL.Path, "/")
		data := database(edition)
		var b bytes.Buffer
		z := gzip.NewWriter(&b)
		archive := tar.NewWriter(z)
		_ = archive.WriteHeader(&tar.Header{Name: edition + "_20261103/" + edition + ".mmdb", Mode: 0644, Size: int64(len(data))})
		_, _ = archive.Write(data)
		_ = archive.Close()
		_ = z.Close()
		return reply(200, b.Bytes())
	}
	return nil
}

func TestMaxMindDownload(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // No geoipupdate program is needed.
	dir := t.TempDir()
	content, downloads := "first", 0
	u := Updater{AccountID: "123", LicenseKey: "test-token", Client: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		id, key, ok := r.BasicAuth()
		if r.URL.Host == "updates.maxmind.com" {
			if !ok || id != "123" || key != "test-token" {
				t.Error("missing credentials")
			}
		} else {
			downloads++
			if ok || r.Header.Get("Referer") != "" {
				t.Error("credentials or referrer sent to storage host")
			}
		}
		return serveMaxMind(r, func(edition string) []byte { return []byte(edition + content) }), nil
	})}}
	for _, step := range []struct {
		content string
		total   int
	}{{"first", 2}, {"first", 2}, {"second", 4}} {
		content = step.content
		if err := u.downloadMaxMind(context.Background(), dir); err != nil {
			t.Fatal(err)
		}
		if downloads != step.total {
			t.Errorf("%s: %d downloads, want %d", step.content, downloads, step.total)
		}
		for _, edition := range []string{"GeoLite2-City", "GeoLite2-ASN"} {
			if b, err := os.ReadFile(filepath.Join(dir, edition+".mmdb")); err != nil || string(b) != edition+content {
				t.Errorf("%s: got %q err=%v", edition, b, err)
			}
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Error("temporary downloads left behind")
	}
}

func TestMaxMindFailures(t *testing.T) {
	delay := maxmindRetryDelay
	maxmindRetryDelay = 0
	t.Cleanup(func() { maxmindRetryDelay = delay })
	for _, tc := range []struct {
		name, want string
		status     int
		attempts   int
	}{
		{"unauthorized", "rejected the credentials", 401, 1},
		{"forbidden", "no access", 403, 1},
		{"limited", "daily download limit", 429, 1},
		{"outage", "HTTP 503", 503, maxmindAttempts},
		{"network", "check the network", 0, maxmindAttempts},
		{"corrupt", "checksum", 200, maxmindAttempts},
		{"unsafe redirect", "check the network", 302, maxmindAttempts},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, attempts, served := t.TempDir(), 0, 0
			old := filepath.Join(dir, "GeoLite2-City.mmdb")
			if err := os.WriteFile(old, []byte("old"), 0644); err != nil {
				t.Fatal(err)
			}
			u := Updater{AccountID: "123", LicenseKey: "test-token", Client: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				metadata := strings.HasSuffix(r.URL.Path, "/metadata")
				if metadata {
					attempts++
				}
				if r.URL.Host == "attacker.example" {
					t.Fatal("followed unapproved redirect")
				}
				switch {
				case tc.status == 0:
					return nil, errors.New("dial test-token")
				case tc.status >= 400:
					return &http.Response{StatusCode: tc.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("test-token")), Request: r}, nil
				case tc.status == 302 && !metadata:
					return redirectResponse("https://attacker.example/db"), nil
				}
				return serveMaxMind(r, func(string) []byte { served++; return fmt.Append(nil, served) }), nil
			})}}
			err := u.downloadMaxMind(context.Background(), dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "test-token") {
				t.Errorf("unexpected error: %v", err)
			}
			if attempts != tc.attempts {
				t.Errorf("%d attempts, want %d", attempts, tc.attempts)
			}
			if b, _ := os.ReadFile(old); string(b) != "old" {
				t.Error("failed download replaced the database")
			}
		})
	}
}

func TestMaxMindConfiguration(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for name, u := range map[string]Updater{
		"are required": {AccountID: "123", LicenseKey: "bad\nkey"},
		"conflicting":  {ConfigFile: "GeoIP.conf", LicenseKey: "key"},
		"install it":   {ConfigFile: "GeoIP.conf"},
	} {
		if err := u.downloadMaxMind(context.Background(), t.TempDir()); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
