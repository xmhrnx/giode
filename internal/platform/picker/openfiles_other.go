//go:build !windows && !darwin && !android && !js

package picker

import (
	"io"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// OpenFiles: Linux uses Gio's explorer.
func OpenFiles(h platform.Host, exts []string, multiple bool) ([]io.ReadCloser, error) {
	return nil, ErrUseFallback
}
