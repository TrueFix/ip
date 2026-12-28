package geo

import (
	"errors"
	"net/netip"
	"os"
	"slices"
	"strings"
)

// WriteList stores an address list as text, with one block on each line.
func WriteList(path string, blocks []netip.Prefix) error {
	var text strings.Builder
	for _, block := range mergeBlocks(blocks) {
		text.WriteString(block.String() + "\n")
	}
	return os.WriteFile(path, []byte(text.String()), 0644)
}

// ReadList returns the blocks of a stored address list.
func ReadList(path string) ([]netip.Prefix, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var blocks []netip.Prefix
	for line := range strings.Lines(string(text)) {
		block, err := netip.ParsePrefix(strings.TrimSuffix(line, "\n"))
		if err != nil {
			return nil, errors.New("invalid address list")
		}
		blocks = append(blocks, block.Masked())
	}
	if len(blocks) == 0 {
		return nil, errors.New("empty address list")
	}
	return blocks, nil
}

// mergeBlocks sorts blocks, IPv4 first, and reduces them to the fewest that
// cover the same addresses. It reuses the slice.
func mergeBlocks(blocks []netip.Prefix) []netip.Prefix {
	slices.SortFunc(blocks, netip.Prefix.Compare)
	merged := blocks[:0]
	for _, block := range blocks {
		// A block sorts after those that contain it.
		if n := len(merged); n > 0 && merged[n-1].Overlaps(block) {
			continue
		}
		merged = append(merged, block)
		for n := len(merged); n > 1 && merged[n-2].Bits() == merged[n-1].Bits(); n-- {
			both := netip.PrefixFrom(merged[n-1].Addr(), merged[n-1].Bits()-1).Masked()
			if !both.Contains(merged[n-2].Addr()) {
				break
			}
			merged = append(merged[:n-2], both)
		}
	}
	return merged
}

// security checks the address against each kind of loaded list.
func (r readers) security(ip netip.Addr) Security {
	return Security{Tor: listed(r.lists["tor"], ip), Relay: listed(r.lists["relay"], ip), Hosting: listed(r.lists["hosting"], ip)}
}

// listed reports whether ip is in one of the merged blocks, or nil when they
// have none of its address family and so say nothing about it.
func listed(blocks []netip.Prefix, ip netip.Addr) *bool {
	if len(blocks) == 0 || blocks[0].Addr().BitLen() > ip.BitLen() || blocks[len(blocks)-1].Addr().BitLen() < ip.BitLen() {
		return nil
	}
	next, found := slices.BinarySearchFunc(blocks, ip, func(b netip.Prefix, ip netip.Addr) int { return b.Addr().Compare(ip) })
	found = found || next > 0 && blocks[next-1].Contains(ip)
	return &found
}
