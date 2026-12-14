package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/cli/internal/config"
	"github.com/xmhrnx/giode/v2/cli/internal/xtool"
)

func TestXtoolNeedsXcode(t *testing.T) {
	if runtime.GOARCH != "arm64" && runtime.GOARCH != "amd64" {
		t.Skip("no AppImage for this host")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("GIODE_XTOOL_SDK", "")
	t.Setenv("GIODE_XCODE", "")
	setup := toolSetup{yes: true}
	if err := setup.installXtool(); err == nil || !strings.Contains(err.Error(), "GIODE_XCODE") {
		t.Fatalf("noninteractive install without Xcode: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "giode")); !os.IsNotExist(err) {
		t.Fatal("download attempted before Xcode was provided")
	}
}

func TestXtoolTargets(t *testing.T) {
	if runtime.GOARCH != "arm64" && runtime.GOARCH != "amd64" {
		t.Skip("no AppImage for this host")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("GIODE_XTOOL_SDK", "")
	t.Setenv("PATH", home)
	t.Setenv("GIODE_XCODE", "")
	c := &config.Config{Dir: home, App: config.App{Platforms: []string{"macos"}}}
	if targets, _ := buildableTargets(c, false); len(targets) != 0 {
		t.Fatalf("without SDK: %v", targets)
	}
	root := filepath.Join(home, ".config", "xtool", xtool.Bundle)
	dev := filepath.Join(root, "Xcode.app", "Contents", "Developer")
	touch := func(name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tool := range []string{"lipo", "ld64.lld"} {
		touch(filepath.Join(root, "toolset", "bin", tool), "")
	}
	touch(filepath.Join(dev, "Platforms/MacOSX.platform/Developer/SDKs/MacOSX27.1.sdk/usr/lib/libSystem.tbd"), "")
	touch(filepath.Join(dev, "Toolchains/XcodeDefault.xctoolchain/usr/lib/clang/20/lib/darwin/libclang_rt.osx.a"), "")
	if checkXtool().ok {
		t.Fatal("SDK accepted without clang")
	}
	touch(filepath.Join(home, "clang"), "#!/bin/sh\necho \"$@\" >> \"$HOME/probes\"\n")
	if err := cmdInstall([]string{"macos"}, true); err != nil {
		t.Fatal(err)
	}
	probes, err := os.ReadFile(filepath.Join(home, "probes"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"arm64-apple-macos", "x86_64-apple-macos", "-framework AppKit", "-framework CoreFoundation", "-framework IOKit", "-fmodules", "-fobjc-arc", "-lobjc", "-fuse-ld=lld"} {
		if !strings.Contains(string(probes), want) {
			t.Errorf("missing %q in %s", want, probes)
		}
	}
	if !checkXtool().ok {
		t.Fatal("doctor did not find SDK")
	}
	if targets, _ := buildableTargets(c, false); !slices.Equal(targets, []string{"macos"}) {
		t.Fatalf("targets %v", targets)
	}
	if targets, _ := buildableTargets(c, true); len(targets) != 0 {
		t.Fatalf("release targets %v", targets)
	}
	if _, err := gogioOptions(c, "macos", buildOpts{release: true}); err == nil {
		t.Fatal("allowed cross signing")
	}
	if _, err := gogioOptions(c, "ios", buildOpts{}); err == nil {
		t.Fatal("enabled iOS builds")
	}
	g, err := gogioOptions(c, "macos", buildOpts{})
	if err != nil || g.MacSDK == nil || g.MacSDK.Root != root {
		t.Fatalf("macOS options: %v %v", g.MacSDK, err)
	}
	t.Setenv("GIODE_XTOOL_SDK", filepath.Join(home, "wrong"))
	if checkXtool().ok {
		t.Fatal("ignored invalid explicit SDK")
	}
}
