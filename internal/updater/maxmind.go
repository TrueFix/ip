package updater

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/maxmind/geoipupdate/v8/client"
)

const (
	maxmindURL      = "https://updates.maxmind.com"
	maxmindAttempts = 3
	maxmindLimit    = 512 << 20
)

// Overridden in tests.
var maxmindRetryDelay = 5 * time.Second

// downloadMaxMind updates GeoLite2 databases already copied into dir, or
// downloads them. A legacy GeoIP.conf can hold settings only the official
// geoipupdate program understands, so that mode still runs the program.
func (u *Updater) downloadMaxMind(ctx context.Context, dir string) error {
	if u.ConfigFile != "" {
		if u.AccountID != "" || u.LicenseKey != "" {
			return errors.New("conflicting MaxMind configuration")
		}
		// Do not forward child output: upstream errors may contain sensitive configuration.
		err := exec.CommandContext(ctx, "geoipupdate", "-f", u.ConfigFile, "-d", dir).Run()
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("GEOIPUPDATE_CONFIG_FILE needs the geoipupdate program; install it or set MAXMIND_ACCOUNT_ID and MAXMIND_LICENSE_KEY instead")
		}
		if err != nil {
			return errors.New("geoipupdate failed; check credentials, config and network")
		}
		return nil
	}
	id, err := strconv.Atoi(u.AccountID)
	if err != nil || id <= 0 || u.LicenseKey == "" || strings.ContainsAny(u.LicenseKey, " \t\r\n\x00") {
		return errors.New("valid MAXMIND_ACCOUNT_ID and MAXMIND_LICENSE_KEY are required")
	}
	origin, err := url.Parse(maxmindURL)
	if err != nil {
		return err
	}
	c, err := client.New(id, u.LicenseKey, client.WithEndpoint(maxmindURL), client.WithHTTPClient(downloadClient(u.Client, origin, u.LicenseKey)))
	if err != nil {
		return errors.New("invalid MaxMind credentials")
	}
	for _, edition := range []string{"GeoLite2-City", "GeoLite2-ASN"} {
		for attempt := 1; ; attempt++ {
			retry, err := downloadMaxMindEdition(ctx, c, edition, dir)
			if err == nil {
				break
			}
			if !retry || attempt == maxmindAttempts {
				return fmt.Errorf("%s: %w", edition, err)
			}
			select {
			case <-ctx.Done():
				return fmt.Errorf("%s: %w", edition, err)
			case <-time.After(maxmindRetryDelay):
			}
		}
	}
	return nil
}

func downloadMaxMindEdition(ctx context.Context, c client.Client, edition, dir string) (retry bool, err error) {
	path := filepath.Join(dir, edition+".mmdb")
	current, err := fileMD5(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	response, err := c.Download(ctx, edition, current)
	if err != nil {
		return maxmindError(err)
	}
	defer response.Reader.Close()
	if !response.UpdateAvailable {
		return false, nil
	}
	f, err := os.CreateTemp(dir, ".maxmind-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(f.Name())
	hash := md5.New()
	n, err := io.Copy(io.MultiWriter(f, hash), io.LimitReader(response.Reader, maxmindLimit+1))
	if err == nil {
		err = f.Chmod(0644)
	}
	if ce := f.Close(); err != nil || ce != nil {
		return true, errors.New("MaxMind download was interrupted or could not be written")
	}
	if n > maxmindLimit {
		return false, errors.New("database exceeds size limit")
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), response.MD5) {
		return true, errors.New("MaxMind download does not match its published checksum")
	}
	return false, os.Rename(f.Name(), path)
}

// maxmindError explains a failure without the upstream text, which can contain
// signed URLs, and reports whether trying again could help.
func maxmindError(err error) (retry bool, _ error) {
	var status client.HTTPError
	if !errors.As(err, &status) {
		return true, errors.New("MaxMind download failed; check the network connection")
	}
	switch status.StatusCode {
	case http.StatusUnauthorized:
		return false, errors.New("MaxMind rejected the credentials; check MAXMIND_ACCOUNT_ID and MAXMIND_LICENSE_KEY")
	case http.StatusForbidden:
		return false, errors.New("the MaxMind account has no access to this database; check its GeoLite2 permissions")
	case http.StatusTooManyRequests:
		return false, errors.New("MaxMind daily download limit reached; try again later")
	}
	return status.StatusCode >= 500, fmt.Errorf("MaxMind returned HTTP %d", status.StatusCode)
}

func fileMD5(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hash := md5.New()
	if _, err := io.Copy(hash, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
