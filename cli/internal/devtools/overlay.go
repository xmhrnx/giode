package devtools

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/xmhrnx/giode/v2/cli/internal/gox"
)

// The view becomes a virtual package next to the desktop command. This works with
// read-only Go module caches, which Go forbids overlays from modifying.
//
//go:embed _view/window.gox
var window []byte

type pkg struct {
	Dir, Name, ImportPath string
	GoFiles, CgoFiles     []string
	Module                *struct{ Main bool }
	DepOnly               bool
}

// Extend the already active overlay. Ask the Go tool which source files
// actually participate, including platform constraints, tags and GOX.
func Extend(ctx context.Context, dir, target, manifest string, flags []string) error {
	args := []string{"list", "-deps", "-json=Dir,Name,ImportPath,GoFiles,CgoFiles,Module,DepOnly"}
	args = append(args, flags...)
	cmd := exec.CommandContext(ctx, "go", append(args, target)...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("list development packages: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var packages []pkg
	var main pkg
	var supported bool
	for {
		var p pkg
		if err := decoder.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return err
		}
		if p.ImportPath == profilePath {
			supported = true
			continue
		}
		if p.Module == nil || !p.Module.Main {
			continue
		}
		if !p.DepOnly && p.Name == "main" {
			main = p
		}
		packages = append(packages, p)
	}
	if !supported {
		fmt.Fprintln(os.Stderr, "giode dev: function profiling requires an updated framework. Run go get github.com/xmhrnx/giode/v2@main")
		return nil
	}
	if main.Dir == "" {
		return errors.New("giode dev requires a main package")
	}
	data, err = os.ReadFile(manifest)
	if err != nil {
		return err
	}
	var overlay struct{ Replace map[string]string }
	if err := json.Unmarshal(data, &overlay); err != nil {
		return err
	}
	put := func(path string, body []byte) error {
		f, err := os.CreateTemp(filepath.Dir(manifest), "dev-*.go")
		if err != nil {
			return err
		}
		_, err = f.Write(body)
		overlay.Replace[path] = f.Name()
		return errors.Join(err, f.Close())
	}
	for _, p := range packages {
		for _, file := range append(p.GoFiles, p.CgoFiles...) {
			path := filepath.Join(p.Dir, file)
			from := path
			if v, ok := overlay.Replace[path]; ok {
				from = v
			}
			src, err := os.ReadFile(from)
			if err != nil {
				return err
			}
			code, err := Instrument(dir, path, p.Name, src)
			if err != nil {
				return err
			}
			if code != nil {
				if err := put(path, code); err != nil {
					return err
				}
			}
		}
	}
	view, err := gox.Generate("window.gox", window, nil)
	if err != nil {
		return fmt.Errorf("DevTools view: %w", err)
	}
	// Isolate the view from package-level names in the app (such as app,
	// time or profile). Only the blank import belongs to the desktop command.
	name := "giode_devtools"
	for {
		dir := filepath.Join(main.Dir, name)
		free := true
		for _, path := range []string{dir, dir + ".go", filepath.Join(dir, "window.go")} {
			_, used := overlay.Replace[path]
			_, err := os.Lstat(path)
			if err != nil && !os.IsNotExist(err) {
				return err
			}
			if used || err == nil {
				free = false
				break
			}
		}
		if free {
			break
		}
		name = "giode_" + name
	}
	dirPath := filepath.Join(main.Dir, name)
	if err := put(filepath.Join(dirPath, "window.go"), view); err != nil {
		return err
	}
	hook := fmt.Sprintf("package main\nimport _ %q\n", main.ImportPath+"/"+name)
	if err := put(dirPath+".go", []byte(hook)); err != nil {
		return err
	}
	data, err = json.Marshal(overlay)
	if err != nil {
		return err
	}
	return os.WriteFile(manifest, data, 0600)
}
