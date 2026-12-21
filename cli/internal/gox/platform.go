package gox

import (
	"path/filepath"
	"runtime"
	"strings"
)

// PlatformFile reports the exact Giode platform of a reserved basename or
// alias suffix. Leave ordinary _GOOS and _GOARCH suffixes to the Go tool.
func PlatformFile(name string) string {
	ext := filepath.Ext(name)
	if ext != ".go" && ext != Ext {
		return ""
	}
	stem := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(name), ext), "_test")
	switch stem {
	case "ios", "android", "windows", "linux", "darwin", "js":
		return stem
	case "macos":
		return "darwin"
	case "web":
		return "js"
	}
	switch {
	case strings.HasSuffix(stem, "_web"):
		return "js"
	case strings.HasSuffix(stem, "_macos"):
		return "darwin"
	}
	return ""
}

func matchesPlatform(name, goos string) bool {
	if goos == "" {
		goos = runtime.GOOS
	}
	if platform := PlatformFile(name); platform != "" {
		return platform == goos
	}
	// Before translating a GOX file or reading its component signatures,
	// skip foreign OS suffixes. Go itself handles architecture and build tags.
	stem := strings.TrimSuffix(strings.TrimSuffix(name, filepath.Ext(name)), "_test")
	parts := strings.Split(stem, "_")
	if len(parts) > 1 && knownArch[parts[len(parts)-1]] {
		parts = parts[:len(parts)-1]
	}
	os := parts[len(parts)-1]
	return len(parts) == 1 || !knownOS[os] || os == goos ||
		(os == "linux" && goos == "android") || (os == "darwin" && goos == "ios") || (os == "solaris" && goos == "illumos")
}
