package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/cli/internal/xtool"
)

func checkXtool() check {
	c := check{
		area: "macOS cross-build (optional)", name: "xtool Darwin SDK", optional: true,
		fix: "Run giode doctor install macos with your Xcode.xip from Apple.",
	}
	if runtime.GOOS == "windows" {
		c.detail = "available via WSL 2"
		c.fix = xtool.WSL
		return c
	}
	sdk, err := xtool.Find()
	if err != nil {
		c.detail = err.Error()
		return c
	}
	c.ok, c.detail = true, sdk.Sysroot
	return c
}

func (in *toolSetup) installXtool() error {
	if runtime.GOOS == "windows" {
		return errors.New(xtool.WSL)
	}
	if runtime.GOOS != "linux" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		return errors.New("xtool needs Linux or WSL 2 on amd64 or arm64")
	}
	sdk, err := xtool.Find()
	if errors.Is(err, xtool.ErrClang) {
		if err := in.installClang(); err != nil {
			return err
		}
		sdk, err = xtool.Find()
	}
	if err == nil {
		if err := sdk.Check(); err != nil {
			return err
		}
		fmt.Println("  ✓ xtool macOS SDK:", sdk.Sysroot)
		return nil
	}
	if !errors.Is(err, xtool.ErrMissing) {
		return err
	}

	dir, err := xtool.ManagedDir()
	if err != nil {
		return err
	}
	xcode, err := in.xcodeSource()
	if err != nil {
		return err
	}
	if _, err := exec.LookPath("clang"); err != nil {
		if err := in.installClang(); err != nil {
			return err
		}
	}
	fmt.Printf("  xtool %s and its tools (~125 MB) will extract the SDK into %s.\n", xtool.Version, dir)
	fmt.Println("  Allow several GB for Xcode.")
	if ok, err := in.confirm("Download xtool and prepare the macOS SDK?"); err != nil {
		return err
	} else if !ok {
		return errors.New("skipped")
	}
	if err := xtool.Install(dir, xcode, os.Stdout); err != nil {
		return err
	}
	fmt.Println("  ✓ xtool macOS SDK for unsigned apps (arm64 and amd64)")
	return nil
}

func (in *toolSetup) xcodeSource() (string, error) {
	var err error
	xcode := os.Getenv("GIODE_XCODE")
	if xcode == "" {
		fmt.Println("  Download Xcode.xip from https://developer.apple.com/download/all/?q=Xcode")
		if in.yes || in.term == nil || in.term.Raw == nil {
			return "", errors.New("set GIODE_XCODE to your Xcode.xip or Xcode.app path and rerun giode doctor install macos")
		}
		xcode, err = in.term.Input("Path to Xcode.xip or Xcode.app:", "", nil)
		if err != nil {
			return "", err
		}
	}
	if strings.HasPrefix(xcode, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		xcode = filepath.Join(home, xcode[2:])
	}
	if xcode == "" {
		return "", errors.New("an Xcode.xip or Xcode.app path is required")
	}
	xcode, err = filepath.Abs(xcode)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(xcode); err != nil {
		return "", err
	}
	return xcode, nil
}

func (in *toolSetup) installClang() error {
	for _, pm := range linuxPackages {
		if _, err := exec.LookPath(pm.tool); err != nil {
			continue
		}
		args := append(slices.Clone(pm.install), "clang")
		cmd, err := asRoot(args...)
		if err != nil {
			return err
		}
		return in.runAll("Install Clang for macOS cross-builds", [][]string{cmd})
	}
	return errors.New("install clang and rerun giode doctor install macos")
}
