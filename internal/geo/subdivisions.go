package geo

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/TrueFix/myip/internal/assets"
	"golang.org/x/text/unicode/norm"
)

type subdivision struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Parent string `json:"parent"`
}
type subdivisionKey struct{ country, name string }

// regionAliases holds the names providers use where they differ from ISO, such
// as Bavaria for Bayern, and the words they append, as in "Kano State".
type regionAliases struct {
	Suffixes map[string][]string            `json:"suffixes"`
	Names    map[string]map[string][]string `json:"names"`
}

var subdivisionCodes, regionSuffixes = loadSubdivisionCodes()

func loadSubdivisionCodes() (map[subdivisionKey]string, map[string][]string) {
	load := func(name string, v any) {
		b, err := assets.Files.ReadFile(name)
		if err == nil {
			err = json.Unmarshal(b, v)
		}
		if err != nil {
			panic(err)
		}
	}
	var records []subdivision
	load("subdivisions.json", &records)
	var aliases regionAliases
	load("region-aliases.json", &aliases)
	index := indexSubdivisions(records)
	for country, codes := range aliases.Names {
		for code, names := range codes {
			for _, name := range names {
				index[subdivisionKey{country, normalizeRegionName(name)}] = code
			}
		}
	}
	for _, words := range aliases.Suffixes {
		for i, word := range words {
			words[i] = " " + normalizeRegionName(word)
		}
	}
	return index, aliases.Suffixes
}

func normalizeRegionName(name string) string {
	// ISO names may contain transliteration marks (Mahārāshtra) while GeoIP
	// providers use unaccented names (Maharashtra). Collisions fail closed.
	name = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(name))
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

func indexSubdivisions(records []subdivision) map[subdivisionKey]string {
	index := make(map[subdivisionKey]string)
	for _, r := range records {
		// GeoIP's first subdivision is a first-level administrative division.
		// Do not confuse identically named districts with states/provinces.
		if len(r.Parent) != 2 || !strings.HasPrefix(r.Code, r.Parent+"-") || r.Name == "" {
			continue
		}
		key := subdivisionKey{r.Parent, normalizeRegionName(r.Name)}
		code := strings.TrimPrefix(r.Code, r.Parent+"-")
		if code == "" {
			continue
		}
		if old, exists := index[key]; exists && old != code {
			index[key] = ""
		} else if !exists {
			index[key] = code
		}
	}
	return index
}

func regionCodeFor(country, name string) *string {
	country, name = strings.ToUpper(strings.TrimSpace(country)), normalizeRegionName(name)
	code, known := subdivisionCodes[subdivisionKey{country, name}]
	if known {
		return str(code)
	}
	for _, suffix := range regionSuffixes[country] {
		if base, ok := strings.CutSuffix(name, suffix); ok {
			return str(subdivisionCodes[subdivisionKey{country, base}])
		}
	}
	return nil
}
