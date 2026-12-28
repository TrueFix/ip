// Package docsite embeds the documentation website built from site/.
package docsite

import (
	"embed"
	"io/fs"
)

// The build directory holds only .gitkeep until "make site" has run, so Go
// builds and tests do not need Node.js.
//
//go:embed all:build
var embedded embed.FS

// Files returns the built website, or nil when it was not built.
func Files() fs.FS {
	files, err := fs.Sub(embedded, "build")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(files, "index.html"); err != nil {
		return nil
	}
	return files
}
