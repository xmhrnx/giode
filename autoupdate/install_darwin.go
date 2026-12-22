//go:build !ios

package autoupdate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func bundle(target string) string { return filepath.Dir(filepath.Dir(filepath.Dir(target))) }
func managed(target string) bool {
	if target == "" || os.Getenv("APP_SANDBOX_CONTAINER_ID") != "" || strings.Contains(os.Getenv("HOME"), "/Library/Containers/") {
		return true
	}
	if !strings.HasSuffix(bundle(target), ".app") {
		return false
	}
	_, err := os.Stat(filepath.Join(bundle(target), "Contents", "_MASReceipt"))
	return !os.IsNotExist(err)
}

func format(string, Config) string { return "dmg" }
func install(ctx context.Context, c Config, r release, target, path string) error {
	if c.Repo == "giode" {
		return portable(c, target, path)
	}
	app := bundle(target)
	if !strings.HasSuffix(app, ".app") || filepath.Dir(target) != filepath.Join(app, "Contents/MacOS") {
		return errors.New("expected an installed app bundle")
	}
	staging, err := os.MkdirTemp(filepath.Dir(app), ".update-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	mount := filepath.Join(staging, "image")
	if err = os.Mkdir(mount, 0700); err != nil {
		return err
	}
	if filepath.Ext(path) == ".zip" {
		if err = exec.CommandContext(ctx, "/usr/bin/ditto", "-x", "-k", path, mount).Run(); err != nil {
			return err
		}
	} else {
		if err = exec.CommandContext(ctx, "/usr/bin/hdiutil", "attach", "-readonly", "-nobrowse", "-noautoopen", "-mountpoint", mount, path).Run(); err != nil {
			return err
		}
		defer func() {
			cleanup, stop := context.WithTimeout(context.Background(), 30*time.Second)
			defer stop()
			exec.CommandContext(cleanup, "/usr/bin/hdiutil", "detach", mount).Run()
		}()
	}
	src := filepath.Join(mount, c.Name+".app")
	if st, err := os.Lstat(src); err != nil || !st.IsDir() {
		return errors.New("missing app in disk image")
	}
	candidate := filepath.Join(staging, "next.app")
	if err = exec.CommandContext(ctx, "/usr/bin/ditto", src, candidate).Run(); err != nil {
		return err
	}
	// Check the installed bundle's designated requirement, not one supplied
	// by the download. Ad hoc signatures are tied to the previous build's hash.
	const sign = "/usr/bin/codesign"
	details, err := exec.CommandContext(ctx, sign, "-dv", "--verbose=4", app).CombinedOutput()
	if err != nil {
		return err
	}
	id, team := "", ""
	for line := range strings.SplitSeq(string(details), "\n") {
		if v, ok := strings.CutPrefix(line, "Identifier="); ok {
			id = v
		}
		if v, ok := strings.CutPrefix(line, "TeamIdentifier="); ok {
			team = v
		}
	}
	if id == "" || strings.ContainsAny(id, "\"\\") {
		return errors.New("missing signing identifier")
	}
	requirement := "=identifier \"" + id + "\""
	if team != "" && team != "not set" && validName.MatchString(team) {
		requirement += " and anchor apple generic and certificate leaf[subject.OU] = \"" + team + "\""
	} else if !strings.Contains(string(details), "Signature=adhoc") {
		return errors.New("unknown signing team")
	}
	if err = exec.CommandContext(ctx, sign, "--verify", "--deep", "--strict", "--all-architectures", "-R", requirement, candidate).Run(); err != nil {
		return err
	}
	v, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-extract", "CFBundleShortVersionString", "raw", "-o", "-", filepath.Join(candidate, "Contents/Info.plist")).Output()
	base, _ := version(r.Tag)
	if err != nil || "v"+strings.TrimSpace(string(v)) != base {
		return errors.New("unexpected bundle version")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return unix.RenamexNp(app, candidate, unix.RENAME_SWAP)
}

func removeAfterExit(string) {}
