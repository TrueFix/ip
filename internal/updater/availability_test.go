package updater

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TrueFix/myip/internal/audit"
	"github.com/TrueFix/myip/internal/geo"
	"github.com/TrueFix/myip/internal/inventory"
	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

// dbipClient serves fixtures, or a status other than 200 chosen by URL path.
func dbipClient(t *testing.T, status func(path string) int) *http.Client {
	t.Helper()
	return &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if code := status(r.URL.Path); code != http.StatusOK {
			return &http.Response{StatusCode: code, Header: http.Header{}, Body: http.NoBody}, nil
		}
		fixture := "GeoIP2-City-Test.mmdb"
		if strings.Contains(r.URL.Path, "asn") {
			fixture = "GeoLite2-ASN-Test.mmdb"
		}
		data, err := os.ReadFile(filepath.Join("..", "geo", "testdata", fixture))
		if err != nil {
			return nil, err
		}
		var body bytes.Buffer
		z := gzip.NewWriter(&body)
		if _, err := z.Write(data); err != nil {
			return nil, err
		}
		if err := z.Close(); err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(&body)}, nil
	})}
}

func readManifest(t *testing.T, dir string) geo.Manifest {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "current.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m geo.Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDBIPUsesPreviousMonthUntilPublication(t *testing.T) {
	now := time.Now().UTC()
	month := now.Format("2006-01")
	previous := time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
	available := false
	u := Updater{Dir: t.TempDir(), Provider: "dbip", Client: dbipClient(t, func(path string) int {
		if strings.Contains(path, previous) || available && strings.Contains(path, month) {
			return http.StatusOK
		}
		return http.StatusNotFound
	})}
	for _, want := range []string{previous, month} {
		if err := u.Run(context.Background()); err != nil {
			t.Fatal(err)
		}
		m := readManifest(t, u.Dir)
		for _, f := range m.Files {
			if !strings.Contains(f.SourceRef, want) {
				t.Fatalf("%s: got %s, want month %s", f.Edition, f.SourceRef, want)
			}
		}
		if got := dbipMonth(m.Files); got != want {
			t.Fatalf("recorded month %q, want %q", got, want)
		}
		available = true
	}
	// A release that disappears must not cause a downgrade to an older one.
	available = false
	before := readManifest(t, u.Dir)
	if err := u.Run(context.Background()); err == nil {
		t.Fatal("withdrawn release silently downgraded")
	}
	if readManifest(t, u.Dir).Version != before.Version {
		t.Fatal("failed update replaced the published snapshot")
	}
}

func TestDBIPOtherErrorsDoNotSelectAnOlderRelease(t *testing.T) {
	requests := 0
	u := Updater{Dir: t.TempDir(), Provider: "dbip", Client: dbipClient(t, func(string) int { requests++; return http.StatusServiceUnavailable })}
	if err := u.Run(context.Background()); err == nil || requests != 1 {
		t.Fatalf("err=%v requests=%d", err, requests)
	}
}

func TestSupplementaryOutageKeepsPublishedFiles(t *testing.T) {
	dir, stage := t.TempDir(), t.TempDir()
	current := geo.Manifest{Version: "maxmind-live", Provider: "maxmind", Hybrid: true, IPInfo: true}
	checked := time.Now().UTC().Add(-24 * time.Hour)
	for _, path := range []string{"dbip/City.mmdb", "dbip/ASN.mmdb", "IPinfo.mmdb"} {
		file := filepath.Join(dir, current.Version, path)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("published "+path), 0644); err != nil {
			t.Fatal(err)
		}
		hash, size, err := inventory.Digest(file)
		if err != nil {
			t.Fatal(err)
		}
		f := inventory.File{Provider: "dbip", Edition: "city", Path: path, SHA256: hash, Size: size, CheckedAt: checked}
		switch path {
		case "dbip/ASN.mmdb":
			f.Edition = "asn"
		case "IPinfo.mmdb":
			f.Provider, f.Edition = "ipinfo", "lite"
		}
		current.Files = append(current.Files, f)
	}
	if err := os.Mkdir(filepath.Join(stage, "dbip"), 0755); err != nil {
		t.Fatal(err)
	}
	u := Updater{Dir: dir, Client: dbipClient(t, func(string) int { return http.StatusServiceUnavailable }), tracking: newTracking(dir, stage, current)}
	if err := u.downloadFallback(context.Background(), filepath.Join(stage, "dbip"), "2026-11"); err != nil {
		t.Fatal(err)
	}
	info := filepath.Join(stage, "IPinfo.mmdb")
	// Simulate a transfer interrupted partway through.
	if err := os.WriteFile(info, []byte("partial"), 0644); err != nil {
		t.Fatal(err)
	}
	if !u.reuse(context.Background(), info, io.ErrUnexpectedEOF) {
		t.Fatal("published IPinfo file not kept")
	}
	for _, f := range current.Files {
		b, err := os.ReadFile(filepath.Join(stage, f.Path))
		if err != nil || string(b) != "published "+f.Path {
			t.Fatalf("%s: %q %v", f.Path, b, err)
		}
		if got := u.tracking.transfers[f.Path]; got.Action != "reused" || !got.CheckedAt.Equal(checked) {
			t.Fatalf("%s: outage hidden from monitoring: %+v", f.Path, got)
		}
	}
	// Corrupt published files and cancelled updates must still fail.
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if u.reuse(canceled, info, context.Canceled) {
		t.Fatal("cancelled update continued")
	}
	if err := os.WriteFile(filepath.Join(dir, current.Version, "IPinfo.mmdb"), []byte("corrupt"), 0644); err != nil {
		t.Fatal(err)
	}
	if u.reuse(context.Background(), info, io.ErrUnexpectedEOF) {
		t.Fatal("corrupt published file reused")
	}
}

func buildMMDB(t *testing.T, databaseType string, epoch int64, record mmdbtype.Map) []byte {
	t.Helper()
	tree, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: databaseType, BuildEpoch: epoch, Description: map[string]string{"en": "Synthetic fixture"}})
	if err != nil {
		t.Fatal(err)
	}
	_, network, err := net.ParseCIDR("81.2.69.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if err := tree.Insert(network, record); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := tree.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestMaxMindRunSurvivesSupplementaryFailures(t *testing.T) {
	city := mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("GB")}}
	asn := mmdbtype.Map{"autonomous_system_number": mmdbtype.Uint32(1)}
	lite := mmdbtype.Map{"asn": mmdbtype.String("AS1"), "as_name": mmdbtype.String("Test Network"), "as_domain": mmdbtype.String("network.example")}
	compress := func(data []byte) []byte {
		var b bytes.Buffer
		z := gzip.NewWriter(&b)
		_, _ = z.Write(data)
		_ = z.Close()
		return b.Bytes()
	}
	month := time.Now().UTC().Format("2006-01")
	for _, tc := range []struct {
		name, source string
		status       int
		epoch        int64
		garbage      bool
	}{
		{"DB-IP outage", "dbip", http.StatusServiceUnavailable, 200, false},
		{"DB-IP invalid database", "dbip", http.StatusOK, 200, true},
		{"DB-IP older build", "dbip", http.StatusOK, 50, false},
		{"IPinfo outage", "ipinfo", http.StatusServiceUnavailable, 200, false},
		{"IPinfo error page", "ipinfo", http.StatusOK, 200, true},
		{"IPinfo older build", "ipinfo", http.StatusOK, 50, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			editions := map[string][]byte{}
			publish := func(epoch int64) {
				for name, record := range map[string]mmdbtype.Map{"GeoLite2-City": city, "GeoLite2-ASN": asn} {
					editions[name] = buildMMDB(t, name, epoch, record)
				}
			}
			failing := false
			u := Updater{Dir: t.TempDir(), Provider: "maxmind", AccountID: "1", LicenseKey: "test", IPInfoToken: "test-token", Client: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				if response := serveMaxMind(r, func(edition string) []byte { return editions[edition] }); response != nil {
					return response, nil
				}
				source := "dbip"
				if r.URL.Host == "ipinfo.io" {
					source = "ipinfo"
				}
				if deadline, ok := r.Context().Deadline(); failing && (!ok || time.Until(deadline) > supplementaryTimeout) {
					t.Errorf("%s request is not bounded", source)
				}
				status, epoch, garbage := http.StatusOK, int64(100), false
				if failing && source == tc.source {
					status, epoch, garbage = tc.status, tc.epoch, tc.garbage
				}
				var data []byte
				switch {
				case garbage:
					data = []byte("<html>maintenance</html>")
				case source == "ipinfo":
					data = buildMMDB(t, "ipinfo_lite", epoch, lite)
				case strings.Contains(r.URL.Path, "asn"):
					data = buildMMDB(t, "DBIP-ASN-Lite", epoch, asn)
				default:
					data = buildMMDB(t, "DBIP-City-Lite", epoch, city)
				}
				if source == "dbip" {
					data = compress(data)
				}
				return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			})}}
			publish(100)
			if err := u.Run(context.Background()); err != nil || u.Reused {
				t.Fatalf("initial update: err=%v reused=%v", err, u.Reused)
			}
			before := readManifest(t, u.Dir)

			failing = true
			publish(200)
			if err := u.Run(context.Background()); err != nil || !u.Reused {
				t.Fatalf("update with failing %s: err=%v reused=%v", tc.source, err, u.Reused)
			}
			after := readManifest(t, u.Dir)
			if after.Version == before.Version || after.DBIPMonth != month {
				t.Fatalf("unexpected manifest: version=%s month=%q", after.Version, after.DBIPMonth)
			}
			for i, f := range after.Files {
				old := before.Files[i]
				if f.Provider == tc.source {
					if f.Action != "reused" || f.SHA256 != old.SHA256 || !f.CheckedAt.Equal(old.CheckedAt) {
						t.Errorf("%s: published file not kept: %+v", f.Path, f)
					}
				} else if f.Action == "reused" || !f.CheckedAt.After(old.CheckedAt) {
					t.Errorf("%s: unaffected source not checked: %+v", f.Path, f)
				}
				if f.Provider == "maxmind" && f.BuildEpoch != 200 {
					t.Errorf("%s: MaxMind update not published", f.Path)
				}
			}
			store := geo.NewStore(u.Dir, "maxmind")
			defer store.Close()
			if err := store.Reload(); err != nil {
				t.Fatal("published snapshot does not load", err)
			}

			failing = false
			if err := u.Run(context.Background()); err != nil || u.Reused {
				t.Fatalf("recovery: err=%v reused=%v", err, u.Reused)
			}
		})
	}
}

func TestLostAuditHistoryExplainsAndRecovers(t *testing.T) {
	u := Updater{Dir: t.TempDir(), Provider: "dbip", Client: dbipClient(t, func(string) int { return http.StatusOK })}
	if err := u.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(u.Dir, audit.Filename)); err != nil {
		t.Fatal(err)
	}
	if err := u.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "audit record is missing") {
		t.Fatalf("error does not explain the lost history: %v", err)
	}
	// The documented recovery moves both files aside.
	for _, name := range []string{audit.Filename, "current.json"} {
		if err := os.Rename(filepath.Join(u.Dir, name), filepath.Join(u.Dir, name+".old")); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := u.Run(context.Background()); err != nil {
			t.Fatal("documented recovery failed", err)
		}
	}
}
