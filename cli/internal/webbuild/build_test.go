package webbuild

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildOnlyCompiles(t *testing.T) {
	if testing.Short() {
		t.Skip("builds WebAssembly")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "main.go")
	// Executing the program at build time would fail. Both interactive and
	// initially static views can start goroutines and need a persistent runtime.
	program := `package main

import "github.com/xmhrnx/giode/v2"

func main() {
	app := giode.New(giode.Config{OnStartup: func() { panic("browser only") }})
	if err := app.Run(func() giode.Element { return giode.Button("Add") }); err != nil {
		panic(err)
	}
}`
	if err := os.WriteFile(src, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	o := Options{Output: filepath.Join(dir, "output with spaces"), Name: "<Inbox>", Package: src, Args: []string{"-buildvcs=false", "-tags=giode_html", "-ldflags=-s -w"}}
	if err := Build(o); err != nil {
		t.Fatal(err)
	}
	checkPage(t, o.Output, `<title>&lt;Inbox&gt;</title>`, `id="giode-root"`, `src="./wasm_exec.js"`, `src="./browser.js"`, `src="./controls.js"`, `src="./giode.js"`)
	for _, name := range []string{"wasm_exec.js", "browser.js", "giode.js", "controls.js", "giode.css"} {
		if st, err := os.Stat(filepath.Join(o.Output, name)); err != nil || st.Size() == 0 {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	file, err := os.Open(filepath.Join(o.Output, "giode.wasm.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if os.Getenv("GIODE_PERF_BUDGET") != "" {
		st, err := file.Stat()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("compressed web module %d bytes", st.Size())
		if st.Size() > 8<<20 {
			t.Errorf("minimal web app exceeds 8 MiB compressed budget")
		}
	}
	gz, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	var magic [4]byte
	if _, err := io.ReadFull(gz, magic[:]); err != nil || string(magic[:]) != "\x00asm" {
		t.Fatalf("invalid WebAssembly header %q: %v", magic, err)
	}
	if _, err := io.Copy(io.Discard, gz); err != nil {
		t.Fatal(err)
	}
}

func checkPage(t *testing.T, dir string, expected ...string) {
	t.Helper()
	page, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range expected {
		if !strings.Contains(string(page), want) {
			t.Errorf("missing %s in %s", want, page)
		}
	}
}

func TestOptionalTemplate(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	const layout = `<!doctype html><html lang="de"><head>{{giode.head}}</head><body><main>{{giode.body}}</main></body></html>`
	o := Options{Name: "{{giode.body}}", Template: file("layout.html", layout), Output: filepath.Join(dir, "out"), Script: file("custom.js", "alert(1)"), Stylesheet: file("custom.css", "body{}")}
	driver, wasm := file("driver", "runtime"), file("wasm", "\x00asm")
	if err := writePage(o, driver, wasm); err != nil {
		t.Fatal(err)
	}
	checkPage(t, o.Output, `<html lang="de">`, `<title>{{giode.body}}</title>`, `href="./app.css"`, `src="./app.js"`, `<main><div id="giode-root">`)
	for name, want := range map[string]string{"app.js": "alert(1)", "app.css": "body{}"} {
		if data, err := os.ReadFile(filepath.Join(o.Output, name)); err != nil || string(data) != want {
			t.Errorf("%s: %s (%v)", name, data, err)
		}
	}
	for _, bad := range []string{"{{giode.head}}", "{{giode.body}}", layout + "{{giode.body}}", layout + "{{giode.head}}"} {
		file("layout.html", bad)
		if err := writePage(o, driver, wasm); err == nil || !strings.Contains(err.Error(), "web.template") {
			t.Errorf("template %q: %v", bad, err)
		}
	}
}

func TestRejectLibraryArchive(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "lib.a")
	if err := os.WriteFile(src, []byte("!<arch>\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := compressModule(filepath.Join(dir, "giode.wasm.bin"), src); err == nil || !strings.Contains(err.Error(), "main package") {
		t.Fatalf("unexpected build result: %v", err)
	}
}
