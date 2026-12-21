package native

import (
	"context"
	"fmt"
	"strconv"
	"syscall/js"

	"gioui.org/app"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

type dom struct {
	node     js.Value
	label    js.Value
	event    string
	callback js.Func
	kind     string
	inline   bool
	cancel   context.CancelFunc
}

func openDriver(h platform.Host, kind string, id uint64) (driver, error) {
	host, ok := h.NativeView().(app.JSViewEvent)
	if !ok {
		return nil, platform.ErrNotSupported
	}
	return openDOM(host.Element, kind, id, false)
}

func openDOM(parent js.Value, kind string, id uint64, inline bool) (driver, error) {
	tag, typ, event := "input", kind, "input"
	switch kind {
	case "button", "floating":
		tag, event = "button", "click"
	case "switch":
		typ = "checkbox"
	case "checkbox", "text", "password", "date", "time", "search":
	case "calendar":
		typ = "date"
	case "slider":
		typ = "range"
	case "segments", "select":
		tag, event = "select", "change"
	case "textarea":
		tag = "textarea"
	case "progress":
		tag, event = "progress", ""
	case "pdf":
		tag, event = "iframe", ""
	case "video", "camera":
		tag, event = "video", ""
	default:
		return nil, platform.ErrNotSupported
	}
	n := js.Global().Get("document").Call("createElement", tag)
	if tag == "input" {
		n.Set("type", typ)
	}
	if kind == "switch" {
		n.Call("setAttribute", "role", "switch")
	}
	if kind == "slider" {
		n.Set("max", "1")
		n.Set("step", "0.001")
	}
	if kind == "video" {
		n.Set("controls", true)
	}
	if kind == "pdf" {
		n.Call("setAttribute", "sandbox", "")
	}
	n.Get("style").Set("cssText", "display:none;position:fixed;box-sizing:border-box;z-index:1;margin:0")
	d := &dom{inline: inline, node: n, kind: kind, event: event}
	if inline {
		n.Get("style").Set("cssText", "display:block;width:100%;height:100%;min-width:0;box-sizing:border-box;margin:0")
	}
	if kind == "camera" {
		ctx, cancel := context.WithCancel(context.Background())
		d.cancel = cancel
		go func() {
			if _, err := browser.Await(ctx, "preview", n); err != nil && ctx.Err() == nil {
				if v, ok := listeners.Load(id); ok {
					s := v.(*slot)
					s.host.Post(func() {
						if s.driver == d {
							s.fail(err)
						}
					})
				}
			}
		}()
	}
	if event != "" {
		d.callback = js.FuncOf(func(js.Value, []js.Value) any {
			var value string
			switch kind {
			case "checkbox", "switch":
				value = strconv.FormatBool(n.Get("checked").Bool())
			case "segments", "select":
				value = strconv.Itoa(n.Get("selectedIndex").Int())
			default:
				value = n.Get("value").String()
			}
			notify(id, value)
			return nil
		})
		n.Call("addEventListener", event, d.callback)
	}
	if inline && (kind == "switch" || kind == "checkbox") {
		doc := js.Global().Get("document")
		d.label = doc.Call("createElement", "label")
		d.label.Get("style").Set("cssText", "display:flex;align-items:center;gap:.45em;height:100%")
		n.Get("style").Set("cssText", "margin:0;flex:none")
		d.label.Call("append", n, doc.Call("createTextNode", ""))
		parent.Call("appendChild", d.label)
	} else {
		parent.Call("appendChild", n)
	}
	return d, nil
}

func (d *dom) apply(p propertiesState, write bool) error {
	n := d.node
	st := n.Get("style")
	scheme := "light"
	if p.Dark {
		scheme = "dark"
	}
	st.Set("colorScheme", scheme)
	st.Set("accentColor", p.Accent)
	if p.FontSize > 0 {
		st.Set("fontSize", fmt.Sprintf("%gpx", p.FontSize))
	}
	n.Set("disabled", p.Disabled)
	n.Set("inert", p.Disabled)
	n.Set("placeholder", p.Placeholder)
	name := p.AccessibilityLabel
	if name == "" {
		name = p.Label
	}
	if name != "" {
		n.Call("setAttribute", "aria-label", name)
	} else {
		n.Call("removeAttribute", "aria-label")
	}
	switch p.Kind {
	case "button", "floating":
		n.Set("textContent", p.Label)
	case "segments", "select":
		n.Set("textContent", "")
		for _, s := range p.Options {
			option := js.Global().Get("document").Call("createElement", "option")
			option.Set("textContent", s)
			n.Call("appendChild", option)
		}
		index, _ := strconv.Atoi(p.Value)
		n.Set("selectedIndex", index)
	case "switch", "checkbox":
		n.Set("checked", p.Value == "true")
		if d.label.Truthy() {
			d.label.Get("lastChild").Set("nodeValue", p.Label)
		}
	case "video", "pdf":
		if write {
			n.Set("src", p.Value)
		}
	default:
		if write && n.Get("value").String() != p.Value {
			n.Set("value", p.Value)
		}
	}
	return nil
}

func (d *dom) place(b Bounds) {
	if d.inline {
		node := d.node
		if d.label.Truthy() {
			node = d.label
		}
		node.Set("hidden", b.Clip.Empty())
		return
	}
	s := d.node.Get("style")
	if b.Clip.Empty() {
		if d.kind == "video" {
			d.node.Call("pause")
		}
		s.Set("display", "none")
		return
	}
	px := func(v int) string { return fmt.Sprintf("%.3fpx", float32(v)/b.Scale) }
	r, c := b.Frame, b.Clip
	s.Set("left", px(r.Min.X))
	s.Set("top", px(r.Min.Y))
	s.Set("width", px(r.Dx()))
	s.Set("height", px(r.Dy()))
	s.Set("clipPath", fmt.Sprintf("inset(%s %s %s %s)", px(c.Min.Y-r.Min.Y), px(r.Max.X-c.Max.X),
		px(r.Max.Y-c.Max.Y), px(c.Min.X-r.Min.X)))
	s.Set("display", "block")
}

func (d *dom) handle(func(uintptr)) error { return platform.ErrNotSupported }
func (d *dom) focus() error               { d.node.Call("focus"); return nil }
func (d *dom) close() {
	if d.cancel != nil {
		d.cancel()
		browser.Call("stop", d.node.Get("srcObject"))
		d.node.Set("srcObject", nil)
	}
	if d.event != "" {
		d.node.Call("removeEventListener", d.event, d.callback)
		d.callback.Release()
	}
	if d.kind == "video" {
		d.node.Call("pause")
		d.node.Call("removeAttribute", "src")
		d.node.Call("load")
	}
	if d.label.Truthy() {
		d.label.Call("remove")
	} else {
		d.node.Call("remove")
	}
}

// WithElement borrows a live DOM node in a WebAssembly app.
func (v View) WithElement(f func(js.Value)) error {
	if v.slot == nil || v.slot.driver == nil {
		return ErrDetached
	}
	d, ok := v.slot.driver.(*dom)
	if !ok {
		return platform.ErrNotSupported
	}
	f(d.node)
	return nil
}
