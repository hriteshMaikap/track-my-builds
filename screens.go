//go:build screens

package main

import (
	"embed"
	"io/fs"
)

// The built screens are packed into the program, so that it needs no other
// files. start.sh builds it this way, with "-tags screens". Without the tag,
// the Go code builds and tests before the screens exist: see screens_folder.go.
//
//go:embed all:web/dist
var packed embed.FS

func screens() (fs.FS, error) { return fs.Sub(packed, "web/dist") }
