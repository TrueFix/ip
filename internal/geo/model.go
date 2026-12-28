package geo

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/TrueFix/myip/internal/assets"
)

type Response struct {
	IP             string   `json:"ip"`
	Success        bool     `json:"success"`
	Type           string   `json:"type"`
	Continent      *string  `json:"continent"`
	ContinentCode  *string  `json:"continent_code"`
	Country        *string  `json:"country"`
	CountryCode    *string  `json:"country_code"`
	Region         *string  `json:"region"`
	RegionCode     *string  `json:"region_code"`
	City           *string  `json:"city"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
	AccuracyRadius *uint16  `json:"accuracy_radius"`
	IsEU           *bool    `json:"is_eu"`
	CallingCode    *string  `json:"calling_code"`
	Capital        *string  `json:"capital"`
	Borders        *string  `json:"borders"`
	Currency       Currency `json:"currency"`
	Flag           Flag     `json:"flag"`
	// Where the address block is registered, not where the address is used.
	RegisteredCountry     *string       `json:"registered_country"`
	RegisteredCountryCode *string       `json:"registered_country_code"`
	Connection            Connection    `json:"connection"`
	Timezone              Timezone      `json:"timezone"`
	Security              Security      `json:"security"`
	Readme                *string       `json:"readme"`
	Timings               LookupTimings `json:"-"`
	IPInfoUsed            bool          `json:"-"`
	TimezoneFromMap       bool          `json:"-"`
}
type Currency struct {
	Code   *string `json:"code"`
	Name   *string `json:"name"`
	Symbol *string `json:"symbol"`
}
type Flag struct {
	Image   *string `json:"img"`
	Emoji   *string `json:"emoji"`
	Unicode *string `json:"emoji_unicode"`
}
type Connection struct {
	ASN     *uint   `json:"asn"`
	Network *string `json:"network"`
	Org     *string `json:"org"`
	ISP     *string `json:"isp"`
	Domain  *string `json:"domain"`
}
type Timezone struct {
	ID          *string `json:"id"`
	Abbr        *string `json:"abbr"`
	IsDST       *bool   `json:"is_dst"`
	Offset      *int    `json:"offset"`
	UTC         *string `json:"utc"`
	CurrentTime *string `json:"current_time"`
}

// Security says whether the address is on a list its operator publishes. False
// only means it is not on a loaded list, and nil that no list covers it.
type Security struct {
	Tor     *bool `json:"tor"`
	Relay   *bool `json:"relay"`
	Hosting *bool `json:"hosting"`
}
type Country struct {
	CCA2    string   `json:"cca2"`
	CCA3    string   `json:"cca3"`
	Capital []string `json:"capital"`
	Borders []string `json:"borders"`
	IDD     struct {
		Root     string   `json:"root"`
		Suffixes []string `json:"suffixes"`
	} `json:"idd"`
	Currencies map[string]struct {
		Name   string `json:"name"`
		Symbol string `json:"symbol"`
	} `json:"currencies"`
}
type currency struct{ code, name, symbol string }

var countries map[string]Country
var singleTimezones map[string]string
var countryBorders map[string]string
var countryCurrencies map[string]currency
var flagImages map[string]string

// Cache successes and failures, including aliases absent from zone.tab. A fixed
// FIFO bounds both entries and retained key bytes even for malformed MMDB data.
// Locations contain transition rules, not a cached current offset or DST value.
const timezoneCacheSize = 512
const maxTimezoneNameBytes = 256

type locationCache struct {
	mu      sync.RWMutex
	entries map[string]*time.Location
	keys    [timezoneCacheSize]string
	next    int
}

var timezoneLocations locationCache

func (c *locationCache) load(name string) *time.Location {
	if len(name) > maxTimezoneNameBytes {
		return nil
	}
	c.mu.RLock()
	loc, ok := c.entries[name]
	c.mu.RUnlock()
	if ok {
		return loc
	}
	// Serialize cold loads to avoid duplicate filesystem work on concurrent misses.
	c.mu.Lock()
	defer c.mu.Unlock()
	if loc, ok := c.entries[name]; ok {
		return loc
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		loc = nil
	}
	if c.entries == nil {
		c.entries = make(map[string]*time.Location)
	}
	if len(c.entries) == timezoneCacheSize {
		delete(c.entries, c.keys[c.next])
	}
	// Do not retain a much larger backing string through a short substring key.
	name = strings.Clone(name)
	c.keys[c.next] = name
	c.next = (c.next + 1) % timezoneCacheSize
	c.entries[name] = loc
	return loc
}

// Most countries sharing a root with several suffixes use the root alone (+1,
// +7) because the suffixes are area codes. These roots are not dialable codes on
// their own; pin the country code in actual use.
var callingCodeOverrides = map[string]string{
	"EH": "212", // +212 5288/5289
	"SH": "290", // Saint Helena; Ascension uses 247
	"VA": "39",  // +39 06 698; 379 is assigned but not in service
}

// The country's own currency, or else the main one, where the data lists several.
var mainCurrencies = map[string]string{
	"BN": "BND", "BS": "BSD", "BT": "BTN", "CK": "NZD", "EH": "MAD", "FO": "DKK",
	"GG": "GBP", "IM": "GBP", "JE": "GBP", "KH": "KHR", "KI": "AUD", "LS": "LSL",
	"NA": "NAD", "PA": "PAB", "PS": "ILS", "SH": "SHP", "SZ": "SZL", "TV": "AUD",
	"ZW": "ZWG",
}

func init() {
	b, err := assets.Files.ReadFile("countries.json")
	if err != nil {
		panic(err)
	}
	var list []Country
	if err := json.Unmarshal(b, &list); err != nil {
		panic(err)
	}
	countries = make(map[string]Country, len(list))
	for _, c := range list {
		countries[c.CCA2] = c
	}
	alpha2 := make(map[string]string, len(list))
	for _, c := range list {
		alpha2[c.CCA3] = c.CCA2
	}
	countryBorders = make(map[string]string, len(list))
	for _, c := range list {
		var borders []string
		for _, border := range c.Borders {
			if code, ok := alpha2[border]; ok {
				borders = append(borders, code)
			}
		}
		sort.Strings(borders)
		countryBorders[c.CCA2] = strings.Join(borders, ",")
	}
	countryCurrencies = make(map[string]currency, len(list))
	for _, c := range list {
		for code, v := range c.Currencies {
			if main := mainCurrencies[c.CCA2]; main == "" || main == code {
				countryCurrencies[c.CCA2] = currency{code, v.Name, v.Symbol}
			}
		}
	}
	countryCurrencies["FM"] = countryCurrencies["US"] // Missing from the data.
	flags, err := assets.Files.ReadDir("flags")
	if err != nil {
		panic(err)
	}
	flagImages = make(map[string]string, len(flags))
	for _, flag := range flags {
		if !flag.IsDir() && strings.HasSuffix(flag.Name(), ".svg") {
			flagImages[strings.ToUpper(strings.TrimSuffix(flag.Name(), ".svg"))] = "/flags/" + flag.Name()
		}
	}
	zones, err := assets.Files.ReadFile("zone.tab")
	if err != nil {
		panic(err)
	}
	singleTimezones = make(map[string]string)
	for _, line := range strings.Split(string(zones), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		code := fields[0]
		if _, exists := singleTimezones[code]; exists {
			singleTimezones[code] = ""
		} else {
			singleTimezones[code] = fields[2]
		}
	}
}

func str(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func enrich(r *Response, now time.Time) {
	if r.CountryCode != nil {
		code := *r.CountryCode
		if r.Region != nil && (r.RegionCode == nil || *r.RegionCode == "") {
			r.RegionCode = regionCodeFor(code, *r.Region)
		}
		if c, ok := countries[code]; ok {
			r.Capital = str(strings.Join(c.Capital, ", "))
			calling := strings.TrimPrefix(c.IDD.Root, "+")
			if len(c.IDD.Suffixes) == 1 {
				calling += c.IDD.Suffixes[0]
			}
			if override, ok := callingCodeOverrides[code]; ok {
				calling = override
			}
			r.CallingCode = str(calling)
			joined := countryBorders[code]
			r.Borders = &joined
			money := countryCurrencies[code]
			r.Currency = Currency{Code: str(money.code), Name: str(money.name), Symbol: str(money.symbol)}
		}
		if len(code) == 2 && code[0] >= 'A' && code[0] <= 'Z' && code[1] >= 'A' && code[1] <= 'Z' {
			a, b := rune(0x1F1E6)+rune(code[0]-'A'), rune(0x1F1E6)+rune(code[1]-'A')
			r.Flag.Emoji = str(string([]rune{a, b}))
			r.Flag.Unicode = str(fmt.Sprintf("U+%X U+%X", a, b))
			if path, ok := flagImages[code]; ok {
				r.Flag.Image = str(path)
			}
		}
		// Membership is country metadata, independent of the geolocation provider.
		eu := strings.Contains("|AT|BE|BG|HR|CY|CZ|DK|EE|FI|FR|DE|GR|HU|IE|IT|LV|LT|LU|MT|NL|PL|PT|RO|SK|SI|ES|SE|", "|"+code+"|")
		r.IsEU = &eu
	}
	if r.Timezone.ID != nil {
		if loc := timezoneLocations.load(*r.Timezone.ID); loc != nil {
			t := now.In(loc)
			abbr, offset := t.Zone()
			dst := t.IsDST()
			sign, n := "+", offset
			if n < 0 {
				sign = "-"
				n = -n
			}
			r.Timezone.Abbr = str(abbr)
			r.Timezone.IsDST = &dst
			r.Timezone.Offset = &offset
			r.Timezone.UTC = str(fmt.Sprintf("%s%02d:%02d", sign, n/3600, (n%3600)/60))
			r.Timezone.CurrentTime = str(t.Format("2006-01-02T15:04:05-07:00"))
		}
	}
}
