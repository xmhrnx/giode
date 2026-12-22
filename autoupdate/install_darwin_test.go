//go:build !ios

package autoupdate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the same disk image and bundle layout as the public release.
// Both the installed app and the replacement live under t.TempDir.
func TestMacUpdate(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	command := func(name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", name, err, out)
		}
	}
	makeBundle := func(parent, version string) string {
		app := filepath.Join(parent, "Coffer.app")
		exe := filepath.Join(app, "Contents", "MacOS", "Coffer")
		if err := os.MkdirAll(filepath.Dir(exe), 0755); err != nil {
			t.Fatal(err)
		}
		command("/bin/cp", executable, exe)
		info := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>app.coffer</string>
<key>CFBundleExecutable</key><string>Coffer</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>` + version + `</string>
</dict></plist>`
		if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(info), 0644); err != nil {
			t.Fatal(err)
		}
		command("/usr/bin/codesign", "--force", "--sign", "-", "--identifier", "app.coffer", app)
		return app
	}
	old := makeBundle(dir, "1.0.0")
	source := filepath.Join(dir, "image")
	makeBundle(source, "1.1.0")
	dmg := filepath.Join(dir, "Coffer.dmg")
	command("/usr/bin/hdiutil", "create", "-srcfolder", source, "-volname", "Coffer", "-format", "UDZO", dmg)
	exe := filepath.Join(old, "Contents", "MacOS", "Coffer")
	cfg := Config{Name: "Coffer", Repo: "coffer"}
	verify := func(version string) {
		t.Helper()
		command("/usr/bin/codesign", "--verify", "--strict", old)
		out, err := exec.Command("/usr/bin/plutil", "-extract", "CFBundleShortVersionString", "raw", "-o", "-", filepath.Join(old, "Contents", "Info.plist")).Output()
		if err != nil || strings.TrimSpace(string(out)) != version {
			t.Fatal(version, string(out), err)
		}
	}
	if err := install(t.Context(), cfg, release{Tag: "v1.2.0"}, exe, dmg); err == nil || !strings.Contains(err.Error(), "unexpected bundle version") {
		t.Fatal("expected version mismatch", err)
	}
	verify("1.0.0")
	if err := install(t.Context(), cfg, release{Tag: "v1.1.0"}, exe, dmg); err != nil {
		t.Fatal(err)
	}
	verify("1.1.0")
}
