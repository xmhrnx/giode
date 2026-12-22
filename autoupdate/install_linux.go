//go:build !android

package autoupdate

import (
	"context"
	"errors"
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
