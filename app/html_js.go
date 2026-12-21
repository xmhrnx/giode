//go:build js && wasm && giode_html

package app

import (
	"image"
	"syscall/js"

	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func init() {
	htmlInvalidate = webdom.Invalidate
	htmlTitle = func(s string) { js.Global().Get("document").Set("title", s) }
	htmlRun = runDOM
}

func runDOM(a *App, view func() elements.Element) error {
	window := js.Global()
	doc := window.Get("document")
	style := doc.Get("body").Get("style")
	properties.SetThemeChangeHook(a.invalidate)
	if a.cfg.OnStartup != nil {
		webdom.Startup = append(webdom.Startup, a.cfg.OnStartup)
	}
	listen := func(target js.Value, name string, fn func()) {
		target.Call("addEventListener", name, js.FuncOf(func(js.Value, []js.Value) any {
			fn()
			a.invalidate()
			return nil
		}))
	}
	focus := func() {
		focused := doc.Call("hasFocus").Bool()
		if a.winFocused.Swap(focused) != focused && a.cfg.OnFocusChange != nil {
			a.cfg.OnFocusChange(focused)
		}
	}
	a.winFocused.Store(doc.Call("hasFocus").Bool())
	listen(window, "focus", focus)
	listen(window, "blur", focus)
	listen(doc, "visibilitychange", func() {
		hidden := doc.Get("hidden").Bool()
		a.windowHidden.Store(hidden)
		if hidden && a.cfg.OnBackground != nil {
			a.cfg.OnBackground()
		} else if !hidden && a.cfg.OnForeground != nil {
			a.cfg.OnForeground()
		}
	})
	var theme uint64
	first := true
	return webdom.RunFrames(a.Title(), func() any {
		elements.BeginFrame()
		scale := window.Get("devicePixelRatio").Float()
		size := image.Pt(int(window.Get("innerWidth").Float()*scale), int(window.Get("innerHeight").Float()*scale))
		a.frameGeom.Store(&frameGeom{pxPerDp: float32(scale), size: size})
		elements.SetWindowSize(size)
		elements.SetMetric(unit.Metric{PxPerDp: float32(scale), PxPerSp: float32(scale)})
		a.runUICalls()
		if first || theme != properties.ThemeVersion() {
			first, theme = false, properties.ThemeVersion()
			style.Set("colorScheme", string(properties.CurrentMode()))
			style.Set("color", webdom.Color("theme.text"))
			if !a.cfg.Transparent {
				style.Set("backgroundColor", webdom.Color(string(a.cfg.Background)))
			}
		}
		return view()
	}, func() {
		if elements.RunAfterLayout() {
			a.invalidate()
		}
		elements.EndFrame()
	})
}
