package site

import "embed"

// Templates and global assets are compiled into the binary so a build needs
// nothing but the widgets themselves on disk. Go's embed only sees files at or
// below this package directory, which is why both live here rather than at the
// repo root.
//
//go:embed templates/*.tmpl
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS
