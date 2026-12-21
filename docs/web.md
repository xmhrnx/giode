# Web builds

Use `giode build web` to publish a static directory, or `giode run web` to serve it locally.
A new project with the web target selected uses HTML. Install Node.js 22 or newer on
the build machine. Visitors need only a modern browser.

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
```

- **HTML** prerenders the first view. Static pages need no WebAssembly in the
  published directory. Links, native forms and disclosure controls work in HTML.
  Add a stylesheet or a JavaScript module using the project-relative settings
  above. The CLI copies them as `app.css` and `app.js`. Bundle their dependencies
  before the build.
- **Canvas** runs the full Gio application in WebAssembly. Choose
  `renderer = "canvas"` for custom drawing, raw layout and components without
  HTML support. HTML builds report unsupported elements at render time.
- With no renderer setting, a dedicated `web.go` or `web.gox` in the main package
  selects HTML. Other existing projects keep canvas. Set the renderer explicitly
  to make that choice independent of filenames.
- Set `pwa = true` for a manifest, icons and an offline service worker. This
  defaults to true for canvas and false for HTML. Offline caching downloads the
  application assets ahead of use, including the module on interactive pages.

## Shared views

Existing `app.Run` views can use the HTML renderer. Boxes, rows, stacks and grids
become CSS containers. Text, dividers, buttons, inputs, checkboxes, switches,
sliders, progress, selects and form rows have HTML representations. Shared styles
cover sizing and percentages, spacing, flex and grid layout, color, borders and
basic typography. Desktop-specific behaviors such as custom painting, hover
animations and native window management need a platform-specific implementation.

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
The available events are `onClick`, `onInput`, `onChange`, `onSubmit`, `onFocus`,
`onBlur` and `onKeyDown`.

Giode compiles one Go WebAssembly module per application. At build time Node.js
runs that module to render the initial HTML. Build only trusted projects. Keep
initialization and the initial view deterministic, free of writes, private data
and browser-only calls. The browser runs the program again when interaction is needed.

The browser loads the shared module when the first interactive control approaches
use by entering the viewport or receiving an event. The first event is queued while
Go starts. Each callback recomputes the view and updates the DOM in its island.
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
| Persistent or tab-local storage | `web.LocalStorage` and `web.SessionStorage` have `Get(key)` returning value, found and error, plus `Set(key, value)`, `Remove(key)` and `Clear()` |
| Cookies | `web.Cookie(name)`, `web.SetCookie(http.Cookie{...})`, `web.DeleteCookie(name, path)` |
| Page title | `web.Title()`, `web.SetTitle(title)` |
| Address | `web.URL()`, `web.Path()`, `web.Query()`, `web.Hash()` |
| Navigation | `web.Navigate(url)`, `web.Replace(url)`, `web.Reload()`, `web.Back()`, `web.Forward()` |
| History without a page load | `web.PushState(url)`, `web.ReplaceState(url)` |
| Browser settings | `web.Language()`, `web.Online()` |
| Other browser APIs | `web.Window()` and `web.Document()` return `syscall/js.Value` in js/wasm files |

Storage may be unavailable or full. Check returned errors. Use a server to set
HttpOnly session cookies. Avoid putting secrets in browser storage, prerendered
HTML or the compiled module.
