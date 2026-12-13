// Package devvm runs trusted Go and GOX application code inside a persistent
// desktop host. Only the development launcher imports this package.
package devvm

import (
	"context"
	"embed"
	"fmt"
	"os"
	"reflect"
	"testing/fstest"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/devtools/profile"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

const giodePath = "github.com/xmhrnx/giode/v2"

// A window records the application's request to start its event loop.
// Only the host owns a real App and calls its blocking Run method.
type window struct {
	cfg  giode.Config
	view func() giode.Element
}

func (w *window) Run(view func() giode.Element) error {
	w.view = view
	return nil
}

type machine struct {
	symbols interp.Exports
	tags    []string
	entry   string
}

func (m machine) load(files fstest.MapFS) (next *window, err error) {
	defer func() {
		if p := recover(); p != nil {
			next, err = nil, fmt.Errorf("starting app: %v", p)
		}
	}()
	i := interp.New(interp.Options{
		GoPath:               ".",
		BuildTags:            m.tags,
		SourcecodeFilesystem: files,
		Env:                  os.Environ(), Args: os.Args,
	})
	if err := i.Use(stdlib.Symbols); err != nil {
		return nil, err
	}
	if err := i.Use(m.symbols); err != nil {
		return nil, err
	}
	w := new(window)
	err = i.Use(interp.Exports{
		giodePath + "/giode": {
			"New": reflect.ValueOf(func(cfg giode.Config) *window {
				w.cfg = cfg
				return w
			}),
			"App": reflect.ValueOf((*window)(nil)),
		},
		giodePath + "/devtools/profile/profile": {"Enter": reflect.ValueOf(profile.Enter)},
		"embed/embed":                           {"FS": reflect.ValueOf((*embed.FS)(nil))},
	})
	if err != nil {
		return nil, err
	}
	if _, err := i.EvalPath(m.entry); err != nil {
		return nil, err
	}
	if w.view == nil {
		return nil, fmt.Errorf("expected main to call giode.New(...).Run(view)")
	}
	return w, nil
}

// firstView builds the replacement tree once, inside the real render frame.
// A broken first view must not evict the last working one.
func (w *window) firstView() (root giode.Element, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("building view: %v", p)
		}
	}()
	root = w.view()
	if root == nil {
		return nil, fmt.Errorf("view returned a nil element")
	}
	return root, nil
}

// Run starts a native window once. Reloads execute on the UI thread between
// frames, so callbacks cannot race a swap. Waiting for each swap bounds the
// queue even when edits arrive faster than the interpreter can compile.
func Run(entry string, tags []string, symbols interp.Exports) error {
	src, err := newSource(entry, tags)
	if err != nil {
		return err
	}
	m := machine{entry: src.entry, tags: tags, symbols: symbols}
	var active, pending *window
	load := func(files fstest.MapFS) {
		next, err := m.load(files)
		if err != nil {
			fmt.Fprintln(os.Stderr, "giode dev -vm:", err)
			return
		}
		pending = next
	}
	for pending == nil {
		load(src.wait())
	}
	app := giode.New(pending.cfg)
	go func() {
		for {
			files := src.wait()
			if err := app.RunOnUI(context.Background(), func() { load(files) }); err != nil {
				return
			}
		}
	}()
	return app.Run(func() giode.Element {
		if pending != nil {
			next := pending
			pending = nil
			root, err := next.firstView()
			if err == nil {
				if next.cfg.Title != app.Title() {
					app.SetTitle(next.cfg.Title)
				}
				elements.ResetSemanticIDs()
				active = next
				return root
			}
			fmt.Fprintln(os.Stderr, "giode dev -vm:", err)
		}
		if active == nil {
			return giode.Text("View failed. Check the terminal and save to retry.")
		}
		return active.view()
	})
}
