//go:build js && wasm

package webdom

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/ui/state"
)

// Run publishes the initial tree at build time. In a browser, only Go
// event handlers and the regions they update need the live runtime.
func Run(title string, view func() any) error {
	render := func() (Document, error) { return Render(title, view()) }
	doc, err := render()
	if err != nil {
		return err
	}
	if publish := js.Global().Get("giodePublish"); publish.Type() == js.TypeFunction {
		doc.Startup = len(Startup) > 0
		doc.Interactive = doc.Interactive || doc.Startup
		data, err := json.Marshal(doc)
		if err != nil {
			return err
		}
		publish.Invoke(string(data))
		return nil
	}
	ready := js.Global().Get("giodeReady")
	if ready.Type() != js.TypeFunction {
		return fmt.Errorf("use giode build web with the html renderer")
	}
	state.SetInvalidator(Invalidate)
	for _, fn := range Startup {
		fn()
	}
	if len(Startup) > 0 {
		doc, err = render()
		if err != nil {
			return err
		}
	}
	dispatch := js.FuncOf(func(this js.Value, args []js.Value) any {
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
		}
		next, err := render()
		if err != nil {
			js.Global().Get("console").Call("error", err.Error())
			return nil
		}
		doc = next
		return doc.Body
	})
	defer dispatch.Release()
	ready.Invoke(dispatch, doc.Body)
	select {}
}

func Invalidate() {
	if fn := js.Global().Get("giodeInvalidate"); fn.Type() == js.TypeFunction {
		fn.Invoke()
	}
}
