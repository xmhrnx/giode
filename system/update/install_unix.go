//go:build (linux && !android) || (darwin && !ios)

package update

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func install(target, download, kind string) error {
	switch {
	case runtime.GOOS == "linux" && (kind == "binary" || kind == "appimage"):
		if err := replaceFile(target, download); err != nil {
			return err
		}
		return restart(target)
	case runtime.GOOS == "darwin" && kind == "app.zip":
		if !strings.HasSuffix(target, ".app") {
			return fmt.Errorf("update: %s isn't in an app bundle", target)
		}
		tmp, err := sameDirTemp(target)
		if err != nil {
			return fmt.Errorf("update: %w", err)
		}
		defer os.RemoveAll(tmp)
		app, err := unzipApp(download, tmp)
		if err != nil {
			return err
		}
		os.RemoveAll(target + ".old")
		if err := os.Rename(target, target+".old"); err != nil {
			return fmt.Errorf("update: %w", err)
		}
		if err := os.Rename(app, target); err != nil {
			os.Rename(target+".old", target)
			return fmt.Errorf("update: %w", err)
		}
		os.Remove(download)
		// restart exits, skipping the deferred call.
		os.RemoveAll(tmp)
		exe := filepath.Join(target, "Contents", "MacOS", filepath.Base(os.Args[0]))
		if _, err := os.Stat(exe); err != nil {
			// The program's name changed: take the bundle's only one.
			entries, _ := os.ReadDir(filepath.Join(target, "Contents", "MacOS"))
			if len(entries) != 1 {
				return fmt.Errorf("update: can't find the program in %s", target)
			}
			exe = filepath.Join(target, "Contents", "MacOS", entries[0].Name())
		}
		return restart(exe)
	}
	return fmt.Errorf("update: can't install a %q download on %s", kind, runtime.GOOS)
}

// unzipApp extracts a zipped .app into dir and returns its path,
// keeping permissions and symlinks (frameworks use them).
func unzipApp(zipPath, dir string) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	defer r.Close()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// Writing through root keeps every entry in dir, even past links that
	// lead out of it only together.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	app := ""
	for _, f := range r.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) {
			return "", fmt.Errorf("update: bad path %q in the archive", f.Name)
		}
		name = filepath.Clean(name)
		if top, _, _ := strings.Cut(filepath.ToSlash(name), "/"); strings.HasSuffix(top, ".app") {
			app = filepath.Join(dir, top)
		}
		mode := f.Mode()
		switch {
		case f.FileInfo().IsDir():
			if err := root.MkdirAll(name, 0o755); err != nil {
				return "", err
			}
			continue
		case mode&os.ModeSymlink != 0:
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			link, err := io.ReadAll(io.LimitReader(rc, 4096))
			rc.Close()
			if err != nil {
				return "", err
			}
			// A link may only point inside the bundle: one leading out
			// would let a later entry write anywhere through it.
			if !linkInside(dir, filepath.Join(dir, name), string(link)) {
				return "", fmt.Errorf("update: link %q in the archive points outside it", f.Name)
			}
			if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				return "", err
			}
			if err := root.Symlink(string(link), name); err != nil {
				return "", err
			}
			continue
		}
		if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return "", err
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		out, err := root.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm()|0o200)
		if err != nil {
			rc.Close()
			return "", err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return "", err
		}
	}
	if app == "" {
		return "", fmt.Errorf("update: the archive has no .app")
	}
	return app, nil
}

// linkInside reports whether a symlink at p with target link stays
// within dir.
func linkInside(dir, p, link string) bool {
	if link == "" || filepath.IsAbs(link) {
		return false
	}
	rel, err := filepath.Rel(dir, filepath.Join(filepath.Dir(p), link))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
