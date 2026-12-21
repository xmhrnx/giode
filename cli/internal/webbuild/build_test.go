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

// A value read while composing a view needs a Go update even if the control
// has no explicit callback. Reading it only on submit must stay lazy.
func TestNativeAndDerivedControls(t *testing.T) {
	if testing.Short() {
		t.Skip("builds WebAssembly")
	}
	if _, err := NodeVersion(); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	src := filepath.Join(root, "main.go")
	out := filepath.Join(root, "out")
	opts := Options{Output: out, Package: src, Args: []string{"-buildvcs=false", "-tags=giode_html"}}
	for _, tc := range []struct {
		label, expr string
		wantGo      bool
	}{
		{"derived", "check.Checked()", true},
		{"native", "false", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			code := `package main
 import (
 "github.com/xmhrnx/giode/v2/ui"
 "github.com/xmhrnx/giode/v2/web"
 )
 func main(){
 check:=ui.Checkbox("Option")
 slider:=ui.Slider()
 if err:=web.Run("Test",func()web.Element{
 return web.Tag("main",nil,check,slider,ui.Pagination(5),web.Tag("output",nil,` + tc.expr + `))
 });err!=nil{panic(err)}
 }`
			if err := os.WriteFile(src, []byte(code), 0600); err != nil {
				t.Fatal(err)
			}
			if err := Build(opts); err != nil {
				t.Fatal(err)
			}
			page, err := os.ReadFile(filepath.Join(out, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(page), `data-giode-live="change"`) != tc.wantGo || !bytes.Contains(page, []byte("controls.js")) {
				t.Fatalf("unexpected scripts or bindings: %s", page)
			}
			for _, file := range []string{"giode.wasm.bin", "wasm_exec.js", "giode.js"} {
				_, err := os.Stat(filepath.Join(out, file))
				if (tc.wantGo && err != nil) || (!tc.wantGo && !os.IsNotExist(err)) {
					t.Errorf("unexpected %s state: %v", file, err)
				}
			}
		})
	}
}

func TestOptionalTemplate(t *testing.T) {
	dir := t.TempDir()
	o := Options{Template: filepath.Join(dir, "layout.html"), Output: filepath.Join(dir, "out")}
	const layout = `<!doctype html><html lang="de"><head>{{giode.head}}</head><body><main>{{giode.body}}</main></body></html>`
	if err := os.WriteFile(o.Template, []byte(layout), 0600); err != nil {
		t.Fatal(err)
	}
	p := page{Title: "<Title>", Head: `<meta name="theme-color" content="#fff">`, Body: "{{giode.head}} &amp; {{giode.body}}", Controls: true}
	if err := writePage(o, p, "", ""); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(filepath.Join(o.Output, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<html lang="de">`, `<title>&lt;Title&gt;</title>`, p.Head, `src="./controls.js"`, `<main><div id="giode-root">` + p.Body + `</div></main>`} {
		if !strings.Contains(string(contents), want) {
			t.Errorf("missing %s in %s", want, contents)
		}
	}
	for _, bad := range []string{"{{giode.head}}", "{{giode.body}}", layout + "{{giode.body}}", layout + "{{giode.head}}"} {
		if err := os.WriteFile(o.Template, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if err := writePage(o, p, "", ""); err == nil || !strings.Contains(err.Error(), "web.template") {
			t.Errorf("template %q: %v", bad, err)
		}
	}
}

func TestPrerenderModule(t *testing.T) {
	if testing.Short() {
		t.Skip("builds WebAssembly")
	}
	if _, err := NodeVersion(); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	src := filepath.Join(root, "main.go")
	hook := filepath.Join(root, "page content.mjs")
	out := filepath.Join(root, "output with spaces")
	const program = `package main

import "github.com/xmhrnx/giode/v2/web"

func main() {
	var content struct{ Text string }
	if err := web.PrerenderData(&content); err != nil { panic(err) }
	if err := web.Run("Site",func() web.Element{
		return web.Tag("main", nil, content.Text)
	}); err != nil { panic(err) }
}
`
	const module = `import { writeFileSync, existsSync } from "node:fs";
import { join } from "node:path";

export default async ({render, outDir, giode}) => {
	if (!existsSync(giode)) throw new Error("missing CLI path");
	const page = await render({text:"Go & GOX"});
	writeFileSync(join(outDir,"extra.txt"),page.Title);
	return page;
};`
	for file, source := range map[string]string{src: program, hook: module} {
		if err := os.WriteFile(file, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	opts := Options{Package: src, Output: out, Prerender: hook, Args: []string{"-buildvcs=false", "-tags=giode_html"}}
	if err := Build(opts); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"index.html": "<main>Go &amp; GOX</main>", "extra.txt": "Site"} {
		got, err := os.ReadFile(filepath.Join(out, file))
		if err != nil || !strings.Contains(string(got), want) {
			t.Fatalf("%s: %s (%v)", file, got, err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "giode.wasm.bin")); !os.IsNotExist(err) {
		t.Fatal("build data triggered browser Wasm")
	}
}
