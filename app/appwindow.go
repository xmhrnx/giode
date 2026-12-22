package app

import (
	"image"
	"image/color"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/unit"
	"gioui.org/x/explorer"
	"github.com/xmhrnx/giode/v2/app/host"
	"github.com/xmhrnx/giode/v2/internal/mcpbridge"
	"github.com/xmhrnx/giode/v2/internal/platform/a11y"
	"github.com/xmhrnx/giode/v2/internal/platform/filedrag"
	"github.com/xmhrnx/giode/v2/internal/platform/keepawake"
	"github.com/xmhrnx/giode/v2/internal/textrender"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/fonts"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"github.com/xmhrnx/giode/v2/ui/state"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// App owns a window and its render loop.
type App struct {
	cfg Config
	// mcpBound is the MCP server's listen address once it listens.
	mcpBound   atomic.Pointer[string]
	window     *app.Window
	winPointer windowPointer
	ctxMenu    *menu.Menu

	icon        image.Image
	iconApplied bool

	instance       *host.InstanceLock
	rendererErr    error
	secondInstance bool

	winState   atomic.Int32
	winFocused atomic.Bool
	// The last frame's size and scale, for Screen and the window
	// position in dp.
	frameGeom atomic.Pointer[frameGeom]
	topMost   atomic.Bool
	// secure is SecureWindow.
	secure atomic.Bool
	title  atomic.Pointer[string]

	clip clipboardState
	// firstClick are the areas the last frame asked to take clicks
	// while the window isn't in front (macOS; see FirstClickArea).
	firstClick atomic.Pointer[[]image.Rectangle]
	// captionAreas are the last frame's title bar areas (CaptionArea),
	// which Windows hit-tests with content under the title bar.
	captionAreas atomic.Pointer[[]elements.CaptionRect]

	// nativeFrame is the native frame's style (uiMu); frame what was
	// last applied of it.
	nativeFrame NativeFrame
	frame       frameState
	// systemDark is the system's appearance, while it's watched.
	systemDark atomic.Bool

	viewMu sync.Mutex
	view   app.ViewEvent
	// hidePending is a HideWindow called before the native window
	// existed (Gio can draw the first frame before reporting it),
	// applied when it does. Guarded by viewMu.
	hidePending bool
	dropWarned  bool
	drag        fileDragState

	// The system bar colors last applied; see updateSystemBars.
	barsApplied bool
	statusColor color.NRGBA
	navColor    color.NRGBA

	hideKeyboard atomic.Bool
	// auth holds sign-in sessions and the links they wait for (appauth.go).
	auth   authState
	frames frameRecorder
	// maxFPS is the frame-rate cap (Config.MaxFPS, SetMaxFPS); 0 for
	// none. lastFrame is when the last frame started.
	maxFPS     atomic.Int64
	lastFrame  time.Time
	themeCheck chan struct{}
	// motionCheck asks the reduced-motion watcher to check now.
	motionCheck chan struct{}
	motion      atomic.Int32
	// contrast, boldText and textScale are the accessibility
	// preferences (a11ypref.go); prefCheck asks their watcher to check.
	contrast, boldText atomic.Int32
	textScale          atomic.Uint32
	textScaleSet       atomic.Uint32
	prefCheck          chan struct{}
	// a11y is the tree a screen reader bridge reads, nil without one.
	a11y *a11y.Tree

	// explorer shows the file dialogs; it sees every window event.
	explorer *explorer.Explorer

	mcp     *mcpbridge.Bridge
	uiMu    sync.Mutex
	uiCalls []func()

	// frameMu is held while a window's frame is laid out: the main
	// window's and the portal windows' take turns (portal.go).
	frameMu  sync.Mutex
	portalMu sync.Mutex
	portals  []*PortalWindow

	// The tray icon (see Tray), and whether the window is hidden to it.
	tray         *Tray
	trayOnce     sync.Once
	windowHidden atomic.Bool
	quitting     atomic.Bool
	// menuBarJSON is the native menu bar's latest spec (macOS).
	menuBarJSON atomic.Value
	// closeAsked is set while OnCloseRequest decides on a close.
	closeAsked atomic.Bool
	// The tray options, from Config and the setters.
	closeToTray    atomic.Bool
	minimizeToTray atomic.Bool
	startedInTray  bool
}

// New creates an App from cfg. The window is created and shown the
// first time the app runs.
func New(cfg Config) *App {
	if cfg.Font != "" {
		fonts.SetDefaultFont(cfg.Font)
	}
	if cfg.Size == (image.Point{}) {
		cfg.Size = image.Pt(800, 600)
	}
	if cfg.Theme != "" {
		properties.SetTheme(cfg.Theme)
	}
	if !cfg.Frameless && cfg.NativeFrame == (NativeFrame{}) {
		cfg.NativeFrame = ThemedFrame()
	}
	if cfg.Background == "" && !cfg.Transparent && cfg.NativeFrame.Backdrop == FrameBackdropNone {
		cfg.Background = "theme.background"
	}
	// Per-axis size bounds combine with the point bounds; the tighter
	// bound wins.
	if cfg.MinWidth > 0 && (cfg.MinSize.X == 0 || cfg.MinSize.X < cfg.MinWidth) {
		cfg.MinSize.X = cfg.MinWidth
	}
	if cfg.MinHeight > 0 && (cfg.MinSize.Y == 0 || cfg.MinSize.Y < cfg.MinHeight) {
		cfg.MinSize.Y = cfg.MinHeight
	}
	if cfg.MaxWidth > 0 && (cfg.MaxSize.X == 0 || cfg.MaxSize.X > cfg.MaxWidth) {
		cfg.MaxSize.X = cfg.MaxWidth
	}
	if cfg.MaxHeight > 0 && (cfg.MaxSize.Y == 0 || cfg.MaxSize.Y > cfg.MaxHeight) {
		cfg.MaxSize.Y = cfg.MaxHeight
	}
	opts := []app.Option{
		app.Title(cfg.Title),
		app.Size(unit.Dp(cfg.Size.X), unit.Dp(cfg.Size.Y)),
	}
	if cfg.Resizable {
		if cfg.MinSize != (image.Point{}) {
			opts = append(opts, app.MinSize(unit.Dp(cfg.MinSize.X), unit.Dp(cfg.MinSize.Y)))
		}
		if cfg.MaxSize != (image.Point{}) {
			opts = append(opts, app.MaxSize(unit.Dp(cfg.MaxSize.X), unit.Dp(cfg.MaxSize.Y)))
		}
	} else {
		opts = append(opts,
			app.MinSize(unit.Dp(cfg.Size.X), unit.Dp(cfg.Size.Y)),
			app.MaxSize(unit.Dp(cfg.Size.X), unit.Dp(cfg.Size.Y)),
		)
	}
	// Content under the title bar starts from Gio's undecorated window
	// on macOS (full-size content, a transparent title bar); Giode
	// brings the window buttons back.
	under := runtime.GOOS == "darwin" && cfg.NativeFrame.ContentUnderTitleBar
	opts = append(opts, app.Decorated(!cfg.Frameless && !under))
	switch cfg.WindowStartState {
	case WindowStartMinimized:
		opts = append(opts, app.Minimized.Option())
	case WindowStartMaximized:
		opts = append(opts, app.Maximized.Option())
	case WindowStartFullscreen:
		opts = append(opts, app.Fullscreen.Option())
	default:
		// Fall back to the individual flags.
		if cfg.Fullscreen {
			opts = append(opts, app.Fullscreen.Option())
		} else if cfg.Maximized {
			opts = append(opts, app.Maximized.Option())
		} else if cfg.Minimized {
			opts = append(opts, app.Minimized.Option())
		}
	}
	if cfg.AlwaysOnTop {
		opts = append(opts, app.TopMost(true))
	}
	if cfg.Orientation != OrientationAny {
		opts = append(opts, cfg.Orientation.option())
	}
	a := &App{cfg: cfg, nativeFrame: cfg.NativeFrame, themeCheck: make(chan struct{}, 1), motionCheck: make(chan struct{}, 1), prefCheck: make(chan struct{}, 1)}
	a.closeToTray.Store(cfg.CloseToTray)
	a.minimizeToTray.Store(cfg.MinimizeToTray)
	a.topMost.Store(cfg.AlwaysOnTop)
	a.secure.Store(cfg.SecureWindow)
	a.title.Store(&cfg.Title)
	currentApp.Store(a)
	if cfg.Locale != "" {
		i18n.SetLocale(cfg.Locale)
	} else {
		i18n.SetLocale(i18n.SystemLocale())
	}
	if cfg.Intl != nil {
		if err := cfg.Intl.load(); err != nil {
			a.logf(LogLevelError, "giode: translations: %v", err)
		}
	}
	i18n.OnChange(func() {
		// New text and maybe a new reading direction.
		elements.InvalidateCaches()
		a.invalidate()
	})
	if htmlRun != nil {
		return a
	}
	// The idle sweep runs on the UI goroutine, before one frame.
	textrender.SetUIRunner(a.Post)
	a.platformInit()
	a.styleFrameEarly()
	a.watchCapture()
	if cfg.SingleInstanceLock == nil {
		// Restarted by an update: let the old process finish first.
		host.WaitForUpdate()
	}
	a.setIconBytes(cfg.Icon)
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		// Phones run one copy of an app anyway; the system brings it
		// back rather than starting another.
		cfg.SingleInstanceLock = nil
		a.cfg.SingleInstanceLock = nil
	}
	if cfg.SingleInstanceLock != nil {
		a.instance = host.LockInstance(cfg.SingleInstanceLock.UniqueID)
		a.secondInstance = a.instance.Running()
	}
	a.rendererErr = setupRenderer(cfg)
	if a.fileDragWanted() {
		filedrag.Install()
	}
	filedrag.InstallExporter(a.host())
	a.a11y = a11y.Install(a.a11yHost())
	a.window = new(app.Window)
	clearUnderTitleBar(a.window, a.underTitleBar())
	a.SetMaxFPS(cfg.MaxFPS)
	a.window.Option(opts...)
	a.explorer = explorer.NewExplorer(a.window)
	elements.SetLinkOpener(a.openLink)
	elements.SetLongPressFeedback(func() { go keepawake.Haptic(a.host(), hapticHeavy) })
	if cfg.Center {
		a.window.Perform(system.ActionCenter)
	}
	state.SetInvalidator(a.invalidateAll)
	if cfg.Logger != nil && cfg.LogLevel <= LogLevelDebug {
		elements.SetDebugLogger(cfg.Logger.Printf)
	}
	properties.SetThemeChangeHook(a.invalidateAll)
	if cfg.MCP || os.Getenv("GIODE_MCP") == "1" {
		a.mcp = newMCPBridge(a, cfg.MCPOptions)
	}
	return a
}

// --- Window actions --------------------------------------------------------

// SetFullscreen switches the window in or out of fullscreen mode.
func (a *App) SetFullscreen(v bool) {
	if htmlFullscreen != nil {
		htmlFullscreen(v)
		return
	}
	if a.window == nil {
		return
	}
	if v {
		a.window.Option(app.Fullscreen.Option())
	} else {
		a.window.Option(app.Windowed.Option())
	}
}

// SetTitle changes the window's title, shown in its title bar, the
// taskbar and the window switcher - the playing file's name, say.
// Config.Title is the first. Safe to call from any goroutine.
func (a *App) SetTitle(title string) {
	a.title.Store(&title)
	if htmlTitle != nil {
		htmlTitle(title)
		return
	}
	a.window.Option(app.Title(title))
}

// Title returns the window's title, as set by Config.Title or
// SetTitle.
func (a *App) Title() string {
	if t := a.title.Load(); t != nil {
		return *t
	}
	return a.cfg.Title
}

// Minimize minimizes the window.
func (a *App) Minimize() {
	if a.window == nil {
		return
	}
	a.window.Perform(system.ActionMinimize)
}

// Maximize maximizes the window.
func (a *App) Maximize() {
	if a.window == nil {
		return
	}
	a.window.Perform(system.ActionMaximize)
}

// Unmaximize restores the window from its maximized state.
func (a *App) Unmaximize() {
	if a.window == nil {
		return
	}
	a.window.Perform(system.ActionUnmaximize)
}

// SetSize resizes the window to w x h dp, leaving fullscreen or
// maximized state first. The size bounds from Config (MinSize,
// MaxSize, MinWidth, ...) are widened when they'd prevent it, so
// automation can shrink a desktop app to a phone's size; a window
// that isn't Resizable stays locked, at the new size.
func (a *App) SetSize(w, h int) {
	if a.window == nil {
		return
	}
	opts := []app.Option{app.Windowed.Option(), app.Size(unit.Dp(w), unit.Dp(h))}
	if !a.cfg.Resizable {
		a.cfg.MinSize, a.cfg.MaxSize = image.Pt(w, h), image.Pt(w, h)
	} else {
		if a.cfg.MinSize.X > w || a.cfg.MinSize.Y > h {
			a.cfg.MinSize = image.Pt(min(a.cfg.MinSize.X, w), min(a.cfg.MinSize.Y, h))
		}
		if a.cfg.MaxSize != (image.Point{}) && (a.cfg.MaxSize.X < w || a.cfg.MaxSize.Y < h) {
			a.cfg.MaxSize = image.Pt(max(a.cfg.MaxSize.X, w), max(a.cfg.MaxSize.Y, h))
		}
	}
	if a.cfg.MinSize != (image.Point{}) {
		opts = append(opts, app.MinSize(unit.Dp(a.cfg.MinSize.X), unit.Dp(a.cfg.MinSize.Y)))
	}
	if a.cfg.MaxSize != (image.Point{}) {
		opts = append(opts, app.MaxSize(unit.Dp(a.cfg.MaxSize.X), unit.Dp(a.cfg.MaxSize.Y)))
	}
	a.window.Option(opts...)
}

// Center centers the window on the screen.
func (a *App) Center() {
	if a.window == nil {
		return
	}
	a.window.Perform(system.ActionCenter)
}

// Raise brings the window to the front, restoring it first when it's
// minimized. On Windows it may be called from any goroutine; elsewhere
// call it on the UI goroutine (from a handler, or through Post).
//
// Windows lets an app take the foreground only when the user just
// interacted with it, or another app passed it the right (a second
// launch does, see SingleInstanceLock); otherwise the taskbar button
// flashes instead.
func (a *App) Raise() {
	if a.window == nil {
		return
	}
	if a.raiseNative() {
		return
	}
	a.window.Perform(system.ActionRaise)
}

// Close requests the window to close, ending the app - also with
// CloseToTray, which only applies to the user closing it.
//
// It may be called from any goroutine: the close itself runs on the UI
// goroutine (Gio's Perform isn't safe elsewhere), which Post reaches
// even while the window is hidden.
func (a *App) Close() {
	if a.window == nil {
		return
	}
	a.quitting.Store(true)
	a.Post(func() { a.window.Perform(system.ActionClose) })
}

// RequestClose closes the window as the system's close button does:
// asking OnCloseRequest first, then with CloseToTray it hides the window
// to the tray, otherwise it ends the app, as Close does. TitleBar's close button calls it. It may be
// called from any goroutine.
func (a *App) RequestClose() {
	if a.vetoClose() {
		return
	}
	if a.closesToTray() {
		a.HideWindow()
		return
	}
	a.Close()
}

// Window exposes the underlying *app.Window for low-level
// customization.
func (a *App) Window() *app.Window {
	return a.window
}
