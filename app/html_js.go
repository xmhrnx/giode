//go:build js && wasm && giode_html

package app

import (
	"context"
	"image"
	"net/url"
	"syscall/js"

	gio "gioui.org/app"
	"gioui.org/f32"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/elements/dnd"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func init() {
	htmlInvalidate = webdom.Invalidate
	htmlTitle = func(s string) { js.Global().Get("document").Set("title", s) }
	htmlRun = runDOM
	htmlFullscreen = func(on bool) { go browser.Await(context.Background(), "fullscreen", on) }
}

func runDOM(a *App, view func() elements.Element) error {
	defer elements.UnmountAll()
	window := js.Global()
	doc := window.Get("document")
	a.viewMu.Lock()
	a.view = gio.JSViewEvent{Element: doc.Call("getElementById", "giode-root")}
	a.viewMu.Unlock()
	if a.cfg.OnShareReceived != nil {
		a.listenShares()
	}
	style := doc.Get("body").Get("style")
	properties.SetThemeChangeHook(a.invalidate)
	if a.cfg.OnStartup != nil {
		webdom.Startup = append(webdom.Startup, a.cfg.OnStartup)
	}
	listen := func(target js.Value, name string, fn func()) {
		target.Call("addEventListener", name, js.FuncOf(func(js.Value, []js.Value) any {
			a.Post(fn)
			return nil
		}))
	}
	if f := a.cfg.OnOpenURL; f != nil {
		open := func() {
			if u, err := url.Parse(window.Get("location").Get("href").String()); err == nil {
				f(u)
			}
		}
		webdom.Startup = append(webdom.Startup, open)
		listen(window, "popstate", open)
	}
	if a.cfg.OnSuspend != nil {
		listen(doc, "freeze", a.cfg.OnSuspend)
	}
	if a.cfg.OnResume != nil {
		listen(doc, "resume", a.cfg.OnResume)
	}
	if a.cfg.OnShutdown != nil {
		window.Call("addEventListener", "pagehide", js.FuncOf(func(_ js.Value, args []js.Value) any {
			if !args[0].Get("persisted").Bool() {
				go a.cfg.OnShutdown()
			}
			return nil
		}))
	}
	if a.cfg.NoClose || a.cfg.OnCloseRequest != nil {
		window.Call("addEventListener", "beforeunload", js.FuncOf(func(_ js.Value, args []js.Value) any {
			if !a.quitting.Load() && (a.cfg.NoClose || !a.cfg.OnCloseRequest()) {
				args[0].Call("preventDefault")
				args[0].Set("returnValue", true)
			}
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
	listen(doc, "fullscreenchange", func() {
		next := WindowNormal
		if doc.Get("fullscreenElement").Truthy() {
			next = WindowFullscreen
		}
		if WindowState(a.winState.Swap(int32(next))) != next && a.cfg.OnWindowStateChange != nil {
			a.cfg.OnWindowStateChange(next)
		}
	})
	elements.SetLongPressFeedback(func() { browser.Call("vibrate", hapticHeavy) })
	a.SetMotion(a.cfg.Motion)
	a.SetContrast(a.cfg.Contrast)
	a.SetBoldText(a.cfg.BoldText)
	a.SetTextScale(a.cfg.TextScale)
	if browser.Has(window, "matchMedia") {
		color := window.Call("matchMedia", "(prefers-color-scheme: dark)")
		follow := func() {
			dark := color.Get("matches").Bool()
			a.systemDark.Store(dark)
			if a.cfg.FollowSystemTheme {
				properties.SetMode(modeFor(dark))
			}
		}
		follow()
		listen(color, "change", func() {
			follow()
			if f := a.cfg.OnSystemThemeChange; f != nil {
				f(a.systemDark.Load())
			}
		})
		listen(window.Call("matchMedia", "(prefers-reduced-motion: reduce)"), "change", func() { a.SetMotion(MotionPreference(a.motion.Load())) })
		for _, q := range []string{"(prefers-contrast: more)", "(forced-colors: active)"} {
			listen(window.Call("matchMedia", q), "change", a.applyContrast)
		}
	}
	if a.fileDragWanted() {
		a.watchBrowserDrop(doc)
	}
	orientation := map[Orientation]string{OrientationPortrait: "portrait", OrientationLandscape: "landscape"}[a.cfg.Orientation]
	readArea, err := browser.Call("viewport", a.cfg.EdgeToEdge, orientation)
	if err != nil {
		return err
	}
	var area js.Value
	var locale string
	var theme uint64
	first := true
	ready := a.cfg.OnReady
	return webdom.RunFrames(a.Title(), func() any {
		elements.BeginFrame()
		if next := readArea.Invoke(); !area.Equal(next) {
			area = next
			safeArea.Store(&properties.Inset{Top: area.Index(0).Int(), Right: area.Index(1).Int(), Bottom: area.Index(2).Int(), Left: area.Index(3).Int()})
		}
		if current := i18n.Locale(); current != locale {
			locale = current
			html := doc.Get("documentElement")
			html.Set("lang", locale)
			dir := "ltr"
			if i18n.RTL() {
				dir = "rtl"
			}
			html.Set("dir", dir)
		}
		if a.hideKeyboard.Swap(false) {
			if el := doc.Get("activeElement"); browser.Has(el, "blur") {
				el.Call("blur")
			}
		}
		scale := window.Get("devicePixelRatio").Float()
		size := image.Pt(int(window.Get("innerWidth").Float()*scale), int(window.Get("innerHeight").Float()*scale))

		a.frameGeom.Store(&frameGeom{pxPerDp: float32(scale), size: size})
		elements.SetWindowSize(size)
		elements.SetMetric(unit.Metric{PxPerDp: float32(scale), PxPerSp: float32(scale)})
		a.runUICalls()
		a.flushBrowserClipboard()
		if first || theme != properties.ThemeVersion() {
			first, theme = false, properties.ThemeVersion()
			style.Set("colorScheme", string(properties.CurrentMode()))
			style.Set("color", webdom.Color("theme.text"))
			status := a.cfg.StatusBar
			if status == "" {
				status = a.cfg.Background
			}
			if status != "" {
				meta := doc.Call("querySelector", `meta[name="theme-color"]`)
				if !meta.Truthy() {
					meta = doc.Call("createElement", "meta")
					meta.Set("name", "theme-color")
					doc.Get("head").Call("appendChild", meta)
				}
				meta.Set("content", webdom.Color(string(status)))
			}
			if !a.cfg.Transparent {
				style.Set("backgroundColor", webdom.Color(string(a.cfg.Background)))
			}
		}
		if portals := a.Portals(); len(portals) > 0 {
			p := portals[len(portals)-1]
			return webdom.El("section", webdom.Attrs{"role": "dialog", "aria-label": p.Title(), "aria-modal": true},
				webdom.Button("Close", p.Close), p.root())
		}
		return view()
	}, func() {
		if elements.RunAfterLayout() {
			a.invalidate()
		}
		elements.EndFrame()
		if ready != nil {
			f := ready
			ready = nil
			f()
		}
	})
}

// Reuse the same queued clipboard semantics as the Gio event loop.
func (a *App) flushBrowserClipboard() {
	a.uiMu.Lock()
	write, readers := a.clip.write, a.clip.readers
	a.clip.write, a.clip.readers = nil, nil
	a.uiMu.Unlock()
	if write == nil && len(readers) == 0 {
		return
	}
	go func() {
		ctx := context.Background()
		if write != nil {
			browser.Await(ctx, "clipboardWrite", *write)
		}
		if len(readers) == 0 {
			return
		}
		text := ""
		if v, err := browser.Await(ctx, "clipboardRead"); err == nil {
			text = v.String()
			if len(text) > maxClipboardRead {
				text = text[:maxClipboardRead]
			}
		}
		a.Post(func() {
			for _, f := range readers {
				f(text)
			}
		})
	}()
}

func (a *App) watchBrowserDrop(doc js.Value) {
	for name, kind := range map[string]FileDragKind{"dragenter": FileDragEnter, "dragover": FileDragOver, "dragleave": FileDragLeave, "drop": FileDragDrop} {
		doc.Call("addEventListener", name, js.FuncOf(func(_ js.Value, args []js.Value) any {
			e := args[0]
			data := e.Get("dataTransfer")
			if e.Get("giodeInternal").Truthy() || !data.Truthy() || !data.Get("types").Call("includes", "Files").Bool() {
				return nil
			}
			e.Call("preventDefault")
			if kind == FileDragLeave && e.Get("relatedTarget").Truthy() {
				return nil
			}
			scale := a.scale()
			pos := f32.Pt(float32(e.Get("clientX").Float())*scale, float32(e.Get("clientY").Float())*scale)
			if kind != FileDragDrop {
				a.deliverFileDrag(kind, pos)
				return nil
			}
			files, err := browser.Call("mount", data.Get("files"))
			if err != nil {
				return nil
			}
			paths := make([]string, files.Length())
			for i := range paths {
				paths[i] = files.Index(i).String()
			}
			target := webdom.FileTarget(e.Get("target"))
			if target == nil {
				a.deliverFileDrop(paths, pos)
			} else {
				a.deliverFileDrag(FileDragDrop, pos)
				a.Post(func() {
					dnd.External(dnd.ExternalLeave, pos, nil)
					if !target(paths) && a.cfg.OnFileDrop != nil {
						a.cfg.OnFileDrop(paths)
					}
				})
			}
			return nil
		}))
	}
}
