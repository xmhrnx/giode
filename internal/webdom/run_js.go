//go:build js && wasm

package webdom

import (
	"fmt"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/ui/state"
)

// Track controls read by the view itself. A value used to compute another
// element needs Go on change, even without an explicit OnChange callback.
// The browser runs one view at a time.
var reads map[any]bool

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
		next, err := renderView(title, view)
		if err != nil {
			return err
		}
		// Callbacks may change even when the markup stays the same.
		changed := next.Body != doc.Body
		doc = next
		if update.IsUndefined() {
			update = ready.Invoke(dispatch, doc.Body, doc.Head, raw)
		} else if changed {
			update.Invoke(doc.Body)
		}
		return surface.paint(doc.drawings)
	}
	dispatch = js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			handler := doc.Actions[args[0].String()][args[1].String()]
			switch f := handler.(type) {
			case func():
				f()
			case func(string):
				f(args[2].String())
			case func(bool):
				f(args[3].Bool())
			default:
				return nil
			}
			// A passive binding only mirrors browser state into its Go control.
			if len(args) > 4 && args[4].Bool() {
				return nil
			}
		}
		if err := render(); err != nil {
			js.Global().Get("console").Call("error", err.Error())
		}
		return nil
	})
	defer dispatch.Release()
	if err := render(); err != nil {
		return err
	}
	select {}
}

func Invalidate() {
	if fn := js.Global().Get("giodeInvalidate"); fn.Type() == js.TypeFunction {
		fn.Invoke()
	}
}
