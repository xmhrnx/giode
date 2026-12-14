// SPDX-License-Identifier: Unlicense OR MIT
//
// Derived from gioui.org/cmd/gogio (v0.10.3); see LICENSE in this directory.

package gogio

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMacInfoPlistVersion(t *testing.T) {
	t.Parallel()

	ver, err := parseSemver("1.2.3.4")
	if err != nil {
		t.Fatal(err)
	}
	var b macBuilder
	b.setInfo(&buildInfo{appID: "com.example.app", version: ver}, "app")

	for _, want := range []string{
		"<key>CFBundleShortVersionString</key>\n\t<string>1.2.3</string>",
		"<key>CFBundleVersion</key>\n\t<string>4</string>",
	} {
		if !strings.Contains(string(b.Manifest), want) {
			t.Errorf("Info.plist is missing %q:\n%s", want, b.Manifest)
		}
	}
}

func TestMacCrossBundle(t *testing.T) {
	dir := t.TempDir()
	icon := filepath.Join(dir, "icon.png")
	var src bytes.Buffer
	if err := png.Encode(&src, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(icon, src.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	b := macBuilder{TempDir: dir, cross: true}
	if err := b.setIcon(icon); err != nil {
		t.Fatal(err)
	}
	if string(b.Icons[:4]) != "icns" || int(binary.BigEndian.Uint32(b.Icons[4:8])) != len(b.Icons) {
		t.Fatal("invalid ICNS header")
	}
	sizes := map[string]int{}
	for data := b.Icons[8:]; len(data) > 0; {
		size := binary.BigEndian.Uint32(data[4:8])
		img, err := png.DecodeConfig(bytes.NewReader(data[8:size]))
		if err != nil {
			t.Fatal(err)
		}
		sizes[string(data[:4])] = img.Width
		data = data[size:]
	}
	if sizes["icp4"] != 16 || sizes["ic10"] != 1024 || len(sizes) != 11 {
		t.Fatalf("icon sizes: %v", sizes)
	}
	if runtime.GOOS == "windows" {
		return
	}
	app := filepath.Join(dir, "build.app")
	if err := os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join("Contents", "MacOS", "Example")
	if err := os.WriteFile(filepath.Join(app, bin), nil, 0755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "output.app")
	if err := b.copyApp(app, out); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(out, bin)); err != nil || st.Mode()&0111 == 0 {
		t.Fatalf("executable missing: %v", err)
	}
}
