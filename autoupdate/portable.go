//go:build (linux && !android) || (darwin && !ios) || windows

package autoupdate

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"debug/buildinfo"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Extract only the expected executable. Never expand archive paths into
// the installation directory, or follow symlinks supplied by an archive.
func portable(c Config, target, path string) error {
	name := c.Name
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if !strings.EqualFold(filepath.Base(target), name) && !(runtime.GOOS == "windows" && strings.EqualFold(filepath.Base(target), c.Name+"-"+runtime.GOARCH+".exe")) {
		return errors.New("unexpected executable name")
	}
	if strings.HasSuffix(path, ".exe") {
		return replace(target, path)
	}
	if strings.HasSuffix(path, ".zip") {
		z, err := zip.OpenReader(path)
		if err != nil {
			return err
		}
		defer z.Close()
		for _, f := range z.File {
			if f.Mode().IsRegular() && strings.EqualFold(filepath.Base(f.Name), name) {
				src, err := f.Open()
				if err != nil {
					return err
				}
				defer src.Close()
				return stageBinary(target, src)
			}
		}
	} else {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gz.Close()
		tr := tar.NewReader(io.LimitReader(gz, 4<<30))
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if h.Typeflag == tar.TypeReg && strings.EqualFold(filepath.Base(h.Name), name) {
				return stageBinary(target, tr)
			}
		}
	}
	return errors.New("missing executable in release archive")
}

func replace(target, path string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	return stageBinary(target, src)
}

func stageBinary(target string, src io.Reader) error {
	f, err := os.CreateTemp(filepath.Dir(target), ".update-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	n, err := io.Copy(f, io.LimitReader(src, maxSize+1))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n == 0 || n > maxSize {
		return errors.New("bad executable size")
	}
	old, err := buildinfo.ReadFile(target)
	if err != nil {
		return err
	}
	next, err := buildinfo.ReadFile(f.Name())
	if err != nil {
		return err
	}
	if old.Path != next.Path || old.Main.Path != next.Main.Path {
		return errors.New("application identity changed")
	}
	settings := map[string]string{}
	for _, s := range next.Settings {
		settings[s.Key] = s.Value
	}
	if settings["GOOS"] != runtime.GOOS || settings["GOARCH"] != runtime.GOARCH {
		return errors.New("wrong binary platform")
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	if err = os.Chmod(f.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return os.Rename(f.Name(), target)
	}
	// Windows permits renaming the running file but not overwriting it.
	backup := f.Name() + ".previous"
	if err = os.Rename(target, backup); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), target); err != nil {
		return errors.Join(err, os.Rename(backup, target))
	}
	removeAfterExit(backup)
	return nil
}
