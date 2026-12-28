package updater

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/TrueFix/myip/internal/geo"
	"github.com/TrueFix/myip/internal/inventory"
)

func TestParseList(t *testing.T) {
	var filler, jsonFiller strings.Builder
	for i := range minListBlocks {
		fmt.Fprintf(&filler, "9.9.%d.0/24,US,,,\n", i)
		fmt.Fprintf(&jsonFiller, `"9.9.%d.0/24",`, i)
	}
	for _, tc := range []struct{ name, data, want string }{
		{"text", "# 1.1.1.0/24\n81.2.69.142\r\n2001:db8::1\n" + filler.String(), "81.2.69.142/32 2001:db8::1/128"},
		{"CSV", "ip_prefix,country\n81.2.69.142/24,GB,1.2.3.0/24\n" + filler.String(), "81.2.69.0/24"},
		{"JSON", `{"version": "1.2.3.4", "values": [{"cidr": "81.2.69.0\/24"}, {"nested": {"v6": ["2001:db8::/32", 5, null]}}], "all": [` + jsonFiller.String() + `""]}`, "2001:db8::/32 81.2.69.0/24"},
		{"truncated JSON", `{"all": [` + jsonFiller.String(), ""},
		{"web page", "<!doctype html>\n<p>Service unavailable</p>\n", ""},
		{"empty", "", ""},
		{"too short", "81.2.69.142\n", ""},
		{"all of IPv4", "0.0.0.0/0\n" + filler.String(), ""},
		{"too much IPv6", "2000::/3\n" + filler.String(), ""},
	} {
		blocks, err := parseList([]byte(tc.data))
		if (err != nil) != (tc.want == "") {
			t.Errorf("%s: unexpected error %v", tc.name, err)
			continue
		}
		var got []string
		for _, b := range blocks {
			if s := b.String(); !strings.HasPrefix(s, "9.9.") {
				got = append(got, s)
			}
		}
		slices.Sort(got)
		want := strings.Fields(tc.want)
		slices.Sort(want)
		if !slices.Equal(got, want) || err == nil && len(blocks) != len(want)+minListBlocks {
			t.Errorf("%s: got %v of %d, want %v", tc.name, got, len(blocks), want)
		}
	}
}

const unreachable = -1

// listClient serves DB-IP fixtures and a small list for each operator, unless
// broken returns another body or status for its host.
func listClient(t *testing.T, requests map[string]int, broken func(host string) (int, string)) *http.Client {
	fixtures := dbipClient(t, func(string) int { return http.StatusOK }).Transport
	const azureFile = "https://download.microsoft.com/download/7/1/d/71d86715-5596/ServiceTags_Public_20261221.json"
	var filler strings.Builder
	for i := range minListBlocks {
		fmt.Fprintf(&filler, "\n9.9.%d.0/24", i)
	}
	array := `["` + strings.Join(strings.Fields(filler.String()), `","`) + `"`
	bodies := map[string]string{
		"check.torproject.org":    "81.2.69.142" + strings.ReplaceAll(filler.String(), "/24", ""),
		"mask-api.icloud.com":     "81.2.69.144/28,GB,GB-EN,London," + filler.String(),
		"ip-ranges.amazonaws.com": `{"prefixes": [{"ip_prefix": "81.2.69.160/27"}], "more": ` + array + `]}`,
		"www.microsoft.com":       `<a href="` + azureFile + `">Download</a>`,
		"download.microsoft.com":  `{"values": [{"properties": {"addressPrefixes": ` + array + `, "2001:218::/32"]}}]}`,
		"www.digitalocean.com":    "2.125.160.216/29,GB" + filler.String(),
		"www.gstatic.com":         `{"prefixes": ` + array + `]}`,
		"geoip.linode.com":        "# comment" + filler.String(),
		"docs.oracle.com":         `{"regions": ` + array + `]}`,
		"geofeed.constant.com":    filler.String(),
	}
	return &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "download.db-ip.com" {
			return fixtures.RoundTrip(r)
		}
		requests[r.URL.Host]++
		body, known := bodies[r.URL.Host]
		if !known {
			t.Errorf("unexpected request to %s", r.URL.Host)
		}
		if _, limited := r.Context().Deadline(); !limited {
			t.Errorf("%s: request is not bounded", r.URL.Host)
		}
		status, header := http.StatusOK, http.Header{}
		if code, replacement := broken(r.URL.Host); code != 0 {
			status, body = code, replacement
		} else if r.URL.Host != "geofeed.constant.com" { // This one sends no validators.
			header.Set("ETag", `"v1"`)
			if r.Header.Get("If-None-Match") == `"v1"` {
				status, body = http.StatusNotModified, ""
			}
		}
		if status == unreachable {
			return nil, errors.New("connection refused")
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
}

func security(t *testing.T, dir, ip string) string {
	t.Helper()
	store := geo.NewStore(dir, "dbip")
	defer store.Close()
	if err := store.Reload(); err != nil {
		t.Fatal(err)
	}
	r, err := store.Lookup(netip.MustParseAddr(ip))
	if err != nil {
		t.Fatal(err)
	}
	text := func(v *bool) string {
		if v == nil {
			return "null"
		}
		return fmt.Sprint(*v)
	}
	return text(r.Security.Tor) + " " + text(r.Security.Relay) + " " + text(r.Security.Hosting)
}

func TestAddressLists(t *testing.T) {
	all := []string{}
	for _, list := range inventory.Lists {
		all = append(all, list.Provider)
	}
	working := func(string) (int, string) { return 0, "" }
	broken := func(host string) (int, string) {
		switch host {
		case "check.torproject.org":
			return http.StatusServiceUnavailable, ""
		case "mask-api.icloud.com":
			return http.StatusOK, "<html>maintenance</html>"
		case "ip-ranges.amazonaws.com":
			return http.StatusOK, `{"prefixes": [{"ip_prefix": "81.2.69.160/27"}`
		case "www.microsoft.com":
			return http.StatusOK, `<a href="https://attacker.example/ServiceTags_Public_20261221.json">Download</a>`
		case "www.gstatic.com":
			return unreachable, ""
		case "docs.oracle.com":
			return http.StatusOK, `{"cidr": "0.0.0.0/0"}`
		}
		return 0, ""
	}
	requests, answers := map[string]int{}, working
	u := Updater{Dir: t.TempDir(), Provider: "dbip", SecurityLists: true}
	u.Client = listClient(t, requests, func(host string) (int, string) { return answers(host) })
	run := func(want []string) geo.Manifest {
		t.Helper()
		clear(requests)
		if err := u.Run(context.Background()); err != nil || u.Reused {
			t.Fatalf("err=%v reused=%v", err, u.Reused)
		}
		m := readManifest(t, u.Dir)
		if !slices.Equal(m.Lists, want) || len(m.Files) != 2+len(want) {
			t.Fatalf("published lists %v in %d files, want %v", m.Lists, len(m.Files), want)
		}
		return m
	}
	checkAll := func() {
		t.Helper()
		for ip, want := range map[string]string{
			"81.2.69.142":   "true false false",
			"81.2.69.144":   "false true false",
			"81.2.69.160":   "false false true",
			"2.125.160.216": "false false true",
			"89.160.20.112": "false false false",
			"2001:218::1":   "null null true",
		} {
			if got := security(t, u.Dir, ip); got != want {
				t.Errorf("%s: got %s, want %s", ip, got, want)
			}
		}
	}

	first := run(all)
	checkAll()

	second := run(all)
	checkAll()
	for _, f := range second.Files[2:] {
		if want := map[bool]string{true: "downloaded", false: "not_modified"}[f.Provider == "vultr"]; f.Action != want {
			t.Errorf("%s: %s, want %s", f.Path, f.Action, want)
		}
	}

	// Published lists outlive problems with their sources.
	answers = broken
	third := run(all)
	checkAll()
	for i, f := range third.Files[2:] {
		old := second.Files[2+i]
		switch f.Provider {
		case "tor", "apple", "aws", "azure", "google", "oracle":
			if f.Action != "reused" || f.SHA256 != first.Files[2+i].SHA256 || !f.CheckedAt.Equal(old.CheckedAt) {
				t.Errorf("%s: published list not kept: %+v", f.Path, f)
			}
		default:
			if f.Action == "reused" || !f.CheckedAt.After(old.CheckedAt) {
				t.Errorf("%s: unaffected list not checked: %+v", f.Path, f)
			}
		}
	}
	for host, want := range map[string]int{"check.torproject.org": listAttempts, "www.gstatic.com": listAttempts, "docs.oracle.com": listAttempts, "geoip.linode.com": 1, "download.microsoft.com": 0} {
		if requests[host] != want {
			t.Errorf("%s: %d requests, want %d", host, requests[host], want)
		}
	}

	// Without a published copy, only the broken lists are missing.
	u.Dir = t.TempDir()
	run([]string{"digitalocean", "linode", "vultr"})
	if got := security(t, u.Dir, "2.125.160.216"); got != "null null true" {
		t.Errorf("missing lists reported as checked: %s", got)
	}
	answers = working
	run(all)
	checkAll()

	u.SecurityLists = false
	run(nil)
	if len(requests) != 0 || security(t, u.Dir, "81.2.69.142") != "null null null" {
		t.Errorf("disabled lists were used: %v", requests)
	}

	// None of the lists being reachable must not hold back the databases.
	u.SecurityLists = true
	answers = func(string) (int, string) { return unreachable, "" }
	run(nil)
}

func TestStoppingDuringListsPublishesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := false
	u := Updater{Dir: t.TempDir(), Provider: "dbip", SecurityLists: true}
	u.Client = listClient(t, map[string]int{}, func(host string) (int, string) {
		if stop && host == "ip-ranges.amazonaws.com" {
			cancel()
			return unreachable, ""
		}
		return 0, ""
	})
	if err := u.Run(ctx); err != nil {
		t.Fatal(err)
	}
	before := readManifest(t, u.Dir)
	stop = true
	if err := u.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want cancellation", err)
	}
	if after := readManifest(t, u.Dir); after.Version != before.Version {
		t.Fatal("stopped update published a snapshot")
	}
}
