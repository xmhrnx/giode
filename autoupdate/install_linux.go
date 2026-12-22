//go:build !android

package autoupdate

import (
	"archive/tar"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func managed(target string) bool {
	if target == "" || os.Getenv("FLATPAK_ID") != "" || os.Getenv("SNAP") != "" || os.Getenv("SNAP_NAME") != "" {
		return true
	}
	for _, prefix := range []string{"/snap/", "/app/", "/nix/store/", "/var/lib/flatpak/", "/var/lib/snapd/"} {
		if strings.HasPrefix(target, prefix) {
			return true
		}
	}
	_, err := os.Stat("/.flatpak-info")
	return err == nil
}

func format(target string, c Config) string {
	if strings.HasPrefix(target, "/usr/") || strings.HasPrefix(target, "/opt/") {
		if _, err := os.Stat("/usr/bin/dpkg-query"); err == nil {
			return "deb"
		}
		if _, err := os.Stat("/usr/bin/rpm"); err == nil {
			return "rpm"
		}
	}
	if home, err := os.UserHomeDir(); err == nil && c.Repo == "goplay" && target == filepath.Join(home, ".local/opt/goplay/goplay") {
		return "run"
	}
	return "tar"
}

func install(ctx context.Context, c Config, r release, target, path string) error {
	switch filepath.Ext(path) {
	case ".run":
		if err := os.Chmod(path, 0700); err != nil {
			return err
		}
		return exec.CommandContext(ctx, path, "--install").Run()
	case ".deb", ".rpm":
		// Only upgrade the package that actually owns the running executable.
		// Leave privilege acquisition and dependency checks to the OS.
		pkg := strings.ToLower(c.Name)
		args := []string{"/usr/bin/dpkg", "--install", path}
		if filepath.Ext(path) == ".deb" {
			if format(target, c) == "tar" {
				return portableDeb(ctx, target, pkg, path)
			}
			owner, err := exec.CommandContext(ctx, "/usr/bin/dpkg-query", "-S", target).Output()
			if err != nil || strings.TrimSpace(string(owner)) != pkg+": "+target {
				return errors.New("unexpected Debian package owner")
			}
			metadata, err := exec.CommandContext(ctx, "/usr/bin/dpkg-deb", "--field", path, "Package").Output()
			if err != nil || strings.TrimSpace(string(metadata)) != pkg {
				return errors.New("unexpected Debian package")
			}
		} else {
			for _, query := range [][]string{{"-qf", target}, {"-qp", path}} {
				out, err := exec.CommandContext(ctx, "/usr/bin/rpm", append(query, "--qf", "%{NAME}")...).Output()
				if err != nil || string(out) != pkg {
					return errors.New("unexpected RPM package")
				}
			}
			args = []string{"/usr/bin/rpm", "--upgrade", path}
		}
		return exec.CommandContext(ctx, "/usr/bin/pkexec", args...).Run()
	default:
		return portable(c, target, path)
	}
}

func removeAfterExit(string) {}

// Extract a single regular executable from a verified DEB without
// running package scripts or publishing a partially unpacked program.
func portableDeb(ctx context.Context, target, name, path string) error {
	home, err := os.UserHomeDir()
	if err != nil || home == "/" || !strings.HasPrefix(target, filepath.Clean(home)+"/") || filepath.Base(target) != name {
		return errors.New("unexpected portable installation path")
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/dpkg-deb", "--fsys-tarfile", path)
	src, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	defer src.Close()
	tmp, err := os.CreateTemp(filepath.Dir(path), "binary-*")
	if err == nil {
		err = extractDeb(src, tmp, name)
		err = errors.Join(err, tmp.Close())
	}
	if err != nil {
		src.Close()
	}
	if err = errors.Join(err, cmd.Wait()); err != nil {
		return err
	}
	return replace(target, tmp.Name())
}

func extractDeb(src io.Reader, dst io.Writer, name string) error {
	tr := tar.NewReader(io.LimitReader(src, 4<<30))
	for {
		h, err := tr.Next()
		if err != nil {
			return err
		}
		if strings.TrimPrefix(h.Name, "./") != "usr/bin/"+name {
			continue
		}
		if h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > maxSize {
			return errors.New("unexpected package entry")
		}
		if _, err = io.Copy(dst, tr); err != nil {
			return err
		}
		_, err = io.Copy(io.Discard, src)
		return err
	}
}
