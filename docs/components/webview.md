# WebView

Use a WebView for a web page or a trusted HTML preview **inside the current
window**. The rest of the interface is still drawn by Gio. A normal Giode app
doesn't link the WebView package or start a browser.

A WebView can share a window with [native widgets](native.md). Give each
a separate layout area so their platform views do not overlap.

The [HTML renderer](../web.md) uses an iframe. A remote site can block
embedding. Inline HTML previews use a sandbox with scripts disabled. The
controller supports navigation and reload. History and stop require a
same-origin document. Evaluation also requires the page's security policy to
permit it.

## Embed a page

Give the browser a bounded area. This example leaves a toolbar at the top and
gives the browser the remaining space. Create the controller and buttons once,
outside the view function. Both versions use
`import "github.com/xmhrnx/giode/v2/ui/components/webview"` for the controller.

```gox tab="GOX"
var browser webview.Controller
back := <button onClick={func() { _ = browser.Back() }}>Back</button>
reload := <button onClick={func() { _ = browser.Reload() }}>Reload</button>
app.Run(func() giode.Element {
	return <stack style={{Width: "fill", Height: "fill", Gap: 8}}>
		<row style={{Gap: 8}}>{back}{reload}</row>
		<webview
			key="docs"
			url="https://go.dev/doc/"
			controller={&browser}
			onNavigate={func(url string) { log.Print(url) }}
			onLoad={func(url string) { log.Print("Loaded ", url) }}
			onError={func(err error) { log.Print(err) }}
			style={{Width: "fill", FlexGrow: 1}}
		/>
	</stack>
})
```
```go tab="Go"
var browser webview.Controller
back := giode.Button("Back").OnClick(func() { _ = browser.Back() })
reload := giode.Button("Reload").OnClick(func() { _ = browser.Reload() })
app.Run(func() giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: 8},
		giode.Row(giode.Styles{Gap: 8}, back, reload),
		webview.New(giode.Styles{Width: -1, FlexGrow: 1}).
			Key("docs").
			URL("https://go.dev/doc/").
			Controller(&browser).
			OnNavigate(func(url string) { log.Print(url) }).
			OnLoad(func(url string) { log.Print("Loaded ", url) }).
			OnError(func(err error) { log.Print(err) }),
	)
})
```

The GOX tag is case-insensitive. GOX imports the optional package automatically
when you use the tag alone. In ordinary Go, use `webview.New`. The examples
above also import `log`.

## Preview HTML

Use `html` for a complete document. A string embedded with `//go:embed` works
too. Inline the assets or use absolute URLs for images and stylesheets.

```gox tab="GOX"
page := "<h1>Invoice preview</h1><p>Nothing due.</p>"
preview := <webview html={page} style={{Width: "fill", Height: 320}} />
```
```go tab="Go"
page := "<h1>Invoice preview</h1><p>Nothing due.</p>"
preview := webview.New(giode.Styles{Width: -1, Height: 320}).HTML(page)
```

Only pass trusted HTML. Native engines can run scripts. Browser previews
use a sandboxed frame with a separate origin and scripts disabled. For a URL, supply an absolute HTTP or HTTPS address. Use the
[system browser](../platform.md#links) to open external links and the
[authentication service](../auth.md) for sign-in.

## State and events

- Use one source per view. The last `url` or `html` setting wins. An unchanged
  value keeps the current page, form input and history across redraws.
- A browser is identified by its position among the WebViews in the window.
  Set a unique, stable `key` when adding, removing or reordering browsers.
  Removing a view closes its browser. Recreating it starts with fresh navigation
  history. The system browser engine may retain cookies and cached data.
- A controller belongs to one mounted view. Call `Back`, `Forward`, `Reload`
  or `Stop` from UI handlers or `app.Post`. Check the returned error.
  `webview.ErrDetached` means the browser isn't available yet or has closed.
- `onNavigate` observes a navigation. It cannot block a destination.
  `onLoad` reports completion. Both take a `func(string)`. Use `onError`
  with a `func(error)` to show a fallback. Callbacks run on Giode's UI goroutine.

## Inspect the current page

Call `Controller.Evaluate(script, done)` on the UI goroutine to run
app-supplied JavaScript that returns a string. The callback receives the
result on the UI goroutine. The method requires a visible browser and
supports WebKitGTK, WebView2, WKWebView and permitted same-origin browser frames. Pass data as encoded JavaScript
arguments and keep executable source under the app's control.

## Platforms

| Target | Engine and requirements |
| --- | --- |
| Windows amd64 and arm64 | Microsoft Edge WebView2 Runtime. Install the [Evergreen Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) if missing. |
| macOS and iOS | WKWebView from WebKit. Use HTTPS to comply with App Transport Security. |
| Android | Android System WebView. The CLI bundles the Java helper with apps that use this package. Cleartext HTTP may be blocked by Android. |
| Linux | X11 or XWayland with GTK 3 and WebKitGTK 4.1. On Debian or Ubuntu install `libwebkit2gtk-4.1-0`. For XWayland set `tags = "nowayland"` in the `[app]` section of `giode.toml`. A native Wayland surface returns `giode.ErrNotSupported`. |
| WebAssembly | An iframe. A site can refuse framing. The browser limits cross-origin history controls, redirects and error reporting. Callbacks report the requested address on the web. |

The default CLI build resolves the Windows bindings in a temporary module
copy for GOX. If you disable Gio patches or use a read-only module, run
`go get github.com/xmhrnx/giode/v2/ui/components/webview` once to include
those bindings. Apps with a Go import can use `go mod tidy`.

## Layout limits

Native views occupy rectangular surfaces above the canvas. Giode tracks their
position, size, safe area and scroll viewport. Partly visible views resize to
fit the visible area. Giode temporarily hides a browser behind an overlapping
dialog or popup and restores it when the overlay closes. Ordinary elements
cannot paint over the browser. Keep toolbars beside it. Rounded clipping,
opacity and transforms on the Giode canvas do not affect the page.
