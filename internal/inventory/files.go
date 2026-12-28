// Package inventory describes and verifies immutable, local database snapshots.
package inventory

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oschwald/maxminddb-golang"
)

type Spec struct{ Provider, Edition, Path string }
type File struct {
	Provider     string    `json:"provider"`
	Edition      string    `json:"edition"`
	Path         string    `json:"path"`
	SHA256       string    `json:"sha256"`
	Size         int64     `json:"size_bytes"`
	BuildEpoch   uint      `json:"build_epoch"`
	DownloadedAt time.Time `json:"downloaded_at"`
	CheckedAt    time.Time `json:"checked_at"`
	VerifiedAt   time.Time `json:"verified_at"`
	ETag         string    `json:"etag,omitempty"`
	LastModified string    `json:"last_modified,omitempty"`
	SourceRef    string    `json:"source_ref"`
	Action       string    `json:"action"`
}

// Lists are the address lists that operators publish about their own networks,
// with what a listed address is used for as the edition. Each list has its own
// file, so that a problem with one source leaves the others alone.
var Lists = []Spec{
	{"tor", "tor", "lists/tor.txt"},
	{"apple", "relay", "lists/apple.txt"},
	{"aws", "hosting", "lists/aws.txt"},
	{"azure", "hosting", "lists/azure.txt"},
	{"digitalocean", "hosting", "lists/digitalocean.txt"},
	{"google", "hosting", "lists/google.txt"},
	{"linode", "hosting", "lists/linode.txt"},
	{"oracle", "hosting", "lists/oracle.txt"},
	{"vultr", "hosting", "lists/vultr.txt"},
}

// ListURLs says where each of the Lists comes from. The updater downloads them
// from here, and /docs publishes the links.
var ListURLs = map[string]string{
	"tor":          "https://check.torproject.org/torbulkexitlist",
	"apple":        "https://mask-api.icloud.com/egress-ip-ranges.csv",
	"aws":          "https://ip-ranges.amazonaws.com/ip-ranges.json",
	"azure":        "https://www.microsoft.com/en-us/download/details.aspx?id=56519",
	"digitalocean": "https://www.digitalocean.com/geo/google.csv",
	"google":       "https://www.gstatic.com/ipranges/cloud.json",
	"linode":       "https://geoip.linode.com/",
	"oracle":       "https://docs.oracle.com/en-us/iaas/tools/public_ip_ranges.json",
	"vultr":        "https://geofeed.constant.com/",
}

// ListSpecs returns the lists with the given names. Unknown names are ignored.
func ListSpecs(names []string) []Spec {
	var out []Spec
	for _, list := range Lists {
		if slices.Contains(names, list.Provider) {
			out = append(out, list)
		}
	}
	return out
}

func Specs(provider string, hybrid, ipinfo bool, lists ...string) []Spec {
	out := []Spec{{provider, "city", "City.mmdb"}, {provider, "asn", "ASN.mmdb"}}
	if provider == "maxmind" && hybrid {
		out = append(out, Spec{"dbip", "city", "dbip/City.mmdb"}, Spec{"dbip", "asn", "dbip/ASN.mmdb"})
	}
	if provider == "maxmind" && ipinfo {
		out = append(out, Spec{"ipinfo", "lite", "IPinfo.mmdb"})
	}
	return append(out, ListSpecs(lists)...)
}

func Digest(path string) (string, int64, error) {
	link, err := os.Lstat(path)
	if err != nil || !link.Mode().IsRegular() {
		return "", 0, errors.New("database is not a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", 0, errors.New("database is not a regular file")
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func Inspect(root string, s Spec) (File, error) {
	path := filepath.Join(root, filepath.FromSlash(s.Path))
	hash, size, err := Digest(path)
	if err != nil {
		return File{}, err
	}
	f := File{Provider: s.Provider, Edition: s.Edition, Path: s.Path, SHA256: hash, Size: size, VerifiedAt: time.Now().UTC()}
	if filepath.Ext(path) != ".mmdb" {
		return f, nil // Address lists do not record when they were built.
	}
	db, err := maxminddb.Open(path)
	if err != nil {
		return File{}, err
	}
	f.BuildEpoch = db.Metadata.BuildEpoch
	db.Close()
	return f, nil
}

func Matches(path string, f File) bool {
	hash, size, err := Digest(path)
	return err == nil && hash == f.SHA256 && size == f.Size
}

// Verify requires exactly the expected files; metadata may not introduce paths.
// SHA-256 detects changes relative to the locally trusted manifest, not a vendor
// signature. The data directory and manifest must be protected from writes.
func Verify(root string, files []File, specs []Spec) error {
	if len(files) != len(specs) {
		return errors.New("snapshot inventory is incomplete")
	}
	expected := map[string]Spec{}
	for _, s := range specs {
		expected[s.Path] = s
	}
	for _, f := range files {
		s, ok := expected[f.Path]
		if !ok || s.Provider != f.Provider || s.Edition != f.Edition {
			return errors.New("unexpected database inventory entry")
		}
		decoded, err := hex.DecodeString(f.SHA256)
		if err != nil || len(decoded) != sha256.Size || strings.ToLower(f.SHA256) != f.SHA256 {
			return errors.New("invalid database checksum")
		}
		if !Matches(filepath.Join(root, filepath.FromSlash(f.Path)), f) {
			return errors.New("database checksum or size mismatch")
		}
		delete(expected, f.Path)
	}
	return nil
}
