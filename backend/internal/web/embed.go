// Package web embeds compiled frontend static assets into the Go binary.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var rawDist embed.FS

// DistFS returns the embedded frontend build directory rooted at dist/.
func DistFS() (fs.FS, error) {
	return fs.Sub(rawDist, "dist")
}

// HasBuiltAssets reports whether compiled frontend assets (index.html) are embedded.
func HasBuiltAssets(fsys fs.FS) bool {
	if fsys == nil {
		return false
	}
	info, err := fs.Stat(fsys, "index.html")
	return err == nil && !info.IsDir()
}
