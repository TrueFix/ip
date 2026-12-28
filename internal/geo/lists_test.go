package geo

import (
	"encoding/json"
	"math/rand/v2"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func parseBlocks(t *testing.T, text string) []netip.Prefix {
	t.Helper()
	var blocks []netip.Prefix
	for _, field := range strings.Fields(text) {
		block, err := netip.ParsePrefix(field)
		if err != nil {
			t.Fatal(err)
		}
		blocks = append(blocks, block)
	}
	return blocks
}

func TestSecurityLists(t *testing.T) {
	s := fixtureStore(t)
	publish := func(version string, files map[string]string, lists ...string) error {
		t.Helper()
		dir := filepath.Join(s.dir, version)
		if err := os.MkdirAll(filepath.Join(dir, "lists"), 0755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"City.mmdb", "ASN.mmdb"} {
			b, err := os.ReadFile(filepath.Join(s.dir, "test-version", name))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), b, 0644); err != nil {
				t.Fatal(err)
			}
		}
		for name, text := range files {
			if err := os.WriteFile(filepath.Join(dir, "lists", name+".txt"), []byte(text), 0644); err != nil {
				t.Fatal(err)
			}
		}
		b, err := json.Marshal(Manifest{Version: version, Provider: "dbip", Lists: lists})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(s.dir, "current.json"), b, 0644); err != nil {
			t.Fatal(err)
		}
		return s.Reload()
	}
	yes, no := true, false
	if err := publish("with-lists", map[string]string{
		"tor":    "81.2.69.142/32\n",
		"aws":    "81.2.69.128/25\n2001:218::/33\n",
		"google": "89.160.20.0/24\n",
	}, "tor", "aws", "google"); err != nil {
		t.Fatal(err)
	}
	for ip, want := range map[string]Security{
		"81.2.69.142":       {Tor: &yes, Hosting: &yes},
		"81.2.69.160":       {Tor: &no, Hosting: &yes},
		"89.160.20.112":     {Tor: &no, Hosting: &yes},
		"2.125.160.216":     {Tor: &no, Hosting: &no},
		"2001:218::1":       {Hosting: &yes},
		"2001:218:8000::1":  {Hosting: &no},
		"2001:220::1":       {Hosting: &no},
		"2001:480:10::1234": {Hosting: &no},
	} {
		r, err := s.Lookup(netip.MustParseAddr(ip))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := json.Marshal(r.Security)
		expected, _ := json.Marshal(want)
		if string(got) != string(expected) {
			t.Errorf("%s: got %s, want %s", ip, got, expected)
		}
		if !r.Timings.ListsCalled || !strings.Contains(r.Timings.ServerTiming(), "lists;dur=") {
			t.Errorf("%s: list timing missing", ip)
		}
	}
	// An unusable list must not replace the working snapshot.
	for version, text := range map[string]string{"empty": "", "malformed": "81.2.69.142/32\n<html>\n", "bare-address": "81.2.69.142\n"} {
		if err := publish(version, map[string]string{"tor": text}, "tor"); err == nil || !strings.Contains(err.Error(), "tor address list") {
			t.Fatalf("%s list accepted: %v", version, err)
		}
	}
	if err := publish("missing", nil, "tor"); err == nil {
		t.Fatal("missing list accepted")
	}
	if r, err := s.Lookup(netip.MustParseAddr("81.2.69.142")); err != nil || r.Security.Tor == nil || !*r.Security.Tor {
		t.Fatalf("rejected snapshot replaced the working one: %+v %v", r.Security, err)
	}
	if err := publish("without-lists", nil); err != nil {
		t.Fatal(err)
	}
	if r, err := s.Lookup(netip.MustParseAddr("81.2.69.142")); err != nil || r.Security != (Security{}) || r.Timings.ListsCalled {
		t.Fatalf("withdrawn lists still used: %+v %v", r.Security, err)
	}
}

func TestListFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.txt")
	if err := WriteList(path, parseBlocks(t, "2001:db8:8000::/33 10.0.3.0/24 10.0.2.0/24 10.0.0.0/23 10.0.1.7/32 192.0.2.1/32 192.0.2.1/32 192.0.2.2/32 2001:db8::/33 ::/16")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "10.0.0.0/22\n192.0.2.1/32\n192.0.2.2/32\n::/16\n2001:db8::/32\n"; string(b) != want {
		t.Fatalf("got\n%swant\n%s", b, want)
	}
	if blocks, err := ReadList(path); err != nil || len(blocks) != 5 {
		t.Fatalf("got %v %v", blocks, err)
	}
}

func TestListedMatchesOriginalBlocks(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		// Few high bits vary, so that blocks often nest, repeat and touch.
		var original []netip.Prefix
		for range 1 + r.IntN(60) {
			if r.IntN(2) == 0 {
				original = append(original, netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 0, 0, byte(r.Uint32())}), 24+r.IntN(9)).Masked())
			} else {
				original = append(original, netip.PrefixFrom(netip.AddrFrom16([16]byte{0x20, 1, 0xd, 0xb8, 15: byte(r.Uint32())}), 120+r.IntN(9)).Masked())
			}
		}
		merged := mergeBlocks(slices.Clone(original))
		for i := range 256 {
			for _, ip := range []netip.Addr{
				netip.AddrFrom4([4]byte{10, 0, 0, byte(i)}), netip.AddrFrom4([4]byte{10, 0, 1, byte(i)}), netip.AddrFrom4([4]byte{9, 255, 255, byte(i)}),
				netip.AddrFrom16([16]byte{0x20, 1, 0xd, 0xb8, 15: byte(i)}), netip.AddrFrom16([16]byte{0x20, 1, 0xd, 0xb9, 15: byte(i)}),
			} {
				family := slices.ContainsFunc(original, func(b netip.Prefix) bool { return b.Addr().Is4() == ip.Is4() })
				want := slices.ContainsFunc(original, func(b netip.Prefix) bool { return b.Contains(ip) })
				if got := listed(merged, ip); (got != nil) != family || got != nil && *got != want {
					t.Fatalf("%s in %v: got %v, want %v (covered %v)", ip, original, got, want, family)
				}
			}
		}
	}
}
