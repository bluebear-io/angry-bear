// Package web embeds the console's web build.
package web

import "embed"

// Dist holds the built console under dist/. Only .gitkeep is committed; the
// build fills the rest.
//
//go:embed all:dist
var Dist embed.FS
