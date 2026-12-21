// Package webbuild packages a Go js/wasm application with the Giode DOM backend.
package webbuild

import (
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

//go:embed client.js
var client []byte

//go:embed controls.js
var controls []byte

//go:embed base.css
var css []byte

type Options struct {
	Name, Description, Package, Output string
	Stylesheet, Script, Template       string
	Args                               []string
}

// Build only compiles the program. The browser runs main once, with the DOM,
// storage, timers and network available from the start.
func Build(o Options) error {
	dir, err := os.MkdirTemp("", "giode-web-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	wasm := filepath.Join(dir, "app.wasm")
	args := append([]string{"build"}, o.Args...)
	args = append(args, "-o", wasm, o.Package)
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("compile web app: %w\n%s", err, out)
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	driver := filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js")
	return writePage(o, driver, wasm)
}

func writePage(o Options, driver, wasm string) error {
	dir := o.Output
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	write := func(name string, b []byte) error { return os.WriteFile(filepath.Join(dir, name), b, 0644) }
	if err := compressModule(filepath.Join(dir, "giode.wasm.bin"), wasm); err != nil {
		return err
	}
	if err := copyAsset(filepath.Join(dir, "wasm_exec.js"), driver); err != nil {
		return err
	}
	for name, data := range map[string][]byte{"giode.css": css, "giode.js": client, "controls.js": controls} {
		if err := write(name, data); err != nil {
			return err
		}
	}
	// Load the same platform drivers the canvas packager finds in Go packages.
	entries, err := browser.Assets.ReadDir(".")
	if err != nil {
		return err
	}
	var drivers strings.Builder
	for _, entry := range entries {
		data, err := browser.Assets.ReadFile(entry.Name())
		if err != nil {
			return err
		}
		drivers.Write(data)
		drivers.WriteByte('\n')
	}
	if err := write("browser.js", []byte(drivers.String())); err != nil {
		return err
	}
	script := `<script defer src="./wasm_exec.js"></script>
<script defer src="./browser.js"></script>
<script defer src="./controls.js"></script>
<script defer src="./giode.js"></script>`
	if o.Stylesheet != "" {
		if err := copyAsset(filepath.Join(dir, "app.css"), o.Stylesheet); err != nil {
			return err
		}
		script += `<link rel="stylesheet" href="./app.css">`
	}
	if o.Script != "" {
		if err := copyAsset(filepath.Join(dir, "app.js"), o.Script); err != nil {
			return err
		}
		script += `<script type="module" src="./app.js"></script>`
	}
	head := fmt.Sprintf(`<meta charset="utf-8">
<meta name="generator" content="Giode">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>%s</title>
<meta name="description" content="%s">
<link rel="preload" as="fetch" href="./giode.wasm.bin" crossorigin>
<link rel="stylesheet" href="./giode.css">
%s`, html.EscapeString(o.Name), html.EscapeString(o.Description), script)
	body := `<div id="giode-root"><noscript>This app needs JavaScript and WebAssembly.</noscript></div>`
	shell := `<!doctype html>
<html lang="en">
<head>
{{giode.head}}
</head>
<body>{{giode.body}}</body>
</html>
`
	if o.Template != "" {
		source, err := os.ReadFile(o.Template)
		if err != nil {
			return fmt.Errorf("web.template: %w", err)
		}
		shell = string(source)
		for _, slot := range []string{"{{giode.head}}", "{{giode.body}}"} {
			if strings.Count(shell, slot) != 1 {
				return fmt.Errorf("web.template: expected exactly one %s in %s", slot, o.Template)
			}
		}
	}
	// One pass keeps marker-like user text in the rendered view intact.
	doc := strings.NewReplacer("{{giode.head}}", head, "{{giode.body}}", body).Replace(shell)
	return write("index.html", []byte(doc))
}

func copyAsset(dst, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if info, err := os.Stat(dst); err == nil {
		original, err := in.Stat()
		if err != nil {
			return err
		}
		if os.SameFile(info, original) {
			return nil
		}
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// Use a neutral extension so hosts do not also decode the gzip stream.
func compressModule(dst, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	// go build also succeeds for a library, but writes a package archive.
	var magic [4]byte
	if _, err := in.ReadAt(magic[:], 0); err != nil {
		return err
	}
	if string(magic[:]) != "\x00asm" {
		return errors.New("web builds require a main package")
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	compressed, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	if err != nil {
		out.Close()
		return err
	}
	_, err = io.Copy(compressed, in)
	return errors.Join(err, compressed.Close(), out.Close())
}
