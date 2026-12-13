// Package web holds the HTML views, embedded into the binary.
package web

import "embed"

//go:embed views
var Views embed.FS
