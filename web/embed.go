package web

import (
	"embed"
	"io/fs"
)

//go:embed all:bundle
var assets embed.FS

// Files is the embedded Vue distribution shared by Gin and Wails.
var Files, _ = fs.Sub(assets, "bundle")
