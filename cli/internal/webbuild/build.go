// Package webbuild prerenders a Giode view with the Go js/wasm toolchain.
package webbuild

import (
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed render.cjs
var renderer []byte

//go:embed client.js
var client []byte

//go:embed controls.js
var controls []byte

//go:embed base.css
var css []byte

type Options struct {
	Name, Description, Package, Output      string
	Stylesheet, Script, Template, Prerender string
	Args                                    []string
}

type page struct {
	Title, Head, Body              string
	Interactive, Startup, Controls bool
}

// NodeVersion checks the build-time JavaScript runtime for HTML output.
func NodeVersion() (string, error) {
	out, err := exec.Command("node", "--version").Output()
	version := strings.TrimSpace(string(out))
	if err != nil {
		return version, fmt.Errorf("HTML rendering needs Node.js 22+ on the build machine: %w", err)
	}
	major, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	if number, err := strconv.Atoi(major); err != nil || number < 22 {
		return version, fmt.Errorf("HTML rendering needs Node.js 22+, found %q", version)
	}
	return version, nil
}

func Build(o Options) error {
	if _, err := NodeVersion(); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "giode-html-")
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
		return fmt.Errorf("compile HTML app: %w\n%s", err, out)
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	driver := filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js")
	js := filepath.Join(dir, "render.cjs")
	if err := os.WriteFile(js, renderer, 0600); err != nil {
		return err
	}
	jsonFile := filepath.Join(dir, "page.json")
	args = []string{js, driver, wasm, jsonFile}
	timeout := time.Minute
	if o.Prerender != "" {
		// The hook runs alongside the renderer. Resolve paths before switching
		// to its temporary working directory, including the caller's -o.
		module, err := filepath.Abs(o.Prerender)
		if err != nil {
			return err
		}
		output, err := filepath.Abs(o.Output)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(output, 0755); err != nil {
			return err
		}
		cli, err := os.Executable()
		if err != nil {
			return err
		}
		args = append(args, module, output, cli)
		// A site may compile additional entry points on a cold build.
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	render := exec.CommandContext(ctx, "node", args...)
	render.Dir = dir
	out, err := render.CombinedOutput()
	if err != nil {
		return fmt.Errorf("prerender: %w\n%s", err, out)
	}
	data, err := os.ReadFile(jsonFile)
	if err != nil {
		return fmt.Errorf("no HTML was rendered; call web.Run or app.Run with an HTML-capable Giode version\n%s", out)
	}
	var p page
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	if p.Title == "" {
		p.Title = o.Name
	}
	return writePage(o, p, driver, wasm)
}

func writePage(o Options, p page, driver, wasm string) error {
	dir := o.Output
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	write := func(name string, b []byte) error { return os.WriteFile(filepath.Join(dir, name), b, 0644) }
	if err := write("giode.css", css); err != nil {
		return err
	}
	script := ""
	if p.Interactive {
		if err := compressModule(filepath.Join(dir, "giode.wasm.bin"), wasm); err != nil {
			return err
		}
		if err := copyAsset(filepath.Join(dir, "wasm_exec.js"), driver); err != nil {
			return err
		}
		if err := write("giode.js", client); err != nil {
			return err
		}
		script = `<script defer src="./giode.js"></script>`
		if p.Startup {
			script = `<script defer data-start src="./giode.js"></script>`
		}
	} else {
		// Only clean up files belonging to an earlier HTML build.
		if old, _ := os.ReadFile(filepath.Join(dir, "index.html")); strings.Contains(string(old), `<meta name="generator" content="Giode">`) {
			for _, name := range []string{"giode.wasm.bin", "giode.js", "wasm_exec.js"} {
				if err := os.Remove(filepath.Join(dir, name)); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
		}
	}
	if p.Controls || p.Interactive {
		if err := write("controls.js", controls); err != nil {
			return err
		}
		script = `<script defer src="./controls.js"></script>` + script
	} else if old, _ := os.ReadFile(filepath.Join(dir, "index.html")); strings.Contains(string(old), `<meta name="generator" content="Giode">`) && strings.Contains(string(old), `src="./controls.js"`) {
		if err := os.Remove(filepath.Join(dir, "controls.js")); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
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
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<meta name="description" content="%s">
<link rel="stylesheet" href="./giode.css">
%s
%s`, html.EscapeString(p.Title), html.EscapeString(o.Description), p.Head, script)
	body := `<div id="giode-root">` + p.Body + `</div>`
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
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	compressed := gzip.NewWriter(out)
	_, err = io.Copy(compressed, in)
	return errors.Join(err, compressed.Close(), out.Close())
}
