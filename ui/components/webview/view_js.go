package webview

import (
	"image"
	"strconv"
	"syscall/js"

	"gioui.org/app"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

type iframe struct {
	node   js.Value
	loaded js.Func
	emit   func(event)
	op     action
	value  string
}

func newDriver(h platform.Host, emit func(event)) (driver, error) {
	host, ok := h.NativeView().(app.JSViewEvent)
	if !ok {
		return nil, platform.ErrNotSupported
	}
	node := js.Global().Get("document").Call("createElement", "iframe")
	node.Set("title", "Web content")
	node.Get("style").Set("cssText", "position:fixed;display:none;border:0;z-index:1")
	v := &iframe{node: node, emit: emit}
	v.loaded = js.FuncOf(func(this js.Value, args []js.Value) any {
		address := node.Get("src").String()
		if node.Call("hasAttribute", "srcdoc").Bool() {
			address = "about:srcdoc"
		}
		emit(event{url: address, loaded: true})
		return nil
	})
	host.Element.Call("appendChild", node)
	node.Call("addEventListener", "load", v.loaded)
	return v, nil
}

func (v *iframe) place(r image.Rectangle, scale float32) {
	style := v.node.Get("style")
	if r.Empty() {
		style.Set("display", "none")
		return
	}
	px := func(x int) string { return strconv.FormatFloat(float64(x)/float64(scale), 'f', 2, 64) + "px" }
	style.Set("left", px(r.Min.X))
	style.Set("top", px(r.Min.Y))
	style.Set("width", px(r.Dx()))
	style.Set("height", px(r.Dy()))
	style.Set("display", "block")
}

func (v *iframe) command(op action, value string) (err error) {
	// The browser rejects history and stop access for cross-origin pages.
	defer func() {
		if failure := recover(); failure != nil {
			err = platform.ErrNotSupported
		}
	}()
	if (op == back || op == forward || op == stop) && v.node.Get("contentDocument").IsNull() {
		return platform.ErrNotSupported
	}
	switch op {
	case navigate:
		v.node.Call("removeAttribute", "srcdoc")
		v.node.Set("src", value)
		v.emit(event{url: value})
	case loadHTML:
		v.node.Call("removeAttribute", "src")
		v.node.Set("srcdoc", value)
		v.emit(event{url: "about:srcdoc"})
	case reload:
		return v.command(v.op, v.value)
	case back, forward:
		dir := "back"
		if op == forward {
			dir = "forward"
		}
		v.node.Get("contentWindow").Get("history").Call(dir)
		return nil
	case stop:
		v.node.Get("contentWindow").Call("stop")
		return nil
	}
	v.op, v.value = op, value
	return nil
}

func (v *iframe) close() {
	v.node.Call("removeEventListener", "load", v.loaded)
	v.node.Call("remove")
	v.loaded.Release()
}
