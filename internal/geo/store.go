package geo

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/TrueFix/myip/internal/inventory"
	"github.com/oschwald/maxminddb-golang"
)

var ErrUnavailable = errors.New("databases unavailable")
var ErrNotFound = errors.New("IP not found")

type Manifest struct {
	Version    string           `json:"version"`
	Provider   string           `json:"provider"`
	UpdatedAt  time.Time        `json:"updated_at"`
	Hybrid     bool             `json:"hybrid,omitempty"`
	DBIPMonth  string           `json:"dbip_month,omitempty"`
	IPInfo     bool             `json:"ipinfo,omitempty"`
	Lists      []string         `json:"lists,omitempty"`
	AuditRunID int64            `json:"audit_run_id,omitempty"`
	Files      []inventory.File `json:"files,omitempty"`
}

// Specs describes the files the snapshot must contain.
func (m Manifest) Specs() []inventory.Spec {
	return inventory.Specs(m.Provider, m.Hybrid, m.IPInfo, m.Lists...)
}

type UpdateStatus struct {
	LastAttempt time.Time        `json:"last_attempt"`
	LastSuccess time.Time        `json:"last_success"`
	Failures    uint64           `json:"failures"`
	Snapshot    string           `json:"snapshot,omitempty"`
	AuditRunID  int64            `json:"audit_run_id,omitempty"`
	Files       []inventory.File `json:"files,omitempty"`
}
type Store struct {
	reloadMu      sync.Mutex
	mu            sync.RWMutex
	dir, provider string
	manifest      Manifest
	readers
	ispFromASN      bool
	integrityAt     time.Time
	integrityFailed bool
}

// readers are the open databases of one snapshot. Only city and asn are always
// present. lists has the merged blocks of each kind of address list.
type readers struct {
	city, asn                 *maxminddb.Reader
	fallbackCity, fallbackASN *maxminddb.Reader
	ipinfo                    *maxminddb.Reader
	lists                     map[string][]netip.Prefix
}

type Options struct{ ISPFromASN bool }

func NewStore(dir, provider string, options ...Options) *Store {
	s := &Store{dir: dir, provider: provider}
	if len(options) > 0 && provider == "maxmind" {
		s.ispFromASN = options[0].ISPFromASN
	}
	return s
}

func OpenPair(dir, provider string) (*maxminddb.Reader, *maxminddb.Reader, error) {
	c, err := OpenEdition(filepath.Join(dir, "City.mmdb"), provider, "city")
	if err != nil {
		return nil, nil, err
	}
	a, err := OpenEdition(filepath.Join(dir, "ASN.mmdb"), provider, "asn")
	if err != nil {
		c.Close()
		return nil, nil, err
	}
	return c, a, nil
}

// OpenEdition validates the type and integrity of a single city or asn database.
func OpenEdition(path, provider, edition string) (*maxminddb.Reader, error) {
	db, err := maxminddb.Open(path)
	if err != nil {
		return nil, err
	}
	ok := strings.Contains(strings.ToLower(db.Metadata.DatabaseType), edition)
	if provider == "maxmind" {
		ok = db.Metadata.DatabaseType == map[string]string{"city": "GeoLite2-City", "asn": "GeoLite2-ASN"}[edition]
	}
	if !ok {
		db.Close()
		return nil, fmt.Errorf("unexpected %s database type", edition)
	}
	if err := db.Verify(); err != nil {
		db.Close()
		return nil, fmt.Errorf("%s validation: %w", edition, err)
	}
	return db, nil
}

// Reload loads a newly published snapshot, or periodically re-verifies the
// loaded one. The updater may delete the loaded snapshot's files once it has
// published a replacement, so a replacement always takes precedence: missing
// superseded files are not an integrity failure.
func (s *Store) Reload() error {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	replaced, err := s.loadPublished()
	if replaced {
		// A valid replacement also recovers an unhealthy previous snapshot.
		return nil
	}
	// The loaded snapshot must remain trustworthy even if publication is missing,
	// malformed, or points at an unusable replacement.
	return errors.Join(s.verifyLoaded(), err)
}

// loadPublished loads the published snapshot when it differs from the loaded
// one, and reports whether it did. The caller holds reloadMu.
func (s *Store) loadPublished() (bool, error) {
	b, err := os.ReadFile(filepath.Join(s.dir, "current.json"))
	if err != nil {
		return false, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return false, err
	}
	if m.Provider != s.provider || !ValidVersion(m.Version) {
		return false, errors.New("invalid database manifest")
	}
	s.mu.RLock()
	same := s.city != nil && s.manifest.Version == m.Version
	s.mu.RUnlock()
	if same {
		return false, nil
	}
	if err := s.loadSnapshot(m); err != nil {
		return false, err
	}
	return true, nil
}

// verifyLoaded runs under reloadMu, with hashing and reader validation outside
// the lookup lock. Failed mappings are replaced, never merely marked healthy.
func (s *Store) verifyLoaded() error {
	s.mu.RLock()
	loaded := s.manifest
	present := s.city != nil
	lastVerified, failed := s.integrityAt, s.integrityFailed
	s.mu.RUnlock()
	if !present || len(loaded.Files) == 0 || (!failed && time.Since(lastVerified) < 6*time.Hour) {
		return nil
	}
	if failed {
		// Atomic file repair may replace inodes while the old mmap still exposes
		// corrupt bytes. Reopen and validate before restoring readiness.
		return s.loadSnapshot(loaded)
	}
	if err := inventory.Verify(filepath.Join(s.dir, loaded.Version), loaded.Files, loaded.Specs()); err != nil {
		// Publication and cleanup may have happened while hashing.
		if replaced, _ := s.loadPublished(); replaced {
			return nil
		}
		s.mu.Lock()
		s.integrityFailed = true
		s.mu.Unlock()
		return err
	}
	s.mu.Lock()
	s.integrityAt = time.Now().UTC()
	s.mu.Unlock()
	return nil
}

// loadSnapshot validates outside mu, then swaps and retires readers while
// holding its write lock so concurrent lookups cannot use closed mappings.
// The caller holds reloadMu.
func (s *Store) loadSnapshot(m Manifest) error {
	dir := filepath.Join(s.dir, m.Version)
	if len(m.Files) > 0 {
		if err := inventory.Verify(dir, m.Files, m.Specs()); err != nil {
			return err
		}
	}
	next, err := openReaders(dir, m)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.readers
	s.readers, s.manifest = next, m
	s.integrityFailed = false
	s.integrityAt = time.Time{}
	if len(m.Files) > 0 {
		s.integrityAt = time.Now().UTC()
	}
	old.close()
	return nil
}

// openReaders opens and validates the databases of one snapshot.
func openReaders(dir string, m Manifest) (r readers, err error) {
	defer func() {
		if err != nil {
			r.close()
		}
	}()
	if r.city, r.asn, err = OpenPair(dir, m.Provider); err != nil {
		return r, err
	}
	if m.Provider == "maxmind" && m.Hybrid {
		if r.fallbackCity, r.fallbackASN, err = OpenPair(filepath.Join(dir, "dbip"), "dbip"); err != nil {
			return r, fmt.Errorf("hybrid fallback validation: %w", err)
		}
	}
	if m.Provider == "maxmind" && m.IPInfo {
		if r.ipinfo, err = OpenIPInfo(filepath.Join(dir, "IPinfo.mmdb")); err != nil {
			return r, fmt.Errorf("IPinfo validation: %w", err)
		}
	}
	r.lists = map[string][]netip.Prefix{}
	for _, spec := range inventory.ListSpecs(m.Lists) {
		blocks, err := ReadList(filepath.Join(dir, filepath.FromSlash(spec.Path)))
		if err != nil {
			return r, fmt.Errorf("%s address list validation: %w", spec.Provider, err)
		}
		r.lists[spec.Edition] = append(r.lists[spec.Edition], blocks...)
	}
	for kind, blocks := range r.lists {
		r.lists[kind] = mergeBlocks(blocks)
	}
	return r, nil
}

func (r readers) close() {
	for _, db := range []*maxminddb.Reader{r.city, r.asn, r.fallbackCity, r.fallbackASN, r.ipinfo} {
		if db != nil {
			db.Close()
		}
	}
}

func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readers.close()
	s.readers = readers{}
}

func (s *Store) IPInfoStats() (bool, uint) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ipinfo == nil {
		return false, 0
	}
	return true, s.ipinfo.Metadata.BuildEpoch
}
func (s *Store) FallbackStats() (uint, uint) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.fallbackCity == nil {
		return 0, 0
	}
	return s.fallbackCity.Metadata.BuildEpoch, s.fallbackASN.Metadata.BuildEpoch
}
func (s *Store) Ready() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.city != nil && !s.integrityFailed
}
func (s *Store) IntegrityStats() (bool, time.Time) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.city != nil && len(s.manifest.Files) > 0 && !s.integrityFailed, s.integrityAt
}
func (s *Store) Stats() (Manifest, uint, uint) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.city == nil {
		return Manifest{}, 0, 0
	}
	return s.manifest, s.city.Metadata.BuildEpoch, s.asn.Metadata.BuildEpoch
}

// Pointer coordinates distinguish missing data from valid zero coordinates.
type cityRecord struct {
	Continent struct {
		Code  string     `maxminddb:"code"`
		Names placeNames `maxminddb:"names"`
	} `maxminddb:"continent"`
	Country struct {
		Code  string     `maxminddb:"iso_code"`
		Names placeNames `maxminddb:"names"`
	} `maxminddb:"country"`
	RegisteredCountry struct {
		Code  string     `maxminddb:"iso_code"`
		Names placeNames `maxminddb:"names"`
	} `maxminddb:"registered_country"`
	Subdivisions []struct {
		Code  string     `maxminddb:"iso_code"`
		Names placeNames `maxminddb:"names"`
	} `maxminddb:"subdivisions"`
	City struct {
		Names placeNames `maxminddb:"names"`
	} `maxminddb:"city"`
	Location struct {
		Latitude       *float64 `maxminddb:"latitude"`
		Longitude      *float64 `maxminddb:"longitude"`
		AccuracyRadius *uint16  `maxminddb:"accuracy_radius"`
		Timezone       string   `maxminddb:"time_zone"`
	} `maxminddb:"location"`
}

// placeNames skips the other languages, which would slow down every lookup.
type placeNames struct {
	English string `maxminddb:"en"`
}
type asnRecord struct {
	ASN uint   `maxminddb:"autonomous_system_number"`
	Org string `maxminddb:"autonomous_system_organization"`
}

func (s *Store) Lookup(ip netip.Addr) (Response, error) { return s.lookup(ip, false) }

// LookupAllSources is a diagnostic/benchmark path. It probes all loaded sources
// even when fallback is unnecessary, without changing source selection policy.
func (s *Store) LookupAllSources(ip netip.Addr) (Response, error) { return s.lookup(ip, true) }

func (s *Store) lookup(ip netip.Addr, probeAll bool) (response Response, lookupErr error) {
	start := time.Now()
	timing := LookupTimings{}
	defer func() { timing.Total = time.Since(start); response.Timings = timing }()
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.city == nil || s.integrityFailed {
		return Response{}, ErrUnavailable
	}
	var c cityRecord
	var a asnRecord
	nip := net.IP(ip.AsSlice())
	lookup := func(db *maxminddb.Reader, record any, source string) (*net.IPNet, bool, error) {
		start := time.Now()
		network, found, err := db.LookupNetwork(nip, record)
		elapsed := time.Since(start)
		switch source {
		case "maxmind":
			timing.MaxMind += elapsed
			timing.MaxMindCalled = true
		case "dbip":
			timing.DBIP += elapsed
			timing.DBIPCalled = true
		case "ipinfo":
			timing.IPInfo += elapsed
			timing.IPInfoCalled = true
		}
		return network, found, err
	}
	_, foundCity, err := lookup(s.city, &c, s.provider)
	if err != nil {
		return Response{}, err
	}
	registered := c.RegisteredCountry
	network, foundASN, err := lookup(s.asn, &a, s.provider)
	if err != nil {
		return Response{}, err
	}
	if s.fallbackCity != nil && (probeAll || c.City.Names.English == "") {
		var fallback cityRecord
		_, found, err := lookup(s.fallbackCity, &fallback, "dbip")
		if err != nil {
			return Response{}, err
		}
		if found && useFallback(c, fallback) {
			c = selectLocation(c, fallback)
			foundCity = true
		}
	}
	if s.fallbackASN != nil && (probeAll || a.ASN == 0) {
		var fallback asnRecord
		fallbackNetwork, found, err := lookup(s.fallbackASN, &fallback, "dbip")
		if err != nil {
			return Response{}, err
		}
		if a.ASN == 0 && found && fallback.ASN != 0 {
			a, network = fallback, fallbackNetwork
			foundASN = true
		}
	}
	var info ipinfoRecord
	var infoNetwork *net.IPNet
	foundInfo := false
	if s.ipinfo != nil {
		var err error
		infoNetwork, foundInfo, err = lookup(s.ipinfo, &info, "ipinfo")
		if err != nil {
			return Response{}, err
		}
	}
	if !foundCity && !foundASN && (!foundInfo || asnNumber(info.ASN) == 0) {
		return Response{}, ErrNotFound
	}
	r := Response{IP: ip.String(), Success: true, Type: "IPv6"}
	if ip.Is4() {
		r.Type = "IPv4"
	}
	r.Continent = str(c.Continent.Names.English)
	r.ContinentCode = str(c.Continent.Code)
	r.Country = str(c.Country.Names.English)
	r.CountryCode = str(c.Country.Code)
	r.City = str(c.City.Names.English)
	if len(c.Subdivisions) > 0 {
		r.Region = str(c.Subdivisions[0].Names.English)
		r.RegionCode = str(c.Subdivisions[0].Code)
	}
	r.Latitude = c.Location.Latitude
	r.Longitude = c.Location.Longitude
	r.AccuracyRadius = c.Location.AccuracyRadius
	r.RegisteredCountry = str(registered.Names.English)
	r.RegisteredCountryCode = str(registered.Code)
	r.Timezone.ID = str(c.Location.Timezone)
	// Without a city the coordinates are only the middle of a region or country,
	// which can be in a different timezone.
	if r.Timezone.ID == nil && r.City != nil && r.Latitude != nil && r.Longitude != nil {
		r.Timezone.ID = str(zoneAt(*r.Latitude, *r.Longitude))
		r.TimezoneFromMap = r.Timezone.ID != nil
	}
	if a.ASN != 0 {
		r.Connection.ASN = &a.ASN
	} else {
		network = infoNetwork
	}
	r.Connection.Org = str(a.Org)
	if foundInfo {
		r.IPInfoUsed = enrichNetwork(&r, info, s.ispFromASN)
	}
	if r.Connection.ASN != nil {
		r.Connection.Network = str(network.String())
	}
	if len(s.lists) > 0 {
		start := time.Now()
		r.Security = s.security(ip)
		timing.Lists, timing.ListsCalled = time.Since(start), true
	}
	enrich(&r, time.Now())
	return r, nil
}

// Prefer a full fallback location only when it provides a city (or a missing
// country). Never stitch fallback city names onto unrelated primary coordinates.
func useFallback(primary, fallback cityRecord) bool {
	return primary.City.Names.English == "" && (fallback.City.Names.English != "" || (primary.Country.Code == "" && fallback.Country.Code != ""))
}

func selectLocation(primary, fallback cityRecord) cityRecord {
	if fallback.Location.Timezone == "" && primary.Country.Code != "" && primary.Country.Code == fallback.Country.Code {
		// Matching countries alone is insufficient for multi-timezone countries.
		// Preserve only an IANA-listed sole timezone, never infer from longitude.
		if zone := singleTimezones[fallback.Country.Code]; zone != "" && zone == primary.Location.Timezone {
			fallback.Location.Timezone = zone
		}
	}
	return fallback
}
