// Package devvm runs trusted Go and GOX application code inside a persistent
// desktop host. Only the development launcher imports this package.
package devvm

import (
	"context"
	"fmt"
	"maps"
	"os"
	"reflect"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
	"github.com/xmhrnx/giode/v2/devtools/profile"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

const giodePath = "github.com/xmhrnx/giode/v2"

type machine struct {
	symbols  interp.Exports
	tags     []string
	entry    string
	resolver *devtools.Resolver
}

func (m machine) load(snapshot *devtools.Snapshot) (next *window, err error) {
	defer func() {
		if p := recover(); p != nil {
			next, err = nil, fmt.Errorf("starting app: %v", p)
		}
	}()
	files := maps.Clone(snapshot.Files)
	if m.resolver != nil {
		if err := m.resolver.Rewrite(files, func(pkg, symbol string) bool { return m.symbols[pkg][symbol].IsValid() }); err != nil {
			return nil, err
		}
	}
	assets, err := snapshot.BindEmbeds(files)
	if err != nil {
		return nil, err
	}
	i := interp.New(interp.Options{
		GoPath:               ".",
		BuildTags:            m.tags,
		SourcecodeFilesystem: files,
		Env:                  os.Environ(), Args: os.Args,
	})
	// Yaegi ships both generic source and an empty binary package for
	// slices. The latter shadows the source when imported under an alias.
	stdlibSymbols := maps.Clone(stdlib.Symbols)
	delete(stdlibSymbols, "slices/slices")
	if err := i.Use(stdlibSymbols); err != nil {
		return nil, err
	}
	if err := i.Use(sessionSymbols(m.symbols)); err != nil {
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
		giodePath + "/ui/components/treeview/treeview": {"_Node": reflect.ValueOf((*treeNode)(nil))},
		"giode.dev/builtin/builtin":                    builtins,
		giodePath + "/devtools/profile/profile":        {"Enter": reflect.ValueOf(profile.Enter)},
		"giode.dev/assets/assets":                      assets,
		"embed/embed":                                  {"FS": reflect.ValueOf((*devtools.EmbeddedFS)(nil))},
	})
	if err != nil {
		return nil, err
	}
	if err := w.start(i, m.entry); err != nil {
		return nil, err
	}
	if w.view == nil {
		w.stop()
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
func Run(entry string, tags []string, symbols interp.Exports, exports map[string]string) error {
	src, err := devtools.NewSource(entry, tags)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrStartup, err)
	}
	m := machine{entry: src.Entry, tags: tags, symbols: symbols}
	if exports != nil {
		m.resolver = devtools.NewResolver(exports)
	}
	files, err := src.Scan()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrStartup, err)
	}
	pending, err := m.load(files)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrStartup, err)
	}
	var active *window
	load := func(files *devtools.Snapshot) {
		next, err := m.load(files)
		if err != nil {
			fmt.Fprintln(os.Stderr, "giode dev -vm:", err)
			return
		}
		pending.stop()
		pending = next
	}
	app := giode.New(pending.cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		pending.stop()
		active.stop()
	}()
	go func() {
		for {
			files := src.Wait(ctx)
			if files == nil {
				return
			}
			if err := app.RunOnUI(ctx, func() { load(files) }); err != nil {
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
				active.stop()
				elements.ResetSemanticIDs()
				next.attach(app)
				active = next
				return root
			}
			next.stop()
			fmt.Fprintln(os.Stderr, "giode dev -vm:", err)
		}
		if active == nil {
			return giode.Text("View failed. Check the terminal and save to retry.")
		}
		return active.view()
	})
}
