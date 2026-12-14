// SPDX-License-Identifier: Unlicense OR MIT
//
// Derived from gioui.org/cmd/gogio (v0.10.3); see LICENSE in this directory.

package gogio

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

func buildMac(tmpDir string, bi *buildInfo) error {
	if bi.macSDK != nil && (bi.key != "" || bi.notaryAppleID != "") {
		return errors.New("macOS signing and notarization require a Mac")
	}
	builder := &macBuilder{TempDir: tmpDir, cross: bi.macSDK != nil}
	builder.DestDir = *destPath
	if builder.DestDir == "" {
		builder.DestDir = bi.pkgPath
	}

	name := bi.name
	if *destPath != "" {
		if filepath.Ext(*destPath) != ".app" {
			return fmt.Errorf("invalid output name %q, it must end with `.app`", *destPath)
		}
		name = filepath.Base(*destPath)
	}
	name = strings.TrimSuffix(name, ".app")

	if bi.appID == "" {
		return errors.New("app id is empty; use -appid to set it")
	}

	if err := builder.setIcon(bi.iconPath); err != nil {
		return err
	}

	builder.setInfo(bi, name)

	// giode: several architectures make one universal app, the
	// binaries joined with lipo, signed and notarized once.
	tmpDest := filepath.Join(builder.TempDir, filepath.Base(builder.DestDir))
	if len(bi.archs) == 1 {
		if err := builder.buildProgram(bi, tmpDest, name, bi.archs[0]); err != nil {
			return err
		}
	} else {
		var slices []string
		for _, arch := range bi.archs {
			d := filepath.Join(builder.TempDir, name+"_"+arch+".app")
			if err := builder.buildProgram(bi, d, name, arch); err != nil {
				return err
			}
			slices = append(slices, filepath.Join(d, "Contents", "MacOS", name))
		}
		if err := builder.copyApp(filepath.Join(builder.TempDir, name+"_"+bi.archs[0]+".app"), tmpDest); err != nil {
			return err
		}
		tool := "lipo"
		if bi.macSDK != nil {
			tool = filepath.Join(bi.macSDK.Bin, "lipo")
		}
		args := []string{"-create", "-output", filepath.Join(tmpDest, "Contents", "MacOS", name)}
		lipo := exec.Command(tool, append(args, slices...)...)
		if _, err := runCmd(lipo); err != nil {
			return err
		}
	}

	if macBundle != nil {
		if err := macBundle(tmpDest); err != nil {
			return err
		}
	}

	if bi.key != "" {
		if err := builder.signProgram(bi, tmpDest, name, "universal"); err != nil {
			return err
		}
	}

	if bi.notaryAppleID != "" {
		if err := dittozip(tmpDest, tmpDest+".zip"); err != nil {
			return err
		}
		if err := builder.notarize(bi, tmpDest+".zip"); err != nil {
			return err
		}
		// Staple the ticket, so Gatekeeper accepts the app offline.
		if _, err := runCmd(exec.Command("xcrun", "stapler", "staple", tmpDest)); err != nil {
			return err
		}
	}

	if err := os.RemoveAll(builder.DestDir); err != nil {
		return err
	}
	return builder.copyApp(tmpDest, builder.DestDir)
}

type macBuilder struct {
	cross   bool
	TempDir string
	DestDir string

	Icons        []byte
	Manifest     []byte
	Entitlements []byte
}

func (b *macBuilder) copyApp(src, dst string) error {
	if b.cross {
		return os.CopyFS(dst, os.DirFS(src))
	}
	_, err := runCmd(exec.Command("ditto", src, dst))
	return err
}

func (b *macBuilder) setIcon(path string) (err error) {
	if _, err := os.Stat(path); err != nil {
		return nil
	}

	out := filepath.Join(b.TempDir, "iconset.iconset")
	if err := os.MkdirAll(out, 0o777); err != nil {
		return err
	}

	err = buildIcons(out, path, []iconVariant{
		{path: "icon_512x512@2x.png", size: 1024},
		{path: "icon_512x512.png", size: 512},
		{path: "icon_256x256@2x.png", size: 512},
		{path: "icon_256x256.png", size: 256},
		{path: "icon_128x128@2x.png", size: 256},
		{path: "icon_128x128.png", size: 128},
		{path: "icon_64x64@2x.png", size: 128},
		{path: "icon_64x64.png", size: 64},
		{path: "icon_32x32@2x.png", size: 64},
		{path: "icon_32x32.png", size: 32},
		{path: "icon_16x16@2x.png", size: 32},
		{path: "icon_16x16.png", size: 16},
	})
	if err != nil {
		return err
	}

	if b.cross {
		b.Icons, err = pngIconSet(out)
		return err
	}
	cmd := exec.Command("iconutil",
		"-c", "icns", out,
		"-o", filepath.Join(b.TempDir, "icon.icns"))
	if _, err := runCmd(cmd); err != nil {
		return err
	}

	b.Icons, err = os.ReadFile(filepath.Join(b.TempDir, "icon.icns"))
	return err
}

// pngIconSet wraps the PNG variants in the ICNS container. Each chunk's
// big-endian size includes its four-character type and the size itself.
func pngIconSet(dir string) ([]byte, error) {
	data := []byte("icns\x00\x00\x00\x00")
	for _, icon := range []struct{ kind, file string }{
		{"icp4", "16x16"}, {"ic11", "16x16@2x"},
		{"icp5", "32x32"}, {"ic12", "32x32@2x"},
		{"icp6", "64x64"}, {"ic07", "128x128"}, {"ic13", "128x128@2x"},
		{"ic08", "256x256"}, {"ic14", "256x256@2x"},
		{"ic09", "512x512"}, {"ic10", "512x512@2x"},
	} {
		png, err := os.ReadFile(filepath.Join(dir, "icon_"+icon.file+".png"))
		if err != nil {
			return nil, err
		}
		data = append(data, icon.kind...)
		data = binary.BigEndian.AppendUint32(data, uint32(len(png)+8))
		data = append(data, png...)
	}
	binary.BigEndian.PutUint32(data[4:8], uint32(len(data)))
	return data, nil
}

// minMacOSVersion is the oldest macOS Go supports, the default of
// [macos] min_os.
const minMacOSVersion = 11

// macMinOS is the oldest macOS the app runs on, [macos] min_os.
func macMinOS(bi *buildInfo) int {
	if bi.minsdk > 0 {
		return bi.minsdk
	}
	return minMacOSVersion
}

func (b *macBuilder) setInfo(buildInfo *buildInfo, name string) {

	manifestSrc := struct {
		Name    string
		Bundle  string
		Version Semver
		Schemes []string
		MinOS   int
	}{
		Name:    name,
		Bundle:  buildInfo.appID,
		Version: buildInfo.version,
		Schemes: buildInfo.schemes,
		MinOS:   macMinOS(buildInfo),
	}

	t, err := template.New("manifest").Parse(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>{{.Name}}</string>
	<key>CFBundleIconFile</key>
	<string>icon.icns</string>
	<key>CFBundleIdentifier</key>
	<string>{{.Bundle}}</string>
	<key>CFBundleShortVersionString</key>
	<string>{{.Version.StringCompact}}</string>
	<key>CFBundleVersion</key>
	<string>{{.Version.VersionCode}}</string>
	<key>LSMinimumSystemVersion</key>
	<string>{{.MinOS}}.0</string>
	<key>NSHighResolutionCapable</key>
	<true/>
	<key>CFBundleName</key>
	<string>{{.Name}}</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
    {{if .Schemes}}
	<key>CFBundleURLTypes</key>
	<array>
	  {{range .Schemes}}
	  <dict>
		<key>CFBundleURLSchemes</key>
		<array>
		  <string>{{.}}</string>
		</array>
	  </dict>
	  {{end}}
	</array>
    {{end}}
</dict>
</plist>`)
	if err != nil {
		panic(err)
	}

	var manifest bytes.Buffer
	if err := t.Execute(&manifest, manifestSrc); err != nil {
		panic(err)
	}
	// giode: giode.toml's keys replace the template's rather than
	// follow them twice.
	b.Manifest = []byte(withPlistExtras(withoutKeys(manifest.String(), plistKeys(extras.InfoPlist))))

	b.Entitlements = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
<key>com.apple.security.cs.allow-unsigned-executable-memory</key>
<true/>
<key>com.apple.security.cs.allow-jit</key>
<true/>
</dict>
</plist>`)
}

func (b *macBuilder) buildProgram(buildInfo *buildInfo, binDest string, name string, arch string) error {
	for _, path := range []string{"/Contents/MacOS", "/Contents/Resources"} {
		if err := os.MkdirAll(filepath.Join(binDest, path), 0o755); err != nil {
			return err
		}
	}

	if len(b.Icons) > 0 {
		if err := os.WriteFile(filepath.Join(binDest, "/Contents/Resources/icon.icns"), b.Icons, 0o755); err != nil {
			return err
		}
	}

	if err := os.WriteFile(filepath.Join(binDest, "/Contents/Info.plist"), b.Manifest, 0o755); err != nil {
		return err
	}
	if len(extras.PrivacyManifest) > 0 {
		if err := os.WriteFile(filepath.Join(binDest, "/Contents/Resources/PrivacyInfo.xcprivacy"), extras.PrivacyManifest, 0o644); err != nil {
			return err
		}
	}

	ldflags := buildInfo.ldflags
	var env []string
	if buildInfo.macSDK != nil {
		// Go's Darwin DWARF postprocessing invokes Apple's dsymutil and strip.
		ldflags = "-w " + ldflags
		var err error
		env, err = buildInfo.macSDK.Env(arch, macMinOS(buildInfo))
		if err != nil {
			return err
		}
	}
	cmd := goCommand("build",
		"-ldflags="+ldflags,
		"-tags="+buildInfo.tags,
		"-o", filepath.Join(binDest, "/Contents/MacOS/"+name),
		buildInfo.pkgPath,
	)
	cmd.Env = append(
		os.Environ(),
		"GOOS=darwin",
		"GOARCH="+arch,
		"CGO_ENABLED=1", // Required to cross-compile between AMD/ARM
		// giode: the binary runs on the macOS LSMinimumSystemVersion
		// names, not only on the build machine's.
		fmt.Sprintf("MACOSX_DEPLOYMENT_TARGET=%d.0", macMinOS(buildInfo)),
	)
	cmd.Env = append(cmd.Env, env...)
	_, err := runCmd(cmd)
	return err
}

func (b *macBuilder) signProgram(buildInfo *buildInfo, binDest string, name string, arch string) error {
	options := filepath.Join(b.TempDir, "ent.ent")
	if err := os.WriteFile(options, b.Entitlements, 0o777); err != nil {
		return err
	}

	xattr := exec.Command("xattr", "-rc", binDest)
	if _, err := runCmd(xattr); err != nil {
		return err
	}

	// If the key is a provisioning profile use the same signing process as iOS
	if filepath.Ext(buildInfo.key) == ".provisionprofile" {
		embedded := filepath.Join(binDest, "Contents", "embedded.provisionprofile")
		return signApple(buildInfo.appID, b.TempDir, embedded, binDest, []string{buildInfo.key}, extras.Entitlements, true)
	}

	cmd := exec.Command(
		"codesign",
		"--deep",
		"--force",
		"--options", "runtime",
		"--entitlements", options,
		"--sign", buildInfo.key,
		binDest,
	)
	_, err := runCmd(cmd)
	return err
}

func (b *macBuilder) notarize(buildInfo *buildInfo, binDest string) error {
	cmd := exec.Command(
		"xcrun",
		"notarytool",
		"submit",
		binDest,
		"--apple-id", buildInfo.notaryAppleID,
		"--team-id", buildInfo.notaryTeamID,
		"--wait",
	)

	if buildInfo.notaryPassword != "" {
		cmd.Args = append(cmd.Args, "--password", buildInfo.notaryPassword)
	}

	_, err := runCmd(cmd)
	return err
}

func dittozip(input, output string) error {
	cmd := exec.Command("ditto", "-c", "-k", "-X", "--rsrc", input, output)

	_, err := runCmd(cmd)
	return err
}

var plistKeyRE = regexp.MustCompile(`<key>([^<]*)</key>`)

// plistKeys returns the top-level keys of plist entries.
func plistKeys(entries string) map[string]bool {
	keys := map[string]bool{}
	for _, m := range plistKeyRE.FindAllStringSubmatch(entries, -1) {
		keys[m[1]] = true
	}
	return keys
}

// withoutKeys removes the entries of keys with a one-line value from a
// plist.
func withoutKeys(plist string, keys map[string]bool) string {
	for k := range keys {
		re := regexp.MustCompile(`\n[ \t]*<key>` + regexp.QuoteMeta(k) + `</key>\n[ \t]*(<string>[^<]*</string>|<true/>|<false/>|<integer>[^<]*</integer>)`)
		plist = re.ReplaceAllString(plist, "")
	}
	return plist
}
