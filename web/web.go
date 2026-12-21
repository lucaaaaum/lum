// Package web holds lum's web interface, built into the binary so a single
// file serves both the interface and the API.
package web

import (
	"embed"
	"io/fs"
)

// The build writes the interface to build/site, beside a placeholder that
// keeps build/ in the repository, so lum compiles before the interface is
// built.
//
//go:embed all:build
var build embed.FS

// Files is the built interface, empty when it was not built.
func Files() fs.FS {
	site, err := fs.Sub(build, "build/site")
	if err != nil {
		panic(err)
	}
	return site
}
