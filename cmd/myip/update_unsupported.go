//go:build mips || mipsle || mips64 || mips64le || ppc64

package main

import (
	"context"
	"errors"
)

// The updater's SQLite driver does not support these architectures.
func updateDatabases(context.Context) error {
	return errors.New("this platform cannot download databases; provide them in DATA_DIR")
}
