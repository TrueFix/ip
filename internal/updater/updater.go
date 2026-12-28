// Package updater publishes validated database pairs through an atomic manifest.
// Run exactly one updater per data volume; API replicas may share the volume read-only.
package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/TrueFix/myip/internal/audit"
	"github.com/TrueFix/myip/internal/geo"
	"github.com/TrueFix/myip/internal/inventory"
	"github.com/gofrs/flock"
	"github.com/oschwald/maxminddb-golang"
)

type Updater struct {
	Dir, Provider, ConfigFile string
	AccountID, LicenseKey     string
	IPInfoToken               string
	SecurityLists             bool
	Client                    *http.Client
	// Reused reports whether the last Run kept a published supplementary database
	// because a usable replacement could not be obtained. Address lists do not
	// count: one blocked or discontinued list must not cause hourly updates.
	Reused   bool
	tracking *tracking
}

// supplementaryTimeout bounds each supplementary file that has a published copy
// to fall back on, so that stalled sources cannot use up the whole attempt.
const supplementaryTimeout = 7 * time.Minute

var ErrUpdateInProgress = errors.New("another updater already holds the data-directory lock")

func AtomicJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".json-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err = f.Chmod(0644); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}

// syncDir makes new directory entries durable. Windows refuses to flush
// directories, and other programs skip it there as well.
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
func (u *Updater) Run(ctx context.Context) (result error) {
	u.Reused = false
	if u.Provider != "maxmind" && u.Provider != "dbip" {
		return errors.New("unknown provider")
	}
	if err := os.MkdirAll(u.Dir, 0755); err != nil {
		return err
	}
	lock := flock.New(filepath.Join(u.Dir, ".updater.lock"))
	defer lock.Close()
	locked, err := lock.TryLock()
	if err != nil {
		return errors.New("cannot lock database directory")
	}
	if !locked {
		return ErrUpdateInProgress
	}
	var status geo.UpdateStatus
	b, _ := os.ReadFile(filepath.Join(u.Dir, "update-status.json"))
	_ = json.Unmarshal(b, &status)
	status.LastAttempt = time.Now().UTC()
	defer func() {
		if result != nil {
			status.Failures++
		} else {
			status.LastSuccess = time.Now().UTC()
		}
		if err := AtomicJSON(filepath.Join(u.Dir, "update-status.json"), status); err != nil && result == nil {
			result = err
		}
	}()
	var current geo.Manifest
	b, _ = os.ReadFile(filepath.Join(u.Dir, "current.json"))
	_ = json.Unmarshal(b, &current)
	if !geo.ValidVersion(current.Version) {
		current = geo.Manifest{}
	}
	month := time.Now().UTC().Format("2006-01")
	db, err := audit.Open(u.Dir)
	if err != nil {
		return fmt.Errorf("cannot open update audit database: %w", err)
	}
	defer db.Close()
	if err := db.Recover(current.Version, current.AuditRunID); err != nil {
		return fmt.Errorf("cannot recover update audit: %w", err)
	}
	runID, err := db.Begin(u.Provider)
	if err != nil {
		return fmt.Errorf("cannot begin update audit: %w", err)
	}
	publishedID := current.AuditRunID
	defer func() {
		if err := db.Finish(runID, result == nil, publishedID); err != nil && result == nil {
			result = fmt.Errorf("cannot finalize update audit: %w", err)
		}
	}()
	stage, err := os.MkdirTemp(u.Dir, ".staging-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	u.tracking = newTracking(u.Dir, stage, current)
	defer func() { u.tracking = nil }()
	if err = os.Chmod(stage, 0755); err != nil {
		return err
	}
	if u.Provider == "maxmind" {
		// Seed the updater so its conditional checks can avoid unnecessary downloads.
		if current.Provider == "maxmind" && filepath.Base(current.Version) == current.Version && current.Version != "." && current.Version != ".." {
			for _, edition := range []string{"City", "ASN"} {
				src := filepath.Join(u.Dir, current.Version, edition+".mmdb")
				if _, err := os.Stat(src); err == nil {
					if err := copyFile(src, filepath.Join(stage, "GeoLite2-"+edition+".mmdb")); err != nil {
						return err
					}
				}
			}
		}
		if err := u.downloadMaxMind(ctx, stage); err != nil {
			return err
		}
		for _, edition := range []string{"City", "ASN"} {
			if err := os.Rename(filepath.Join(stage, "GeoLite2-"+edition+".mmdb"), filepath.Join(stage, edition+".mmdb")); err != nil {
				return err
			}
		}
	} else {
		if err := u.downloadDBIP(ctx, stage, month); err != nil {
			return err
		}
	}
	if u.Provider == "maxmind" {
		fallback := filepath.Join(stage, "dbip")
		if err := os.Mkdir(fallback, 0755); err != nil {
			return err
		}
		if err := u.downloadFallback(ctx, fallback, month); err != nil {
			return err
		}
		if err := syncFiles(fallback, "City.mmdb", "ASN.mmdb"); err != nil {
			return err
		}
		if u.IPInfoToken != "" {
			path := filepath.Join(stage, "IPinfo.mmdb")
			download := func(ctx context.Context) error { return u.downloadIPInfo(ctx, path) }
			if err := u.supplement(ctx, path, download, geo.OpenIPInfo); err != nil {
				return fmt.Errorf("IPinfo Lite: %w", err)
			}
			if err := syncFiles(stage, "IPinfo.mmdb"); err != nil {
				return err
			}
		}
	}
	c, a, err := geo.OpenPair(stage, u.Provider)
	if err != nil {
		return fmt.Errorf("database validation failed: %w", err)
	}
	c.Close()
	a.Close()
	var lists []string
	if u.SecurityLists {
		if lists, err = u.downloadLists(ctx, stage); err != nil {
			return err
		}
	}
	if err := syncFiles(stage, "City.mmdb", "ASN.mmdb"); err != nil {
		return err
	}
	files, err := u.tracking.collect(u.Provider, u.Provider == "maxmind", u.Provider == "maxmind" && u.IPInfoToken != "", lists...)
	if err != nil {
		return err
	}
	version := fmt.Sprintf("%s-%s-%d", u.Provider, month, time.Now().UnixNano())
	if err := os.Rename(stage, filepath.Join(u.Dir, version)); err != nil {
		return err
	}
	defer func() {
		if result != nil {
			u.discardUnpublished(version)
		}
	}()
	m := geo.Manifest{Version: version, Provider: u.Provider, UpdatedAt: time.Now().UTC(), Lists: lists, Files: files, AuditRunID: runID}
	if u.Provider == "maxmind" {
		m.Hybrid = true
		m.DBIPMonth = dbipMonth(files)
		m.IPInfo = u.IPInfoToken != ""
	}
	if err := db.Prepare(runID, version, files); err != nil {
		return fmt.Errorf("cannot persist snapshot inventory: %w", err)
	}
	if err := AtomicJSON(filepath.Join(u.Dir, "current.json"), m); err != nil {
		return err
	}
	status.Files = files
	publishedID = runID
	status.Snapshot = version
	status.AuditRunID = runID
	u.cleanup(version)
	return nil
}

// Reclaim a failed staged publication only when the serving manifest proves it
// is not active. AtomicJSON can rename successfully and then fail directory sync;
// in that case the snapshot must remain available even though Run returns error.
func (u *Updater) discardUnpublished(version string) {
	if !geo.ValidVersion(version) {
		return
	}
	b, err := os.ReadFile(filepath.Join(u.Dir, "current.json"))
	if err == nil {
		var current geo.Manifest
		if json.Unmarshal(b, &current) != nil || !geo.ValidVersion(current.Version) || current.Version == version {
			return
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		// An unreadable/ambiguous publication is not evidence it is unused.
		return
	}
	_ = os.RemoveAll(filepath.Join(u.Dir, version))
}

// downloadFallback fetches the DB-IP databases that supplement MaxMind.
func (u *Updater) downloadFallback(ctx context.Context, dir, month string) error {
	for _, edition := range []string{"city", "asn"} {
		path := filepath.Join(dir, dbipFilename(edition))
		download := func(ctx context.Context) error { return u.downloadDBIPEdition(ctx, edition, path, month) }
		open := func(path string) (*maxminddb.Reader, error) { return geo.OpenEdition(path, "dbip", edition) }
		if err := u.supplement(ctx, path, download, open); err != nil {
			return err
		}
	}
	return nil
}

// supplement stages and validates a file that only supplements MaxMind. An
// outage or unusable release must not block primary updates, so the published
// file is kept instead when there is one.
func (u *Updater) supplement(ctx context.Context, path string, download func(context.Context) error, open func(string) (*maxminddb.Reader, error)) error {
	rel := u.tracking.relative(path)
	previous, published := u.tracking.previous[rel]
	attempt := ctx
	if published {
		var cancel context.CancelFunc
		attempt, cancel = context.WithTimeout(ctx, supplementaryTimeout)
		defer cancel()
	}
	err := download(attempt)
	if err == nil {
		if err = validateSupplement(path, previous, open); err != nil {
			err = fmt.Errorf("%s validation: %w", rel, err)
		}
	}
	if err != nil && u.reuse(ctx, path, err) {
		u.Reused = true
		return nil
	}
	return err
}

func validateSupplement(path string, previous inventory.File, open func(string) (*maxminddb.Reader, error)) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	if db.Metadata.BuildEpoch < previous.BuildEpoch {
		return errBuildRollback
	}
	return nil
}

// reuse stages the published copy of a supplementary file that failed to update.
// Only checksum-verified files qualify. Their old check time is retained, so
// staleness monitoring still notices a persistent outage.
func (u *Updater) reuse(ctx context.Context, path string, cause error) bool {
	if u.tracking == nil || ctx.Err() != nil {
		return false
	}
	rel := u.tracking.relative(path)
	file, ok := u.tracking.previous[rel]
	if !ok || !geo.ValidVersion(u.tracking.current.Version) {
		return false
	}
	source := filepath.Join(u.Dir, u.tracking.current.Version, filepath.FromSlash(rel))
	if !inventory.Matches(source, file) {
		return false
	}
	// Discard a partial or rejected download.
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return false
	}
	if err := copyFile(source, path); err != nil {
		return false
	}
	file.Action = "reused"
	u.tracking.transfers[rel] = file
	slog.Warn("supplementary database update failed; keeping published file", "file", rel, "error", cause)
	return true
}

func (u *Updater) downloadIPInfo(ctx context.Context, path string) error {
	endpoint := "https://ipinfo.io/data/ipinfo_lite.mmdb?token=" + url.QueryEscape(u.IPInfoToken)
	return u.fetch(ctx, endpoint, path, false, 128<<20)
}

const dbipURL = "https://download.db-ip.com/free/dbip-%s-lite-%s.mmdb.gz"

func dbipFilename(edition string) string {
	if edition == "asn" {
		return "ASN.mmdb"
	}
	return "City.mmdb"
}

func (u *Updater) downloadDBIP(ctx context.Context, dir, month string) error {
	for _, edition := range []string{"city", "asn"} {
		if err := u.downloadDBIPEdition(ctx, edition, filepath.Join(dir, dbipFilename(edition)), month); err != nil {
			return err
		}
	}
	return nil
}

// downloadDBIPEdition uses the previous month's release until this month's is
// published, which can happen some time after the month starts.
func (u *Updater) downloadDBIPEdition(ctx context.Context, edition, path, month string) error {
	endpoint := fmt.Sprintf(dbipURL, edition, month)
	err := u.download(ctx, endpoint, path)
	if errors.Is(err, httpStatusError(http.StatusNotFound)) && !u.published(path, endpoint) {
		start, parseErr := time.Parse("2006-01", month)
		if parseErr != nil {
			return parseErr
		}
		err = u.download(ctx, fmt.Sprintf(dbipURL, edition, start.AddDate(0, -1, 0).Format("2006-01")), path)
	}
	if err != nil {
		return fmt.Errorf("DB-IP %s download: %w", edition, err)
	}
	return nil
}

// published reports whether the live snapshot already came from endpoint. Going
// back to an older release would then be a downgrade.
func (u *Updater) published(path, endpoint string) bool {
	return u.tracking != nil && u.tracking.previous[u.tracking.relative(path)].SourceRef == sourceRef(endpoint)
}

// dbipMonth returns the release month of the staged DB-IP city database.
func dbipMonth(files []inventory.File) string {
	for _, f := range files {
		if f.Provider == "dbip" && f.Edition == "city" {
			prefix, suffix, _ := strings.Cut(fmt.Sprintf(dbipURL, f.Edition, "|"), "|")
			return strings.TrimSuffix(strings.TrimPrefix(f.SourceRef, prefix), suffix)
		}
	}
	return ""
}

// syncFiles makes staged files durable, along with their directory entries.
func syncFiles(dir string, names ...string) error {
	for _, name := range names {
		if err := os.Chmod(filepath.Join(dir, name), 0644); err != nil {
			return err
		}
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_RDWR, 0)
		if err != nil {
			return err
		}
		err = f.Sync()
		f.Close()
		if err != nil {
			return err
		}
	}
	return syncDir(dir)
}
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	ce := out.Close()
	if err != nil {
		return err
	}
	return ce
}
func (u *Updater) download(ctx context.Context, url, path string) error {
	return u.fetch(ctx, url, path, true, 1<<30)
}
func (u *Updater) cleanup(current string) {
	entries, err := os.ReadDir(u.Dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == current {
			continue
		}
		if !strings.HasPrefix(e.Name(), "maxmind-") && !strings.HasPrefix(e.Name(), "dbip-") && !strings.HasPrefix(e.Name(), ".staging-") {
			continue
		}
		info, err := e.Info()
		if err != nil || time.Since(info.ModTime()) < time.Hour {
			continue
		}
		_ = os.RemoveAll(filepath.Join(u.Dir, e.Name()))
	}
}
