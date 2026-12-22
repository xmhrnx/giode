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

## Shared platform APIs

Keep calls to Giode's platform packages in your shared Go or GOX code. The
browser backend supplies the implementation. For example, the same attachment
button works with the desktop dialog, the mobile document picker and the
browser's file input.

```gox tab="GOX"
attach := <button onClick={choose}>Attach a file</button>
```
```go tab="Go"
attach := giode.Button("Attach a file").OnClick(choose)
```

Define the handler before creating the button. Start the picker directly from
the gesture. Keep the UI responsive by waiting in a goroutine.

```go
choose := func() {
    go func() {
        f, err := files.Open(context.Background(), app)
        if err != nil {
            if !errors.Is(err, giode.ErrCanceled) {
                log.Print(err)
            }
            return
        }
        defer f.Close()
        upload(f) // consume the reader before returning
    }()
}
```

Use HTTPS in production. Browsers restrict access to hardware and personal
data. Start pickers, sharing, fullscreen, audio, screen capture and permission
requests from a click or tap. A long delay or an unrelated network request
can use up the browser's user activation. Check errors and capability methods
even on a supported browser.

| Shared API | Browser behavior |
| --- | --- |
| `system/files`, `Config.OnFileDrop` | Select one or multiple files, folders, photos and videos, or read dropped files. `files.Save` uses the browser's save dialog where available and downloads on close elsewhere. |
| `system/open`, `system/share`, `system/printing` | Open links and preview supported file types in a new tab. Share text, links and files via Web Share. Print PDFs and raster images through the browser. |
| `App.SetClipboard`, `App.ReadClipboard`, `App.ReadClipboardImage` | Async Clipboard API. The page may need focus and user permission. |
| `media/camera`, `media/takephoto`, `media/gallery` | Live camera, capture, preview and analysis, photo selection and downloads. Camera selection, torch and focus depend on the device. |
| `media/audio`, `media/sound`, `media` | PCM microphone and speaker streams, sounds and media playback. The browser selects supported codecs. Remote media needs CORS access for frame extraction. |
| `media/screencap` | Leave `Source` empty. The browser asks the user to choose a display, window or tab on each capture. |
| `media/dictate`, `media/ocr` | Speech recognition and text detection when the browser provides them. Recognition may send audio to the browser vendor. Check `ocr.Supported()` before offering OCR. |
| `services/rtc` | WebRTC peer connections, ICE, audio, video and data channels. Keep your signaling server and STUN or TURN configuration. |
| `App.Auth`, `services/passkey` | OAuth authorization code with PKCE and WebAuthn. See [Sign-in](auth.md) for origin and redirect requirements. |
| `system/notification`, `services/push` | Permission requests, tagged notifications, clicks, supported actions, app badges and Web Push. See [Notifications](notifications.md). |
| `system/power`, `system/haptic`, `system/device` | Screen Wake Lock, vibration where supported, form factor and approximate memory when exposed. |
| `system/settings`, `ui/i18n` | Browser local storage for settings and the browser language for the default locale. |
| `native`, `ui/components/webview` | Mounted DOM controls and iframe navigation. Browser embedding and same-origin rules apply. |

### File lifetimes

A browser file selection grants access to that selection only. Giode exposes
paths under a page-local `/tmp` so `os.Open`, `os.ReadFile`, `os.ReadDir` and
`os.CreateTemp` can feed existing code. A selected folder is a snapshot of its
files. Changes to these paths stay in the page. Close readers and remove
temporary files when done. Reloading the page drops this storage. Use
`files.Save` or `files.SaveToDownloads` to give the user a copy.

### Window and device limits

The DOM backend follows theme, contrast, reduced motion, language direction, focus, visibility
and fullscreen changes. `SafeArea()` reads CSS safe-area insets. Giode pads
the app automatically unless `Config.EdgeToEdge` is set. Orientation locks
depend on browser support and may take effect only in fullscreen. `OnReady` runs after the first frame. Page freeze and
resume events feed `OnSuspend` and `OnResume` where supported. Save important
changes as they happen. A tab can disappear without a shutdown callback.

A browser cannot provide a device keychain, arbitrary filesystem access,
file-manager selection, system tray, automatic login launch, unrestricted
background execution or OS-level capture protection. Giode keeps those
capability limits visible. Use passkeys for web authentication and keep
secrets on your server.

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

Set `pwa = true` for a manifest, icons and an offline service worker. The CLI
enables the worker by default for canvas, Web Push and share targets. Set
`app.share_target = true` to receive text and files through
`Config.OnShareReceived` in installed apps on supporting browsers.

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

Use `github.com/xmhrnx/giode/v2/web` for browser-specific operations. Call browser APIs from event handlers,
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

## Long lists and editing

Keep VirtualList, LazyList, LazyGrid, DataGrid and Scroll instances across
frames. Give each a bounded height. The browser builds visible rows plus a
margin, with spacers for the others. LazyList measures rows as they enter the
viewport. Use stable keys when prepending messages. Use AnchorBottom for
a chat that follows new messages until the reader scrolls up. ScrollTo,
ScrollToIndex and ScrollToKey also work in a browser.

Use `<box key={message.ID}>…</box>` for siblings that move. Keys are unique
strings within a parent. The browser moves the existing controls, retaining
focus and input selection. IME composition commits before Enter can submit.
The rich editor uses browser editing and undo, and reports text selection in
runes. Complex tables and nested list selections can differ across engines.
