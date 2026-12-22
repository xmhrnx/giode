//go:build js && wasm

package webdom

import (
	"fmt"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/ui/state"
)

// Track controls read by the view itself. A value used to compute another
// element needs Go on change, even without an explicit OnChange callback.
// The browser runs one view at a time.
var reads map[any]bool
var actions map[string]map[string]any

// FileTarget snapshots the target before the browser releases the drag event.
func FileTarget(el js.Value) func([]string) bool {
	if !browser.Has(el, "closest") {
		return nil
	}
	target := el.Call("closest", `[data-giode-events~="drop"]`)
	if !target.Truthy() {
		return nil
	}
	drop, ok := actions[target.Get("dataset").Get("giodeAction").String()]["drop"].(Drop)
	if !ok {
		return nil
	}
	index := "-1"
	if item := el.Call("closest", "[data-drop-index]"); item.Truthy() {
		index = item.Get("dataset").Get("dropIndex").String()
	}
	return func(paths []string) bool { return drop(index, paths) }
}

func Observe(control any) {
	if reads != nil {
		reads[control] = true
	}
}

func renderView(title string, view func() any) (Document, error) {
	reads = make(map[any]bool)
	defer func() { reads = nil }()
	root := view()
	observed := reads
	reads = nil
	return render(title, root, observed)
}

// Run mounts the first frame after startup. All subsequent frames and event
// handlers share this same Go process and the application's existing state.
func Run(title string, view func() any) error {
	return RunFrames(title, view, nil)
}

// RunFrames finishes each frame after mounting its DOM and Gio content.
func RunFrames(title string, view func() any, endFrame func()) error {
	ready := js.Global().Get("giodeReady")
	if ready.Type() != js.TypeFunction {
		return fmt.Errorf("the DOM backend requires giode build web")
	}
	if title != "" {
		js.Global().Get("document").Set("title", title)
	}
	state.SetInvalidator(Invalidate)
	for _, fn := range Startup {
		fn()
	}
	var doc Document
	var update js.Value
	var surface drawings
	var mounted mounts
	raw := js.FuncOf(func(_ js.Value, args []js.Value) any {
		surface.event(args[0])
		return nil
	})
	defer raw.Release()
	defer surface.close()
	var dispatch js.Func
	render := func() error {
		if endFrame != nil {
			defer endFrame()
		}
		requested = nil
		next, err := renderView(title, view)
		if err != nil {
			return err
		}
		// Callbacks may change even when the markup stays the same.
		changed := next.Body != doc.Body
		doc = next
		actions = doc.Actions
		if update.IsUndefined() {
			update = ready.Invoke(dispatch, doc.Body, doc.Head, raw)
		} else if changed {
			update.Invoke(doc.Body)
		}
		mounted.sync()
		return surface.paint(doc.drawings)
	}
	// Never wait on a Promise in a syscall/js callback. Queue events on
	// the application goroutine, in order, and return control to the browser.
	var queue []func()
	redrawPending := false
	wake := make(chan struct{}, 1)
	dispatch = js.FuncOf(func(_ js.Value, args []js.Value) any {
		redraw := len(args) == 0
		if redraw && redrawPending {
			return nil
		}
		if redraw {
			redrawPending = true
		}
		var run func()
		if len(args) > 0 {
			handler := doc.Actions[args[0].String()][args[1].String()]
			switch f := handler.(type) {
			case DragStart:
				if f.Export != nil && len(args) > 5 && args[5].Truthy() {
					text, paths := f.Export()
					files := make([]any, len(paths))
					for i, path := range paths {
						files[i] = path
					}
					browser.Call("exportDrag", args[5], text, files)
				}
				run = f.Start
			case Drop:
				index := args[2].String()
				run = func() { f(index, nil) }
			case func():
				run = f
			case func(string):
				run = func() { f(args[2].String()) }
			case func(bool):
				run = func() { f(args[3].Bool()) }
			default:
				return nil
			}
		}
		passive := len(args) > 4 && args[4].Bool()
		queue = append(queue, func() {
			if redraw {
				redrawPending = false
			}
			if run != nil {
				run()
			}
			if !passive {
				if err := render(); err != nil {
					js.Global().Get("console").Call("error", err.Error())
				}
			}
		})
		select {
		case wake <- struct{}{}:
		default:
		}
		return nil
	})
	defer dispatch.Release()
	if err := render(); err != nil {
		return err
	}
	for range wake {
		batch := queue
		queue = nil
		for _, run := range batch {
			run()
		}
	}
	return nil
}

func Invalidate() {
	if fn := js.Global().Get("giodeInvalidate"); fn.Type() == js.TypeFunction {
		fn.Invoke()
	}
}
