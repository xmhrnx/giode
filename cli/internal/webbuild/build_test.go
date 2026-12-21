package webbuild

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Compile and prerender a real GOOS=js application. The second build
// exercises the switch from an interactive page to a static one.
func TestPrerender(t *testing.T) {
	if testing.Short() {
		t.Skip("builds WebAssembly")
	}
	if _, err := NodeVersion(); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "main.go")
	out := filepath.Join(dir, "out")
	opts := Options{Output: out, Package: src, Args: []string{"-buildvcs=false", "-tags=giode_html"}}
	build := func(attrs string) string {
		t.Helper()
		code := `package main
 import "github.com/xmhrnx/giode/v2/web"
 func main(){
 if err:=web.Run("<Demo>",func()web.Element{
 return web.Island("demo",web.Tag("button",map[string]any{` + attrs + `},"Count & save"))
 });err!=nil{panic(err)}
 }`
		if err := os.WriteFile(src, []byte(code), 0600); err != nil {
			t.Fatal(err)
		}
		if err := Build(opts); err != nil {
			t.Fatal(err)
		}
		html, err := os.ReadFile(filepath.Join(out, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, expected := range []string{"<title>&lt;Demo&gt;</title>", "Count &amp; save", "<button"} {
			if !bytes.Contains(html, []byte(expected)) {
				t.Errorf("missing %q in %s", expected, html)
			}
		}
		return string(html)
	}
	page := build(`"onClick":func(){}`)
	if !strings.Contains(page, `data-giode-action="demo/0"`) || !strings.Contains(page, "giode.js") {
		t.Fatal(page)
	}
	func() {
		f, err := os.Open(filepath.Join(out, "giode.wasm.bin"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		z, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		var magic [4]byte
		if _, err := io.ReadFull(z, magic[:]); err != nil || string(magic[:]) != "\x00asm" {
			t.Fatalf("invalid module %q (%v)", magic, err)
		}
	}()
	if page := build(""); strings.Contains(page, "<script") {
		t.Fatal(page)
	}
	files, err := os.ReadDir(out)
	if err != nil || len(files) != 2 {
		t.Fatalf("static files %v (%v)", files, err)
	}
}

func TestPageAssets(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	o := Options{Output: out, Stylesheet: filepath.Join(dir, "site.css"), Script: filepath.Join(dir, "site.js")}
	for file, contents := range map[string]string{o.Stylesheet: "body { color: teal }", o.Script: "export {}"} {
		if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := writePage(o, page{Body: "<main>Hi</main>"}, "", ""); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"app.css": "body { color: teal }", "app.js": "export {}", "index.html": `<script type="module" src="./app.js">`} {
		got, err := os.ReadFile(filepath.Join(out, file))
		if err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%s: got %s (%v)", file, got, err)
		}
	}
}
