package app

import (
	"image"
	"runtime"
	"sync"
	"sync/atomic"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/internal/nativeview"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/window"
	"github.com/xmhrnx/giode/v2/ui/components/titlebar"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// PortalFrame selects the frame around a portal window.
type PortalFrame uint8

const (
	// PortalFrameApp follows the main window: the platform's frame, or
	// Giode's title bar when Config.Frameless is set. The default.
	PortalFrameApp PortalFrame = iota
	// PortalFrameOS is the platform's own title bar and borders.
	PortalFrameOS
	// PortalFrameTitleBar is a frameless window with Giode's TitleBar
	// across its top: the portal's title, a drag area and the window
	// buttons, in the app's theme. PortalOptions.TitleBar adjusts it.
	PortalFrameTitleBar
	// PortalFrameNone has no frame at all: the view fills the window
	// and draws whatever chrome it wants (a TitleBar of its own, a
	// WindowDragArea) - a floating palette, a splash.
	PortalFrameNone
)

// PortalOptions configures a portal window; see App.OpenPortal.
type PortalOptions struct {
	// Title is the window's title.
	Title string
	// Size is the window's size in dp; zero is 480x360.
	Size image.Point
	// MinSize and MaxSize bound its size in dp when set.
	MinSize, MaxSize image.Point
	// FixedSize keeps it at Size.
	FixedSize bool
	// Frame selects its frame; PortalFrameApp by default.
	Frame PortalFrame
	// TitleBar, with PortalFrameTitleBar (or PortalFrameApp in a
	// frameless app), adjusts the title bar before it's first shown:
	// its variant, menus, icon, styles.
	TitleBar func(t *titlebar.TitleBar)
	// Background fills the window under the view; empty takes the
	// app's Config.Background.
	Background properties.Color
	// NativeFrame styles its native frame - with PortalFrameOS, or
	// PortalFrameApp in an app that keeps the native frame - as
	// Config.NativeFrame does the main window's. nil follows the main
	// window's, as it changes (App.SetNativeFrame). With
	// ContentUnderTitleBar (macOS), the portal gets Giode's title bar
	// with the native window buttons; PortalOptions.TitleBar adjusts it.
	NativeFrame *NativeFrame
	// AlwaysOnTop keeps it above other windows.
	AlwaysOnTop bool
	// Center places it in the middle of the screen.
	Center bool
	// OnClose runs on the UI goroutine once it closed, whether by the
	// user, Close or the app's exit.
	OnClose func()
}

// PortalWindow is a window of its own showing part of the app: a tool
// palette, a detached tab, an inspector on a second screen. It shares
// the app - its State, its theme and language, Post - and lays its view
// out in turn with the main window's, so a State changed in one shows
// in both. Open it with App.OpenPortal.
//
// Phones and the web have one window per app: there a portal covers
// the main window instead, with a title bar holding the title and a
// close button, and Back closes it.
type PortalWindow struct {
	a    *App
	win  *app.Window
	opts PortalOptions
	view func() elements.Element
	tb   *titlebar.TitleBar

	title     atomic.Pointer[string]
	focused   atomic.Bool
	maximized atomic.Bool
	full      atomic.Bool
	// view is its native view's handle; firstClick the areas its last
	// frame asked to take clicks while it's not in front.
	nativeView atomic.Uintptr
	viewEvent  atomic.Value // app.ViewEvent
	firstClick atomic.Pointer[[]image.Rectangle]
	// captionAreas are its last frame's title bar areas (CaptionArea).
	captionAreas atomic.Pointer[[]elements.CaptionRect]
	// osFrame is set when it has the platform's frame, and under when
	// its content runs under the title bar (macOS). nativeFrame is its
	// own frame style, nil to follow the main window's; frame what was
	// last applied. frameMu guards nativeFrame and frame.applied.
	osFrame, under bool
	frameMu        sync.Mutex
	nativeFrame    *NativeFrame
	frame          frameState
	closed         atomic.Bool
	closeOnce      sync.Once
	// inline is set where it covers the main window instead.
	inline bool
	// block is the tag of the inline portal's input blocker.
	block int
	// calls run on its window's event goroutine, where Gio's Perform
	// and Option are safe.
	callMu sync.Mutex
	calls  []func()
}

// run has f run on its window's event goroutine.
func (w *PortalWindow) run(f func()) {
	w.callMu.Lock()
	w.calls = append(w.calls, f)
	w.callMu.Unlock()
	w.win.Invalidate()
}

// runCalls runs the queued calls.
func (w *PortalWindow) runCalls() {
	w.callMu.Lock()
	calls := w.calls
	w.calls = nil
	w.callMu.Unlock()
	for _, f := range calls {
		f()
	}
}

// singleWindow reports whether the platform shows one window per app;
// a variable for tests.
var singleWindow = func() bool {
	switch runtime.GOOS {
	case "android", "ios", "js":
		return true
	}
	return false
}

// OpenPortal opens a portal window showing view, which runs every
// frame of it as the main view does. Call it from any goroutine once
// the app runs. It closes with Close, its own close button, or the
// app's exit.
func (a *App) OpenPortal(opts PortalOptions, view func() elements.Element) *PortalWindow {
	if opts.Size == (image.Point{}) {
		opts.Size = image.Pt(480, 360)
	}
	if opts.Background == "" {
		opts.Background = a.cfg.Background
	}
	w := &PortalWindow{a: a, opts: opts, view: view, inline: singleWindow(), nativeFrame: opts.NativeFrame}
	w.title.Store(&opts.Title)
	frame := opts.Frame
	if frame == PortalFrameApp {
		frame = PortalFrameOS
		if a.cfg.Frameless {
			frame = PortalFrameTitleBar
		}
	}
	w.osFrame = frame == PortalFrameOS && !w.inline
	// Content under the title bar starts from Gio's undecorated window,
	// as the main window's does, with Giode's title bar for the title
	// and the drag area, and the native buttons.
	w.under = w.osFrame && underTitleBarHere() && w.NativeFrame().ContentUnderTitleBar
	if frame == PortalFrameTitleBar || w.inline || w.under {
		w.tb = titlebar.New(w, opts.Title)
		if runtime.GOOS == "darwin" {
			w.tb.Variant(titlebar.VariantMac)
		}
		if w.under {
			w.tb.NativeButtons()
		}
		if w.inline {
			w.tb.Hide(titlebar.ButtonMinimize, titlebar.ButtonMaximize)
		}
		if opts.TitleBar != nil {
			opts.TitleBar(w.tb)
		}
	}
	a.portalMu.Lock()
	a.portals = append(a.portals, w)
	a.portalMu.Unlock()
	if w.inline {
		a.invalidate()
		return w
	}

	o := []app.Option{
		app.Title(opts.Title),
		app.Size(unit.Dp(opts.Size.X), unit.Dp(opts.Size.Y)),
		app.Decorated(frame == PortalFrameOS && !(w.under && runtime.GOOS == "darwin")),
	}
	switch {
	case opts.FixedSize:
		o = append(o, app.MinSize(unit.Dp(opts.Size.X), unit.Dp(opts.Size.Y)), app.MaxSize(unit.Dp(opts.Size.X), unit.Dp(opts.Size.Y)))
	default:
		if opts.MinSize != (image.Point{}) {
			o = append(o, app.MinSize(unit.Dp(opts.MinSize.X), unit.Dp(opts.MinSize.Y)))
		}
		if opts.MaxSize != (image.Point{}) {
			o = append(o, app.MaxSize(unit.Dp(opts.MaxSize.X), unit.Dp(opts.MaxSize.Y)))
		}
	}
	if opts.AlwaysOnTop {
		o = append(o, app.TopMost(true))
	}
	w.win = new(app.Window)
	clearUnderTitleBar(w.win, w.under)
	w.win.Option(o...)
	if opts.Center {
		w.win.Perform(system.ActionCenter)
	}
	go w.loop()
	return w
}

// Portals returns the portal windows open now.
func (a *App) Portals() []*PortalWindow {
	a.portalMu.Lock()
	defer a.portalMu.Unlock()
	return append([]*PortalWindow(nil), a.portals...)
}

// Close closes it. Safe from any goroutine; closing a closed portal
// does nothing.
func (w *PortalWindow) Close() {
	if w.closed.Load() {
		return
	}
	if w.inline {
		w.finish()
		w.a.invalidate()
		return
	}
	w.run(func() { w.win.Perform(system.ActionClose) })
}

// Closed reports whether it closed.
func (w *PortalWindow) Closed() bool { return w.closed.Load() }

// SetTitle changes its title, in the platform's frame and its title
// bar.
func (w *PortalWindow) SetTitle(title string) {
	w.title.Store(&title)
	if w.win != nil {
		w.run(func() { w.win.Option(app.Title(title)) })
	}
	w.Invalidate()
}

// Title returns its title.
func (w *PortalWindow) Title() string { return *w.title.Load() }

// Raise brings it to the front and gives it focus.
func (w *PortalWindow) Raise() {
	if w.win != nil {
		w.run(func() { w.win.Perform(system.ActionRaise) })
	}
}

// Minimize minimizes it.
func (w *PortalWindow) Minimize() {
	if w.win != nil {
		w.run(func() { w.win.Option(app.Minimized.Option()) })
	}
}

// ToggleMaximize maximizes it, or restores it when it's maximized.
func (w *PortalWindow) ToggleMaximize() {
	if w.win == nil {
		return
	}
	mode := app.Maximized
	if w.maximized.Load() {
		mode = app.Windowed
	}
	w.run(func() { w.win.Option(mode.Option()) })
}

// Maximized reports whether it's maximized.
func (w *PortalWindow) Maximized() bool { return w.maximized.Load() }

// SetFullscreen switches it in or out of full screen. A portal covering
// the main window instead switches the main window.
func (w *PortalWindow) SetFullscreen(on bool) {
	if w.inline {
		w.a.SetFullscreen(on)
		return
	}
	if w.win == nil {
		return
	}
	mode := app.Windowed
	if on {
		mode = app.Fullscreen
	}
	w.run(func() { w.win.Option(mode.Option()) })
}

// Fullscreen reports whether it's full screen.
func (w *PortalWindow) Fullscreen() bool {
	if w.inline {
		return w.a.Fullscreen()
	}
	return w.full.Load()
}

// Focused reports whether it has the keyboard focus: the window in
// front, or for one covering the main window, the main window's.
func (w *PortalWindow) Focused() bool {
	if w.inline {
		return w.a.Focused()
	}
	return w.focused.Load()
}

// Invalidate asks for a new frame of it.
func (w *PortalWindow) Invalidate() {
	if w.inline {
		w.a.invalidate()
		return
	}
	w.win.Invalidate()
}

// Window exposes its *app.Window for low-level Gio access; nil where it
// covers the main window instead.
func (w *PortalWindow) Window() *app.Window { return w.win }

// finish marks it closed, takes it off the app's list and runs OnClose
// on the UI goroutine.
func (w *PortalWindow) finish() {
	w.closeOnce.Do(func() {
		w.closed.Store(true)
		a := w.a
		a.portalMu.Lock()
		for i, p := range a.portals {
			if p == w {
				a.portals = append(a.portals[:i], a.portals[i+1:]...)
				break
			}
		}
		a.portalMu.Unlock()
		if w.opts.OnClose != nil {
			a.Post(w.opts.OnClose)
		}
	})
}

// loop runs its window's events. Its frames are laid out holding the
// app's frame lock, one window at a time, as elements keep per-frame
// state in package variables.
func (w *PortalWindow) loop() {
	a := w.a
	var ops op.Ops
	for {
		ev := w.win.Event()
		w.runCalls()
		switch e := ev.(type) {
		case app.DestroyEvent:
			a.detachNativeViews(portalHost{w})
			w.finish()
			if e.Err != nil {
				a.logf(LogLevelError, "giode: portal window: %v", e.Err)
			}
			return
		case app.ViewEvent:
			a.detachNativeViews(portalHost{w})
			w.viewEvent.Store(e)
			w.nativeView.Store(viewHandle(e))
			if runtime.GOOS == "windows" && e.Valid() {
				// Its own window procedure, for content under its title
				// bar; closing and minimizing stay its own.
				window.Subclass(portalHost{w}, e, window.SubclassOptions{
					Portal: true, UnderTitleBar: w.under,
				})
				// Already shown in the default frame: style it now.
				w.updateNativeFrame()
			}
			a.secureView(portalHost{w}, e)
		case app.ConfigEvent:
			w.focused.Store(e.Config.Focused)
			w.maximized.Store(e.Config.Mode == app.Maximized)
			w.full.Store(e.Config.Mode == app.Fullscreen)
			w.win.Invalidate()
		case app.FrameEvent:
			a.frameMu.Lock()
			if s := a.appliedTextScale(); s != 1 {
				e.Metric.PxPerSp *= s
			}
			gtx := app.NewContext(&ops, e)
			gtx.Locale = system.Locale{Language: i18n.Locale(), Direction: i18n.Direction()}
			caption := window.CaptionButtons(portalHost{w})
			elements.SetCaptionButtons(caption)
			fillExcept(gtx.Ops, properties.CalcColor(w.opts.Background), e.Size, caption)
			if windowFrame(portalHost{w}, e, gtx, w.root(), false) {
				w.win.Invalidate()
			}
			fc := elements.FirstClickAreas()
			w.firstClick.Store(&fc)
			ca := elements.CaptionAreas()
			w.captionAreas.Store(&ca)
			w.updateNativeFrame()
			// A focused field here isn't the main window's.
			elements.TakeKeyboardOwner()
			a.frameMu.Unlock()
			e.Frame(gtx.Ops)
		}
	}
}

// root is its view, under its title bar when it has one.
func (w *PortalWindow) root() elements.Element {
	view := w.view()
	if w.tb == nil {
		return view
	}
	w.tb.Title(w.Title())
	return elements.Box(styles.Styles{FlexDirection: properties.FlexDirectionColumn, Width: -1, Height: -1},
		w.tb,
		elements.Box(styles.Styles{FlexGrow: 1, Width: -1}, view),
	)
}

// layoutInline draws the portals that cover the main window, the last
// opened on top, and has Back close the topmost. It runs in the main
// window's frame, after its view.
func (a *App) layoutInlinePortals(gtx layout.Context) {
	a.portalMu.Lock()
	var open []*PortalWindow
	for _, p := range a.portals {
		if p.inline {
			open = append(open, p)
		}
	}
	a.portalMu.Unlock()
	if len(open) == 0 {
		return
	}
	top := open[len(open)-1]
	elements.HandleBack(top.Close)
	for _, p := range open {
		// It takes every press: the main window's view beneath doesn't
		// get them.
		area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
		event.Op(gtx.Ops, &p.block)
		for {
			if _, ok := gtx.Event(pointer.Filter{Target: &p.block, Kinds: pointer.Press | pointer.Release | pointer.Scroll | pointer.Drag, ScrollX: pointer.ScrollRange{Min: -1e6, Max: 1e6}, ScrollY: pointer.ScrollRange{Min: -1e6, Max: 1e6}}); !ok {
				break
			}
		}
		paint.Fill(gtx.Ops, properties.CalcColor(p.opts.Background))
		area.Pop()
		pgtx := gtx
		pgtx.Constraints = layout.Exact(gtx.Constraints.Max)
		if nativeview.BeforePortal != nil {
			if cover := nativeview.BeforePortal(); cover != nil {
				cover(image.Rectangle{Max: gtx.Constraints.Max})
			}
		}
		p.root().Layout(pgtx)
	}
}

// SetNativeFrame styles its native frame, from now on apart from the
// main window's; see PortalOptions.NativeFrame. ContentUnderTitleBar
// only takes effect when the window is created. Safe from any
// goroutine.
func (w *PortalWindow) SetNativeFrame(f NativeFrame) {
	w.frameMu.Lock()
	w.nativeFrame = &f
	w.frameMu.Unlock()
	w.frameChanged()
}

// NativeFrame returns its native frame's style: its own, or the main
// window's that it follows.
func (w *PortalWindow) NativeFrame() NativeFrame {
	w.frameMu.Lock()
	own := w.nativeFrame
	w.frameMu.Unlock()
	if own != nil {
		return *own
	}
	return w.a.NativeFrame()
}

// frameChanged has its native frame applied again with the next frame.
func (w *PortalWindow) frameChanged() {
	if w.win == nil {
		return
	}
	w.frameMu.Lock()
	w.frame.applied = false
	w.frameMu.Unlock()
	w.win.Invalidate()
}

// updateNativeFrame applies its native frame's style; see
// App.applyFrame. Its frame loop calls it.
func (w *PortalWindow) updateNativeFrame() {
	if !w.osFrame {
		return
	}
	f := w.NativeFrame()
	w.frameMu.Lock()
	applied := w.frame.applied
	w.frameMu.Unlock()
	if w.a.applyFrame(portalHost{w}, f, w.under, applied, &w.frame.last) {
		w.frameMu.Lock()
		w.frame.applied = true
		w.frameMu.Unlock()
	}
}

// portalHost gives the platform packages what they need of a portal
// window.
type portalHost struct{ w *PortalWindow }

func (h portalHost) NativeHandle() uintptr { return h.w.nativeView.Load() }
func (h portalHost) NativeView() app.ViewEvent {
	ev, _ := h.w.viewEvent.Load().(app.ViewEvent)
	return ev
}
func (h portalHost) Window() *app.Window  { return h.w.win }
func (h portalHost) Post(f func())        { h.w.a.Post(f) }
func (h portalHost) RunOnWindow(f func()) { h.w.win.Run(f) }
func (h portalHost) Title() string        { return h.w.Title() }
func (h portalHost) Logf(level platform.Level, format string, args ...any) {
	h.w.a.logf(LogLevel(level), format, args...)
}

func (h portalHost) NativeFallback() NativeFallback { return h.w.a.cfg.NativeFallback }
