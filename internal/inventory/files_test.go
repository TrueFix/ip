package inventory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListSpecs(t *testing.T) {
	seen := map[string]bool{}
	for _, list := range Lists {
		if list.Path != "lists/"+list.Provider+".txt" || seen[list.Provider] {
			t.Errorf("unexpected or repeated list %+v", list)
		}
		if !strings.HasPrefix(ListURLs[list.Provider], "https://") {
			t.Errorf("no source for list %+v", list)
		}
		seen[list.Provider] = true
	}
	if len(ListURLs) != len(Lists) {
		t.Errorf("%d sources for %d lists", len(ListURLs), len(Lists))
	}
	specs := Specs("maxmind", true, true, "aws", "tor", "../outside", "")
	if len(specs) != 7 || specs[5] != Lists[0] || specs[6].Provider != "aws" {
		t.Fatalf("unexpected specs: %+v", specs)
	}
	if len(Specs("dbip", false, false)) != 2 {
		t.Fatal("lists required without being named")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "lists"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lists", "tor.txt"), []byte("192.0.2.1/32\n"), 0644); err != nil {
		t.Fatal(err)
	}
	f, err := Inspect(dir, Lists[0])
	if err != nil || f.Size != 13 || f.BuildEpoch != 0 || Verify(dir, []File{f}, Lists[:1]) != nil {
		t.Fatalf("text list not inventoried: %+v %v", f, err)
	}
}

func TestIntegrityAndPathValidation(t *testing.T) {
	dir := t.TempDir()
	specs := Specs("dbip", false, false)
	files := []File{}
	for _, s := range specs {
		source := "GeoIP2-City-Test.mmdb"
		if s.Edition == "asn" {
			source = "GeoLite2-ASN-Test.mmdb"
		}
		b, err := os.ReadFile(filepath.Join("..", "geo", "testdata", source))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, s.Path), b, 0644); err != nil {
			t.Fatal(err)
		}
		f, err := Inspect(dir, s)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	if err := Verify(dir, files, specs); err != nil {
		t.Fatal(err)
	}
	files[0].SHA256 = strings.Repeat("0", 64)
	if Verify(dir, files, specs) == nil {
		t.Fatal("checksum mismatch accepted")
	}
	files[0].Path = "../outside"
	if Verify(dir, files, specs) == nil {
		t.Fatal("outside path accepted")
	}
	if Verify(dir, files[:1], specs) == nil {
		t.Fatal("missing database accepted")
	}
}
