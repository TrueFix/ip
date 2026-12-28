package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/TrueFix/myip/internal/geo"
	"github.com/TrueFix/myip/internal/inventory"
)

const (
	listAttempts  = 2
	listTimeout   = time.Minute // For each attempt.
	listsTimeout  = 3 * time.Minute
	listLimit     = 64 << 20
	minListBlocks = 100
)

// Microsoft renames its file every week, so the link comes from its web page.
var azureFile = regexp.MustCompile(`https://download\.microsoft\.com/download/[\w/.-]+/ServiceTags_Public_\d{8}\.json`)

// downloadLists stages the address lists and returns the names of those it has.
// They only add detail, so a list that cannot be updated keeps its published
// copy, or else is left out until the next run. It never fails the update.
func (u *Updater) downloadLists(ctx context.Context, stage string) ([]string, error) {
	dir := filepath.Join(stage, "lists")
	if err := os.Mkdir(dir, 0755); err != nil {
		return nil, err
	}
	all, cancel := context.WithTimeout(ctx, listsTimeout)
	defer cancel()
	var names, files []string
	for _, list := range inventory.Lists {
		path := filepath.Join(stage, filepath.FromSlash(list.Path))
		err := u.downloadList(all, list.Provider, path)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil && !u.reuse(ctx, path, err) {
			slog.Warn("address list unavailable; continuing without it", "list", list.Provider, "error", err)
			_ = os.Remove(path)
			continue
		}
		names, files = append(names, list.Provider), append(files, filepath.Base(path))
	}
	return names, syncFiles(dir, files...)
}

func (u *Updater) downloadList(ctx context.Context, name, path string) error {
	for attempt := 1; ; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, listTimeout)
		err := u.fetchList(attemptCtx, name, path)
		cancel()
		if err == nil || attempt == listAttempts || ctx.Err() != nil {
			return err
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
}

func (u *Updater) fetchList(ctx context.Context, name, path string) error {
	endpoint := inventory.ListURLs[name]
	if name == "azure" {
		if err := u.fetch(ctx, endpoint, path, false, listLimit); err != nil {
			return err
		}
		page, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		if endpoint = azureFile.FindString(string(page)); endpoint == "" {
			return errors.New("the download page has no link to the list")
		}
	}
	if err := u.fetch(ctx, endpoint, path, false, listLimit); err != nil {
		return err
	}
	// An unmodified list was copied from the published snapshot, already parsed.
	if u.tracking.transfers[u.tracking.relative(path)].Action == "not_modified" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	blocks, err := parseList(data)
	if err != nil {
		return err
	}
	return geo.WriteList(path, blocks)
}

// parseList returns the address blocks in the first column of a text or CSV
// file, or anywhere in a JSON file. Error pages, truncated files and blocks no
// operator could own are rejected rather than used to label addresses.
func parseList(data []byte) ([]netip.Prefix, error) {
	var blocks []netip.Prefix
	if data = bytes.TrimSpace(data); bytes.HasPrefix(data, []byte("{")) {
		var document any
		if err := json.Unmarshal(data, &document); err != nil {
			return nil, errors.New("invalid address list")
		}
		blocks = jsonBlocks(document, nil)
	} else {
		for line := range strings.Lines(string(data)) {
			field, _, _ := strings.Cut(line, ",")
			field = strings.TrimSpace(field)
			if block, err := netip.ParsePrefix(field); err == nil {
				blocks = append(blocks, block.Masked())
			} else if ip, err := netip.ParseAddr(field); err == nil && ip.Zone() == "" {
				blocks = append(blocks, netip.PrefixFrom(ip, ip.BitLen()))
			}
		}
	}
	if len(blocks) < minListBlocks {
		return nil, fmt.Errorf("address list has only %d entries", len(blocks))
	}
	for _, block := range blocks {
		if block.Bits() < 8 || block.Addr().Is6() && block.Bits() < 16 {
			return nil, fmt.Errorf("address list contains implausible block %s", block)
		}
	}
	return blocks, nil
}

func jsonBlocks(value any, blocks []netip.Prefix) []netip.Prefix {
	switch value := value.(type) {
	case string:
		if block, err := netip.ParsePrefix(value); err == nil {
			blocks = append(blocks, block.Masked())
		}
	case []any:
		for _, v := range value {
			blocks = jsonBlocks(v, blocks)
		}
	case map[string]any:
		for _, v := range value {
			blocks = jsonBlocks(v, blocks)
		}
	}
	return blocks
}
