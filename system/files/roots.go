//go:build !js

package files

import (
	"os"
	"path/filepath"

	"gioui.org/app"
)

func dataRoot() (string, error) { return app.DataDir() }
func cacheRoot() (string, error) {
	if dir, err := os.UserCacheDir(); err == nil {
		return dir, nil
	}
	root, err := dataRoot()
	return filepath.Join(root, "cache"), err
}
