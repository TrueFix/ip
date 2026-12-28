package geo

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/TrueFix/myip/internal/assets"
)

func TestRegionCodeLookup(t *testing.T) {
	for _, tc := range []struct{ country, name, want string }{
		{"IN", "Madhya Pradesh", "MP"},
		{"in", "  madhya   pradesh  ", "MP"},
		{"IN", "Maharashtra", "MH"},
		{"BR", "Sao Paulo", "SP"},
		{"US", "California", "CA"},
		{"AU", "New South Wales", "NSW"},
		{"GB", "England", "ENG"},
		{"AT", "Salzburg", "5"},
		{"DE", "Bavaria", "BY"},
		{"CN", "beijing", "BJ"},
		{"PL", "Łódź Voivodeship", "10"},
		{"NG", "Kano State", "KN"},
		{"AL", "Tirana County", "11"},
		{"US", "California State", ""},
		// ISO has both a city and a surrounding region with this name.
		{"UZ", "Toshkent", ""},
		{"UZ", "Toshkent Region", ""},
		{"US", "Madhya Pradesh", ""},
		{"IN", "Unknown State", ""},
		{"", "Madhya Pradesh", ""},
	} {
		t.Run(tc.country+"/"+tc.name, func(t *testing.T) {
			got := regionCodeFor(tc.country, tc.name)
			if tc.want == "" {
				if got != nil {
					t.Fatalf("invented code %q", *got)
				}
				return
			}
			if got == nil || *got != tc.want {
				t.Fatalf("got %v, want %s", got, tc.want)
			}
		})
	}
}

func TestRegionAliasesMatchISO(t *testing.T) {
	read := func(name string, v any) {
		b, err := assets.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, v); err != nil {
			t.Fatal(err)
		}
	}
	var records []subdivision
	read("subdivisions.json", &records)
	codes, countries := map[string]bool{}, map[string]bool{}
	for _, r := range records {
		if len(r.Parent) == 2 {
			codes[r.Code], countries[r.Parent] = true, true
		}
	}
	iso := indexSubdivisions(records)
	var aliases regionAliases
	read("region-aliases.json", &aliases)
	seen := map[subdivisionKey]bool{}
	for country, names := range aliases.Names {
		for code, list := range names {
			if !codes[country+"-"+code] {
				t.Errorf("%s-%s is not a first-level ISO 3166-2 code", country, code)
			}
			for _, name := range list {
				key := subdivisionKey{country, normalizeRegionName(name)}
				if old := iso[key]; old != "" || seen[key] {
					t.Errorf("%s %q is redundant or conflicts with %q", country, name, old)
				}
				seen[key] = true
			}
		}
	}
	for country := range aliases.Suffixes {
		if !countries[country] {
			t.Errorf("suffix for %s, which has no subdivisions", country)
		}
	}
}

func TestSubdivisionAmbiguityAndAdministrativeLevel(t *testing.T) {
	index := indexSubdivisions([]subdivision{
		{Code: "XY-A", Name: "Duplicate", Parent: "XY"},
		{Code: "XY-B", Name: "duplicate", Parent: "XY"},
		{Code: "XY-A", Name: "Duplicate", Parent: "XY"},
		{Code: "XY-C", Name: "District", Parent: "XY-A"},
		{Code: "ZZ-A", Name: "Other", Parent: "XY"},
	})
	if index[subdivisionKey{"XY", "duplicate"}] != "" {
		t.Fatal("ambiguous name resolved arbitrarily")
	}
	if _, ok := index[subdivisionKey{"XY", "district"}]; ok {
		t.Fatal("district treated as state")
	}
	if _, ok := index[subdivisionKey{"XY", "other"}]; ok {
		t.Fatal("mismatched country prefix accepted")
	}
}

func TestRegionEnrichmentPreservesProviderCode(t *testing.T) {
	for _, existing := range []*string{nil, str("provider-code")} {
		r := Response{CountryCode: str("IN"), Region: str("Madhya Pradesh"), RegionCode: existing}
		enrich(&r, time.Now())
		want := "MP"
		if existing != nil {
			want = *existing
		}
		if r.RegionCode == nil || *r.RegionCode != want {
			t.Fatal("missing enrichment or overwritten provider code")
		}
		if *r.Region != "Madhya Pradesh" {
			t.Fatal("region name changed")
		}
	}
}
