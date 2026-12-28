package geo

import (
	"net/netip"
	"path/filepath"
	"testing"

	"github.com/maxmind/mmdbwriter/mmdbtype"
)

func location(country, city, zone string, lat, lon float64) cityRecord {
	var c cityRecord
	c.Country.Code = country
	c.City.Names.English = city
	c.Location.Latitude = &lat
	c.Location.Longitude = &lon
	c.Location.Timezone = zone
	return c
}

func TestHybridLocationSelection(t *testing.T) {
	primary := location("IN", "", "Asia/Kolkata", 21.9974, 79.0011)
	primary.Continent.Code = "unrelated-primary-continent"
	fallback := location("IN", "Gwalior", "", 26.2298, 78.1734)
	if !useFallback(primary, fallback) {
		t.Fatal("missing-city fallback not selected")
	}
	selected := selectLocation(primary, fallback)
	if selected.City.Names.English != "Gwalior" || *selected.Location.Latitude != 26.2298 || *selected.Location.Longitude != 78.1734 {
		t.Fatal("location record was mixed")
	}
	if selected.Continent.Code != "" {
		t.Fatal("unrelated primary continent retained")
	}
	if selected.Location.Timezone != "Asia/Kolkata" {
		t.Fatal("compatible sole-country timezone lost")
	}
	primary.City.Names.English = "Bhopal"
	if useFallback(primary, fallback) {
		t.Fatal("fallback replaced a primary city")
	}
}

func TestHybridTimezoneCompatibility(t *testing.T) {
	for _, tc := range []struct{ name, country, zone, fallbackCountry, fallbackZone, want string }{
		{"single zone", "IN", "Asia/Kolkata", "IN", "", "Asia/Kolkata"},
		{"multiple zones", "US", "America/Chicago", "US", "", ""},
		{"country conflict", "IN", "Asia/Kolkata", "AU", "", ""},
		{"unknown country", "ZZ", "Etc/UTC", "ZZ", "", ""},
		{"incorrect primary zone", "IN", "America/Chicago", "IN", "", ""},
		{"fallback zone wins", "US", "America/Chicago", "US", "America/New_York", "America/New_York"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := location(tc.country, "", tc.zone, 0, 0)
			f := location(tc.fallbackCountry, "fallback", tc.fallbackZone, 1, 1)
			if got := selectLocation(p, f).Location.Timezone; got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTimezoneFromCoordinates(t *testing.T) {
	record := func(country, city string, latitude, longitude float64) mmdbtype.Map {
		m := mmdbtype.Map{
			"country":  mmdbtype.Map{"iso_code": mmdbtype.String(country)},
			"location": mmdbtype.Map{"latitude": mmdbtype.Float64(latitude), "longitude": mmdbtype.Float64(longitude)},
		}
		if city != "" {
			m["city"] = mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String(city)}}
		}
		return m
	}
	s := fixtureStore(t)
	path := filepath.Join(t.TempDir(), "City.mmdb")
	writeFixture(t, path, "DBIP-City-Lite", map[string]mmdbtype.DataType{
		"81.2.69.0/24":   record("US", "Phoenix", 33.45, -112.07),
		"2.125.160.0/24": record("US", "", 37.751, -97.822),
		"89.160.20.0/24": record("GB", "At sea", 45, -30),
	})
	city, err := OpenEdition(path, "dbip", "city")
	if err != nil {
		t.Fatal(err)
	}
	s.city.Close()
	s.city = city
	for ip, want := range map[string]string{
		"81.2.69.142":   "America/Phoenix",
		"2.125.160.216": "", // The middle of the country is not a location.
		"89.160.20.112": "",
	} {
		r, err := s.Lookup(netip.MustParseAddr(ip))
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Timezone.ID; (got == nil) != (want == "") || got != nil && (*got != want || r.Timezone.Offset == nil) || r.TimezoneFromMap != (want != "") {
			t.Errorf("%s: got %+v, want %q", ip, r.Timezone, want)
		}
	}
}

func TestHybridDoesNotReplaceBetterPartialRecord(t *testing.T) {
	primary := location("IN", "", "Asia/Kolkata", 21, 79)
	fallback := location("AU", "", "", 0, 0)
	if useFallback(primary, fallback) {
		t.Fatal("replaced known country with another country-only result")
	}
	primary.Country.Code = ""
	if !useFallback(primary, fallback) {
		t.Fatal("did not recover missing country")
	}
}
