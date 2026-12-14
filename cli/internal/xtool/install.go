package xtool

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/xmhrnx/giode/v2/cli/internal/toolinstall"
)

// Pin the AppImage and the two archives its SDK builder fetches. Keep the
// toolset and macros versions in sync with xtool's SDKBuilder.swift.
const Version = "2.0.0-beta.2"

var artifacts = []struct {
	url, amd64, arm64 string
}{
	{
		"xtool/releases/download/" + Version + "/xtool-%s.AppImage",
		"512fce299d48b0c59e7bd32787a07ecd018d61a529ed17757b9019d709a667fd",
		"954da46b983f87596bf8500365b2b5458b27d5394f95c6ec579423bb690ec910",
	},
	{
		"darwin-tools-linux-llvm/releases/download/v1.2.0/toolset-%s.tar.gz",
		"652499a83fb316b0c13fb9f0caa83b7f6a8718b9b278fe7809b596e68e0b12e3",
		"6ceb294f6412afb06c9e40392676c35857988153bf61081a29bca5c5878c2449",
	},
	{
		"OpenAppleMacros/releases/download/v1.4.1/OpenAppleMacrosServer-%s.tar.gz",
		"2d80c922d0873dd8b0a85e19d10bd7f42a1aea3db3a85f7b6edf56fe9b687a21",
		"c57bfabd6236b499998ec9c1f9e4017b014d925253fbc4aec20321a3f78c3f66",
	},
}

// Install builds a private SDK from the user's Xcode archive. xtool sdk
// build needs neither FUSE nor an Apple Developer login. Unlike sdk install,
// it never replaces the user's existing Swift SDK.
func Install(dir, xcode string, output io.Writer) error {
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	if arch == "" || runtime.GOOS != "linux" {
		return fmt.Errorf("xtool needs Linux or WSL 2 on amd64 or arm64")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(dir, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	var paths []string
	for _, asset := range artifacts {
		url := "https://github.com/xtool-org/" + fmt.Sprintf(asset.url, arch)
		sum := asset.amd64
		if runtime.GOARCH == "arm64" {
			sum = asset.arm64
		}
		path := filepath.Join(stage, filepath.Base(url))
		if err := toolinstall.Download(url, path, "sha256:"+sum, output); err != nil {
			return err
		}
		paths = append(paths, path)
	}
	if err := os.Chmod(paths[0], 0755); err != nil {
		return err
	}
	cmd := exec.Command(paths[0], "--appimage-extract-and-run", "sdk", "build", xcode, stage)
	cmd.Env = append(os.Environ(), "XTL_TOOLSET_TARBALL="+paths[1], "XTL_OAM_TARBALL="+paths[2])
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("xtool sdk build: %w", err)
	}
	sdk, err := Open(filepath.Join(stage, Bundle))
	if err != nil {
		return err
	}
	if err := sdk.Check(); err != nil {
		return err
	}
	if err := os.Rename(paths[0], filepath.Join(dir, "xtool-"+Version+".AppImage")); err != nil {
		return err
	}
	return os.Rename(sdk.Root, filepath.Join(dir, Bundle))
}
