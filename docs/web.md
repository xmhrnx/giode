# Web builds

Use `giode build web` to publish a static directory, or `giode run web` to serve it locally.
A new project with the web target selected uses HTML. Install Node.js 22 or newer on
the build machine. Visitors need only a modern browser.

## Start with Go and GOX

```sh
giode new -y -platforms web hello
cd hello
giode run web
```

Edit `view.gox` and `main.go`. You can also write the view entirely in Go.
Giode generates `dist/web/index.html`, the base stylesheet and any browser
scripts the view needs. No HTML, CSS, JavaScript, frontend package manager or bundler is
required in your source tree. Run `giode build web` and publish the contents
of `dist/web/`. Rebuilding replaces generated files.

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

## Choose the renderer

```toml
[web]
renderer = "html"
port = 8080
pwa = false
# stylesheet = "site.css"
# script = "site.js"
# template = "layout.html"
# prerender = "site.mjs"
```

- **HTML** prerenders the first view. Static pages need no WebAssembly in the
  published directory. Links, native forms and disclosure controls work in HTML.
  Add a stylesheet or a JavaScript module using the project-relative settings
  above. The CLI copies them as `app.css` and `app.js`. For a module with relative
  imports, publish its dependencies alongside it using the optional prerender
  module described below.
- **Canvas** runs the full Gio application in WebAssembly. Choose
  `renderer = "canvas"` for continuous GPU drawing, raw Gio layout or custom
  widgets that need Gio input and painting. HTML builds report unsupported elements at render time.
- With no renderer setting, a dedicated `web.go` or `web.gox` in the main package
  selects HTML. Other existing projects keep canvas. Set the renderer explicitly
  to make that choice independent of filenames.
- Set `pwa = true` for a manifest, icons and an offline service worker. This
  defaults to true for canvas and false for HTML. Offline caching downloads the
  application assets ahead of use, including the module on interactive pages.

## Optional page customization

Add a favicon or social metadata directly in a web view. Include `<web.head>` or `web.Head` in
the list of elements returned to `web.Run`. It accepts static `meta` and `link`
elements. Giode supplies the page title, character encoding, viewport and app
description.

```gox tab="GOX"
func Site() []any {
	return []any{
		<web.head><web.meta name="theme-color" content="#152238" /></web.head>,
		<web.main><web.h1>Hello</web.h1></web.main>,
	}
}
```
```go tab="Go"
func Site() []any {
	return []any{
		web.Head(web.Tag("meta", map[string]any{"name": "theme-color", "content": "#152238"})),
		web.Tag("main", nil, web.Tag("h1", nil, "Hello")),
	}
}
```

Set any of `stylesheet`, `script` and `template` independently under `[web]`.
Paths are relative to the project. For a custom document, set
`template = "layout.html"` and include each marker once in that file.

```html
<!doctype html>
<html lang="fr">
<head>{{giode.head}}</head>
<body>{{giode.body}}</body>
</html>
```

The head marker includes Giode's metadata, CSS and scripts. The body marker
includes the rendered app and its root element. The template is trusted HTML.

## Build-time content and assets

A normal app needs only Go and GOX. For a documentation site or another app
with extra build steps, set `prerender = "site.mjs"` under `[web]`. This optional
module runs in Giode's Node.js renderer during both `giode build web` and
`giode run web`. It is trusted build code with access to the build machine.
It stays out of the browser.

```js
import { cpSync } from "node:fs";
import { join } from "node:path";

export default async function build({ render, outDir }) {
    const page = await render({ heading: "Field notes" });
    cpSync(join(import.meta.dirname, "public"), outDir, { recursive: true });
    return page;
}
```

Call `render(data)` once and return its page. Use `import.meta.dirname` to
resolve inputs beside the module and `outDir` for output, including custom
`-o` destinations. The module also receives `giode`, the absolute path to the
running CLI, for building a separate web entry point.

Read the JSON data in Go before calling `web.Run`.

```go
var content struct{ Heading string }
if err := web.PrerenderData(&content); err != nil {
    log.Fatal(err)
}
```

Use this pattern for static content. `web.PrerenderData` returns
`web.ErrUnavailable` outside prerendering or when the module supplies no data.
An interactive app must also be able to create its view when Go starts in the
browser. Keep secrets out of published files.

The [Giode website](https://github.com/xmhrnx/giode/tree/main/web) uses the
same commands from `web/`. It publishes the documentation, examples and
live gallery to `web/dist/web/`.

## Shared views

Use the same Giode components in an `app.Run` view or a web entry point. The
renderer maps layouts to CSS, including percentage sizes, flex and grid, spacing,
borders, gradients and typography. The browser handles field editing, selection
and navigation. Giode adds a small script for controls such as tabs and menus.

| Components | What the browser gets |
| --- | --- |
| Text, titles, links, icons and Markdown | Headings, text, links, images and structured content |
| Forms, toggles, sliders, autocomplete, date and time inputs | Labeled fields, native pickers and suggestion lists |
| Accordion, tabs, menus, tree views, drawers and dialogs | Disclosures, buttons and panels with keyboard-accessible controls |
| Calendars, tables and data grids | Date buttons or table cells. Changing the visible month or invoking Go sorting logic needs Go. |
| Virtual lists, lazy grids and large data grids | Pages of up to 200 items. Keep the widget outside the view function so its page survives updates. |
| Charts and progress | SVG plots with data tables, meters and progress bars. Specialized drawings can use images. |
| Canvas and QR codes | PNG images generated during rendering. Canvas defaults to 640 × 320 for unspecified dimensions, with a 4096 pixel limit per dimension. |
| Rich editor and formulas | Editable HTML and math source text respectively |
| Terminal and WebView | A text screen with basic keys for an attached writer, and an iframe for embedded pages. Inline HTML previews run in a sandbox. |

The browser cannot start a local shell, control the OS title bar or use a native
WebView controller. Embedding a URL also depends on the site's framing policy.
Use a platform file for features that need different behavior on the web.

Use `web.Tag` or an imported `<web.*>` tag for browser elements. Both accept
HTML attributes including `class`, `aria-*` and `data-*`. Use a CSS string or a
Giode style literal for `style`. Text and attributes are escaped. Only use
`web.TrustedHTML` for trusted, sanitized markup. To adapt your own component,
implement `WebNode() web.Element`. Use `web.Render(view)` to get the HTML string
on a server. That helper alone does not attach event listeners.

## Interactive islands

Here is a complete browser entry point in `web.gox`. The surrounding page is
ordinary HTML. Only the counter needs Go events.

```gox tab="GOX"
package main

import (
	"log"
	"strconv"

	"github.com/xmhrnx/giode/v2/web"
)

func main() {
	count := 0
	add := func() {
		count++
		if err := web.LocalStorage.Set("count", strconv.Itoa(count)); err != nil {
			log.Print(err)
		}
	}

	err := web.Run("Counter", func() web.Element {
		return <web.main>
			       <web.h1>Shopping list</web.h1>
			       <web.island id="counter">
				       <web.button type="button" onClick={add}>Add one</web.button>
				       <web.output aria-live="polite">{count}</web.output>
			       </web.island>
		       </web.main>
	})
	if err != nil {
		log.Fatal(err)
	}
}
```
```go tab="Go"
package main

import (
	"log"
	"strconv"

	"github.com/xmhrnx/giode/v2/web"
)

func main() {
	count := 0
	add := func() {
		count++
		if err := web.LocalStorage.Set("count", strconv.Itoa(count)); err != nil {
			log.Print(err)
		}
	}

	err := web.Run("Counter", func() web.Element {
		return web.Tag("main", nil,
			web.Tag("h1", nil, "Shopping list"),
			web.Island("counter",
				web.Tag("button", map[string]any{"type": "button", "onClick": add}, "Add one"),
				web.Tag("output", map[string]any{"aria-live": "polite"}, count),
			),
		)
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

Give each island a unique, stable ID starting with a letter. Go handlers can use
`func()`, `func(string)` for a value or key, or `func(bool)` for checked state.
Supported events include `onClick`, `onDblClick`, `onContextMenu`, `onInput`,
`onChange`, `onSubmit`, `onFocus`, `onBlur`, `onKeyDown`, `onKeyUp`, `onScroll`,
`onToggle`, `onLoad`, `onError`, `onDragStart`, `onDrop`, `onDragEnd`, `onResize`,
`onPointerDown`, `onPointerUp`, `onPointerMove` and `onAnimationEnd`.

Giode compiles one Go WebAssembly module per application. At build time Node.js
runs that module to render the initial HTML. Build only trusted projects. Keep
initialization and the initial view deterministic, free of writes, private data
and browser-only calls. The browser runs the program again when interaction is needed.

If the browser can handle all interactions, the build omits the Go runtime and
module. Adding a Go callback or reading a control's state to compute another
element can make the page interactive. For example, a checkbox works on its own
in HTML. A view that reads `check.Checked()` to update a total needs Go.

The first event that needs Go starts the shared module. Scrolling a button into
view does not start it. Giode queues that event and applies earlier field edits
before running the callback. Each callback recomputes the view and updates the
DOM in its island.
Outside an island, the page is the update boundary. Use `web.Invalidate()` to refresh
the whole page after asynchronous changes. Multiple islands share Go state and one
runtime. The current compiler does not split the binary per island.

## Browser APIs

Import `github.com/xmhrnx/giode/v2/web`. Call browser APIs from event handlers,
or register `web.OnReady(func() { ... })` before `Run` for browser-only setup.
This hook starts Go on page load, even without visible controls.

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
HttpOnly session cookies. Avoid putting secrets in browser storage, prerendered
HTML or the compiled module.
