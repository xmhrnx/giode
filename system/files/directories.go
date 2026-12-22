package files

import (
	"os"
	"path/filepath"

	"gioui.org/app"
	"github.com/xmhrnx/giode/v2/internal/platform/dirs"
)

func privateDir(base string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	name := app.ID
	if name == "" {
		name = filepath.Base(os.Args[0])
	}
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		name = "giode"
	}
	p := filepath.Join(base, name)
	return p, os.MkdirAll(p, 0700)
}

// DataDir is app-private data. On the web this is page-local scratch space.
// Use system/storage for browser persistence.
func DataDir() (string, error)      { return privateDir(dataRoot()) }
func CacheDir() (string, error)     { return privateDir(cacheRoot()) }
func TempDir() (string, error)      { return privateDir(os.TempDir(), nil) }
func DocumentsDir() (string, error) { return dirs.Documents() }
