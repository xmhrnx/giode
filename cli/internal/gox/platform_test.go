package gox

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The same shared view imports a different component for each target.
// A foreign GOX file must not reach the parser or component resolver.
func TestPlatformOverlay(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "dock"), 0755); err != nil {
		t.Fatal(err)
	}
	write := func(file, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, file), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.org/app\n\ngo 1.26\n")
	write("main.gox", `package sample
import "example.org/app/dock"
var _ = Platform
var Result = <dock.Dock label="OK" count={7} />
`)
	targets := map[string]string{"ios": "ios", "android": "android", "windows": "windows", "linux": "linux", "macos": "darwin", "web": "js"}
	for file := range targets {
		write(file+".go", "package sample\nconst Platform = \""+file+"\"")
		// Alternating argument order exercises the target-specific signatures.
		params := "label string,count int"
		if file == "web" || file == "android" || file == "ios" {
			params = "count int,label string"
		}
		write("dock/"+file+".gox", "package dock\nfunc Dock("+params+")string{return label}")
	}
	for file, goos := range targets {
		t.Run(file, func(t *testing.T) {
			manifest, err := OverlayFor(root, t.TempDir(), nil, goos)
			if err != nil {
				t.Fatal(err)
			}
			arch := "amd64"
			if goos == "ios" || goos == "android" {
				arch = "arm64"
			}
			if goos == "js" {
				arch = "wasm"
			}
			cmd := exec.Command("go", "build", "-buildvcs=false", "-overlay="+manifest, ".")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+arch, "CGO_ENABLED=0", "GOWORK=off", "GOPROXY=off")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
	write("dock/windows.gox", "package dock\nvar invalid = <unclosed>")
	if _, err := OverlayFor(root, t.TempDir(), nil, "js"); err != nil {
		t.Fatal(err)
	}
	if _, err := OverlayFor(root, t.TempDir(), nil, "windows"); err == nil {
		t.Error("invalid current GOX ignored")
	}
	if _, err := os.Stat(filepath.Join(root, "main_gox.go")); !os.IsNotExist(err) {
		t.Fatal("generated a sidecar")
	}
}

func TestPlatformFileNames(t *testing.T) {
	for _, tc := range []struct {
		file, target string
		want         bool
	}{
		{"ios_test.gox", "ios", true}, {"linux.go", "android", false}, {"darwin.gox", "ios", false},
		{"view_darwin.gox", "ios", true}, {"view_linux_arm64.gox", "android", true},
		{"view_web_test.go", "windows", false}, {"view_macos.go", "darwin", true}, {"views.go", "js", true},
	} {
		if matchesPlatform(tc.file, tc.target) != tc.want {
			t.Errorf("%s for %s", tc.file, tc.target)
		}
	}
}

func TestHTMLSyntax(t *testing.T) {
	src := []byte(`package example
 import dom "github.com/xmhrnx/giode/v2/web"
 var page = <dom.island id="test"><dom.button aria-label="Count" data-kind="add" onClick={count}>Add {n}</dom.button></dom.island>
 `)
	formatted, err := Format("web.gox", src)
	if err != nil {
		t.Fatal(err)
	}
	code, err := Generate("web.gox", formatted, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`dom.Tag("button"`, `"aria-label"`, `"data-kind"`, `"data-island"`, `"onClick"`} {
		if !strings.Contains(string(code), want) {
			t.Fatalf("missing %q in %s", want, code)
		}
	}
}
