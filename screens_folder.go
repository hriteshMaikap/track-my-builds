//go:build !screens

package main

import (
	"io/fs"
	"os"
)

// screens reads the built screens from the project folder.
func screens() (fs.FS, error) { return os.DirFS("web/dist"), nil }
