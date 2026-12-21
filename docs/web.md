# Web builds

Run either command from the directory containing your Giode app.

```sh
giode build web
giode run web
```

The first command writes a deployable app to `dist/web/`. The second builds and
serves it locally. Both work with the same `main`, `App.Run`, Go or GOX view and
event handlers you use on desktop and mobile. A Go main package can build for the
web without a `giode.toml`. If you have one, Giode uses its project settings.

## How it runs

On desktop and mobile, Gio paints your interface. In a browser, Giode maps the
same component tree to DOM elements and CSS. Text is selectable, text fields
are browser inputs, and the browser handles focus, scrolling and text selection.
A normal view needs no canvas, web entry point, browser package or hand-written
HTML, JavaScript or CSS.

The CLI uses Go's `js/wasm` target. It compiles the app without executing it.
Opening the page loads the Go runtime and runs `main` once. Startup code, event
handlers, timers and goroutines all run in the same app instance. Keep stateful
controls outside the view, as you would on desktop. Use `State.Set` or
`app.Post` for background updates. Giode evaluates the view again and patches
the existing DOM. An input that stays in place keeps its focus and selection.

For example, run `giode build web -C examples/hello` from the Giode checkout
to build the plain Go counter, or use `-C examples/gox` for the GOX counter.
Neither app has a separate browser view.

## Publishing and platform limits

Serve the entire output directory together over HTTP or HTTPS. It contains
`index.html`, styles, browser support scripts, Go's `wasm_exec.js` and the
compressed application module `giode.wasm.bin`. Serve that file as ordinary
binary data. The loader handles the gzip stream. The app needs a browser with
JavaScript, WebAssembly and `DecompressionStream`. The initial HTML is a launch
page. App content appears when Go starts.

Use a CLI and framework version with the DOM backend. Application dependencies
must compile for `GOOS=js GOARCH=wasm` with cgo disabled. Browsers enforce their
own file access, network and permission rules. A desktop-only library or system
service may need an alternative implementation in a platform file.

## Choose the renderer

The default backend is `dom`. The older `html` setting selects the same backend.
A custom Gio `Layout` or `Raw` element without a DOM representation gets its own
canvas with WebGL drawing and pointer input. The rest of the view stays in the
DOM. For a whole-window Gio surface, continuous drawing or custom widgets that
need Gio's full input handling, set `renderer = "canvas"`.

All settings below are optional.

```toml
[web]
renderer = "dom"
port = 8080
pwa = false
# stylesheet = "app.css"
# script = "app.js"
# template = "layout.html"
```

Set `pwa = true` for a manifest, icons and an offline service worker. Offline
caching defaults on with the full-window canvas renderer.

## Optional page customization

The DOM backend can copy a project stylesheet and a JavaScript module into the
output as `app.css` and `app.js`. Publish any files they reference alongside
them. An optional HTML template needs one `{{giode.head}}` inside the head and
one `{{giode.body}}` inside the body. Set the page title with `Config.Title` or
`app.SetTitle`. For browser-specific elements, see the navigation example below.

## Platform files

A shared package can have one implementation per platform. Put the common code in
ordinary files and use the same exported names in each platform file.

```text
dock/
    common.go
    ios.gox
    android.gox
    macos.go
    windows.gox
    linux.go
    web.gox
```

The CLI includes `common.go` on every target and selects the matching platform file
before compiling the package. For example, `dock/web.gox` can use a semantic navigation
element and regular links.

```gox tab="GOX"
package dock

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/web"
)

func Dock() giode.Element {
	return <web.nav aria-label="Main">
		       <web.a href="/">Home</web.a>
		       <web.a href="/settings">Settings</web.a>
	       </web.nav>
}
```
```go tab="Go"
package dock

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/web"
)

func Dock() giode.Element {
	return web.Tag("nav", map[string]any{"aria-label": "Main"},
		web.Tag("a", map[string]any{"href": "/"}, "Home"),
		web.Tag("a", map[string]any{"href": "/settings"}, "Settings"),
	)
}
```

Use `<dock.Dock />` in shared GOX or `dock.Dock()` in Go. Both `.go` and `.gox`
accept the six basenames, including their `_test` variants. Bare `darwin` and `js`
also mean macOS and web. Giode recognizes `dock_web` and `dock_macos` suffixes too.
A bare `linux.go` is Linux only, and a bare `darwin.go` is macOS only.
Go's conventional suffixes retain their standard meaning, including the way
Android matches `_linux` and iOS matches `_darwin`.

Build, run and test with the Giode CLI. The extra names are selected through a
temporary Go overlay. Plain `go build` does not know about the Giode names.
Keep one entry point per target. If you add a separate web `main`, exclude the
shared native entry with `//go:build !js` followed by a blank line.

## Browser APIs

Import `github.com/xmhrnx/giode/v2/web`. Call browser APIs from event handlers,
or register `web.OnReady(func() { ... })` before `Run` for browser-only setup.
This hook runs before the first view.

| Task | API |
| --- | --- |
| Detect a live browser | `web.Available()` |
| Persistent or tab-local storage | `web.LocalStorage` and `web.SessionStorage` have `Get(key)` returning value, found and error, plus `Set(key, value)`, `Remove(key)`, `Keys()` and `Clear()` |
| Cookies | `web.Cookie(name)`, `web.SetCookie(http.Cookie{...})`, `web.DeleteCookie(name, path)` |
| Page title | `web.Title()`, `web.SetTitle(title)` |
| Address | `web.URL()`, `web.Path()`, `web.Query()`, `web.Hash()`, `web.Origin()`, `web.Host()`, `web.Protocol()`, `web.Referrer()` |
| Navigation | `web.Navigate(url)`, `web.Replace(url)`, `web.Reload()`, `web.Back()`, `web.Forward()`, `web.Go(delta)`, `web.HistoryLength()`, `web.Stop()` |
| History without a page load | `web.PushState(url)`, `web.ReplaceState(url)` |
| Browser settings | `web.Language()`, `web.Online()`, `web.UserAgent()`, `web.SecureContext()`, `web.CookiesEnabled()` |
| Page state | `web.ReadyState()`, `web.Visibility()`, `web.HasFocus()`, `web.TextSelection()` |
| Display | `web.Viewport()`, `web.PixelRatio()`, `web.Matches(query)`, `web.DarkMode()`, `web.ReducedMotion()` |
| Scroll and focus | `web.ScrollPosition()`, `web.ScrollTo(x, y)`, `web.ScrollBy(dx, dy)`, `web.ScrollIntoView(id)`, `web.Focus(id)`, `web.Blur(id)` |
| Browser events | `stop, err := web.Listen(name, func(e web.Event) { ... })` |
| Clipboard | `web.ReadClipboard(done)`, `web.WriteClipboard(text, done)` |
| Fullscreen | `web.Fullscreen()`, `web.RequestFullscreen(id, done)`, `web.ExitFullscreen(done)` |
| Share, print and save | `web.Share(title, text, link, done)`, `web.Print()`, `web.Download(name, mediaType, data)` |
| Other browser APIs | `web.Window()` and `web.Document()` return `syscall/js.Value` in js/wasm files |

Use `web.Listen` for browser events such as `resize`, `visibilitychange` and
`popstate`. Keep the returned function and call it when the listener is no longer
needed. Call `web.Invalidate()` after updating state in a listener.

Clipboard, sharing and fullscreen may require HTTPS, permission and a recent
user gesture. Call them directly from a user action. Check the immediate error
and handle the browser's eventual result in `done func(error)`. Reading the
clipboard uses `done func(string, error)`.

Storage may be unavailable or full. Check returned errors. Use a server to set
HttpOnly session cookies. Avoid putting secrets in browser storage, HTML or the compiled module.
