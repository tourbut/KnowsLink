//go:build webui

// Package web holds the built web app for the relay binary. The Docker build runs `npm run build` first and builds
// the relay with -tags webui; a plain `go build` needs no web/dist and has no app (see noembed.go).
package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var dist embed.FS

// Dist returns the built app rooted at dist/.
func Dist() (fs.FS, error) {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil, err
	}
	return sub, nil
}
