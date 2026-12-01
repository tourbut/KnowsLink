//go:build !webui

package web

import (
	"errors"
	"io/fs"
)

// Dist reports that this binary was built without the web app (no -tags webui).
func Dist() (fs.FS, error) {
	return nil, errors.New("relay built without the web app; build with -tags webui after npm run build")
}
