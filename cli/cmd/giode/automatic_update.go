package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xmhrnx/giode/autoupdate"
)

// Only release archives set main.version. Leave local go install builds,
// CI toolchain pins, the language server and machine-readable output alone.
func automaticUpdate(command string) {
	if version == "" || os.Getenv("CI") != "" || os.Getenv("GIODE_NO_UPDATE") != "" {
		return
	}
	switch command {
	case "self-update", "lsp", "manifest", "installer-script":
		return
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "giode")
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	stamp := filepath.Join(dir, "last-cli-check")
	if info, err := os.Stat(stamp); err == nil {
		age := time.Since(info.ModTime())
		if age >= 0 && age < 6*time.Hour {
			return
		}
		if os.Remove(stamp) != nil {
			return
		}
	}
	// CLI invocations can overlap (especially in builds).
	f, err := os.OpenFile(stamp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	f.Close()
	cfg := autoupdate.Config{
		Repo: "giode", Name: "giode", Version: version,
		Notify: func(msg string) { fmt.Fprintln(os.Stderr, "giode:", msg) },
	}
	if _, err = cfg.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "giode update:", err)
	}
}
