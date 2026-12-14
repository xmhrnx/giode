// Package xtool locates the macOS SDK and LLVM tools built by xtool 2.
// Go still builds the application. Clang compiles its cgo and Objective-C code.
package xtool

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	Bundle = "darwin.xtoolsdk"
	WSL    = "Install Go and the Linux Giode CLI inside WSL 2, then run " +
		"giode doctor install macos and giode build macos there."
)

var ErrClang = errors.New("clang is missing from PATH")
var ErrMissing = errors.New("no xtool 2 Darwin SDK found")

// SDK contains the paths needed by the compiler and bundle builder.
type SDK struct {
	Root, Sysroot, Resources, Bin, Clang string
}

// ManagedDir keeps Giode's SDK separate from xtool's own installation.
func ManagedDir() (string, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "giode", "xtool"), nil
}

// Find accepts an explicit bundle, Giode's installation, or xtool 2's default.
func Find() (*SDK, error) {
	if runtime.GOOS == "windows" {
		return nil, errors.New(WSL)
	}
	if runtime.GOOS != "linux" {
		return nil, errors.New("xtool cross-builds require Linux or WSL 2")
	}
	if root := os.Getenv("GIODE_XTOOL_SDK"); root != "" {
		if !filepath.IsAbs(root) {
			return nil, errors.New("GIODE_XTOOL_SDK must be an absolute path to darwin.xtoolsdk")
		}
		return Open(root)
	}
	dir, err := ManagedDir()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	for _, base := range []string{dir, filepath.Join(home, ".config", "xtool")} {
		root := filepath.Join(base, Bundle)
		if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
			return Open(root)
		}
	}
	return nil, ErrMissing
}

// Open checks the files used for both architectures, including the Darwin
// runtime that a Linux installation of clang does not provide.
func Open(root string) (*SDK, error) {
	s := &SDK{Root: root, Bin: filepath.Join(root, "toolset", "bin")}
	var err error
	for _, name := range []string{"ld64.lld", "lipo"} {
		if _, err := exec.LookPath(filepath.Join(s.Bin, name)); err != nil {
			return nil, fmt.Errorf("xtool %s: %w", name, err)
		}
	}
	dev := filepath.Join(root, "Xcode.app", "Contents", "Developer")
	sdks := filepath.Join(dev, "Platforms", "MacOSX.platform", "Developer", "SDKs")
	s.Sysroot, err = locate(sdks, "MacOSX", ".sdk", "usr/lib/libSystem.tbd")
	if err != nil {
		return nil, err
	}
	resources := filepath.Join(dev, "Toolchains", "XcodeDefault.xctoolchain", "usr", "lib", "clang")
	s.Resources, err = locate(resources, "", "", "lib/darwin/libclang_rt.osx.a")
	if err != nil {
		return nil, err
	}
	s.Clang, err = exec.LookPath("clang")
	if err != nil {
		return nil, ErrClang
	}
	return s, nil
}

// Xcode has versioned directories and, in some distributions, an unversioned symlink.
func locate(dir, prefix, suffix, file string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		p := filepath.Join(dir, name)
		if st, err := os.Stat(filepath.Join(p, file)); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("xtool SDK is missing %s under %s", file, dir)
}

func (s *SDK) flags(arch string, minOS int) ([]string, error) {
	switch arch {
	case "amd64":
		arch = "x86_64"
	case "arm64":
	default:
		return nil, fmt.Errorf("unsupported macOS architecture %q: use arm64 or amd64", arch)
	}
	// -B selects xtool's ld64.lld. Naming the linker by absolute path
	// makes some Linux clang versions pass legacy Darwin platform flags.
	return []string{
		fmt.Sprintf("--target=%s-apple-macos%d.0", arch, minOS),
		"-isysroot", s.Sysroot, "-resource-dir", s.Resources,
		"-B" + s.Bin, "-fuse-ld=lld", "-Qunused-arguments",
	}, nil
}

// Env returns the Go compiler settings for a single slice of the bundle.
func (s *SDK) Env(arch string, minOS int) ([]string, error) {
	flags, err := s.flags(arch, minOS)
	if err != nil {
		return nil, err
	}
	// Go splits CC and CXX as quoted argument lists, without a shell.
	args := append([]string{s.Clang}, flags...)
	for i, arg := range args {
		switch {
		case !strings.ContainsAny(arg, " \t\r\n'\""):
			continue
		case !strings.Contains(arg, `"`):
			args[i] = `"` + arg + `"`
		case !strings.Contains(arg, "'"):
			args[i] = "'" + arg + "'"
		default:
			return nil, fmt.Errorf("cannot quote compiler argument %q for Go", arg)
		}
	}
	cc := strings.Join(args, " ")
	return []string{"CC=" + cc, "CXX=" + cc + " --driver-mode=g++", "SDKROOT=" + s.Sysroot}, nil
}

// Check links an Objective-C executable for each slice without running it.
func (s *SDK) Check() error {
	dir, err := os.MkdirTemp("", "giode-mac-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	for _, arch := range []string{"arm64", "amd64"} {
		args, err := s.flags(arch, 11)
		if err != nil {
			return err
		}
		// Match the Objective-C modules used by the Giode desktop host.
		args = append(args, "-x", "objective-c", "-fmodules", "-fobjc-arc",
			"-fmodules-cache-path="+filepath.Join(dir, "modules"), "-",
			"-framework", "AppKit", "-framework", "CoreFoundation", "-framework", "IOKit",
			"-lobjc", "-o", filepath.Join(dir, arch))
		cmd := exec.Command(s.Clang, args...)
		cmd.Stdin = strings.NewReader(`@import AppKit;
#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/pwr_mgt/IOPMLib.h>
int main(void) { return 0; }
`)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("xtool macOS %s compile check: %w\n%s", arch, err, out)
		}
	}
	return nil
}
