---
name: giode
description: Build, debug and ship cross-platform Go apps with the Giode UI library (github.com/xmhrnx/giode/v2, on Gio) and the Giode CLI (`giode new/build/run/ci/release`, giode.toml). Use when code imports Giode or a project has a giode.toml, when the user asks for a Giode app, component, screen, layout, style, theme, platform feature (file pickers, notifications, tray, Android/iOS, Java bridge, elevation, i18n, RTL), MCP automation of a Giode app, or for building, signing and packaging one for Windows, macOS, Linux, Android, iOS or the web.
---

# Giode

Giode is a Go UI library on top of [Gio](https://gioui.org): GPU-rendered,
one codebase for Windows, macOS, Linux, Android, iOS and the web. UIs are composed from Go
functions returning `giode.Element`s, styled with CSS-like `giode.Styles`. The Giode CLI
(`github.com/xmhrnx/giode/v2/cli/cmd/giode`) creates, builds, runs, signs and packages
apps from a `giode.toml`.

The full documentation is in `references/` next to this file (a copy of the repository's
`docs/`). Read the relevant page before writing code that uses a feature you haven't used
in this conversation; the API is alpha and changes. Map:

| Need | Read |
| --- | --- |
| GOX tags, events, and formatting | `references/gox.md`, `references/editors.md` |
| DOM rendering, browser APIs and platform files | `references/web.md` |
| Routing, nested paths and guards | `references/routing.md`. Keep one URL router, use local for embedded routes. Keep list controllers and stable row keys across frames. |
| Memory, DOM Memo, thumbnail caching and performance budgets | `references/performance.md`. Use media/images only when needed. |
| Storage, sessions, reconnecting sockets, transfers, offline queues and permissions | `references/platform.md`. Use the optional system and services imports explicitly and pass cancellable contexts. |
| Location, BLE, contacts, calendar, sensors, battery, barcode decoding, speech, media controls and global hotkeys | Check the backend matrix in `references/platform.md` before using optional packages. |
| Responsive style overrides, shared transitions, text floats, maps and docked panels | `references/elements.md`. Use the optional ui/maps or ui/workspace imports for those controls. See examples/conversations for a shared GOX workload. |
| Cancellable component lifetime, debugging and UI tests | `references/state.md` and `references/cli/commands.md`. Use a stable component key and release subscriptions at unmount. |
| First app, project layout | `references/getting-started.md`, `references/recipes.md` |
| Box/Row/Stack/Text/Table/Canvas/Responsive | `references/elements.md` |
| Every style property, colors, themes, `Mix` | `references/styles.md` |
| A component (Button, Dialog, Select, Menu, ...) | `references/components/<name>.md`; form controls in `input.md` and `controls.md` |
| Cards, grids, progress indicators, code, JSON and QR codes | `references/components/surfaces.md` |
| Masks, ranges, ratings, color, file controls and nested selection | `references/components/fields.md` |
| Carousels, steps, popovers, dialogs and floating windows | `references/components/panels.md` |
| Period pickers, time slots and shared schedules | `references/components/periods.md` |
| Series, financial, hierarchical and flow charts | `references/components/plots.md` |
| Native widgets, system controls, native handles, embedding a third-party view | `references/components/native.md` |
| Embedded browser, WebView2, WKWebView, HTML previews | `references/components/webview.md` |
| Window options, title bar, tray, file dialogs | `references/window.md`, `references/components/titlebar.md` |
| Pickers, notifications, secure storage, elevation, i18n, RTL, push, purchases | `references/platform.md` |
| Android/iOS specifics, Java bridge | `references/mobile.md` |
| Screen readers, focus, contrast and text size | `references/accessibility.md` |
| Dates, calendars, time zones, date pickers | `references/datetime.md`, `references/components/datepicker.md`, `references/components/calendar.md` |
| Sign-in with Google, Microsoft, Okta, any OpenID provider; passkeys | `references/auth.md` |
| Rich text editing, chat composers, mentions, Markdown in and out | `references/components/richeditor.md` |
| Charts: line, bar, pie, funnel, gauge, heatmap, sparklines | `references/components/charts.md` |
| Combobox (async), MultiSelect and tag input, @mentions in a field, emoji picker | `references/components/selection.md` |
| Command palette (Mod+K) | `references/components/palette.md` |
| Form validation, required markers, error summary, unsaved changes | `references/forms.md` |
| Microphone and speaker streams, devices, voice processing for calls | `references/audio.md` |
| Screen capture and screen sharing | `references/screencap.md` |
| Showing video frames: remote video, decoded streams, self view | `references/video.md` |
| Playing video and audio files and streams, captions | `references/media.md` |
| Voice and video calls, data channels over WebRTC | `references/rtc.md` |
| Ringing with the system call screen (CallKit, ConnectionService), VoIP pushes | `references/telecom.md` |
| Notifications with buttons, reply, threads, channels, badges | `references/notifications.md` |
| Work while the app is in the background or closed (sync, refresh) | `references/background.md` |
| Goroutines, `Post`, `AfterLayout` | `references/threading.md` |
| Global state, routing | `references/state.md`, `references/routing.md` |
| Slow frames, `Memo`, long lists | `references/performance.md` |
| Custom components, portals, kit helpers | `references/extending.md` |
| Driving the running app from an agent | `references/mcp.md` |
| CLI commands, `giode.toml`, signing, CI, packaging | `references/cli/commands.md`, `references/cli/config.md`, `references/cli/distribution.md` |

## Mental model

- **The view function runs every frame.** `app.Run(func() giode.Element { ... })` rebuilds
  the element tree from plain Go state each frame. Plain variables are state; there's no
  virtual DOM or diffing.
- **Native widgets are optional.** GOX imports `github.com/xmhrnx/giode/v2/native`
  on demand for tags like `<native.Button onClick={save}>Save</native.Button>`.
  Use typed `onChange` props, `<option>` children for choices and stable keys for
  reordered controls. For a custom `<native.View widget={panel} />` keep the
  same widget pointer outside the view. Borrow handles only inside
  `View.WithHandle`. Check backend support and provide a `fallback` for media,
  maps and custom views. Build Linux widgets with the current Giode CLI for
  X11 child window support. See `references/components/native.md` for lifecycle,
  permissions and platform-specific tags.
- **Platform files** can share exported names in `dock/ios.gox`, `dock/android.go`,
  `dock/windows.gox`, `dock/linux.go`, `dock/macos.gox` and `dock/web.gox`. Use the Giode CLI
  to select the target. Both extensions work on all six platforms.
- **Build for browsers** with `giode build web` or serve locally with `giode run web`.
  Keep the existing `main`, `App.Run`, GOX or Go view, state and callbacks. The default
  DOM backend uses HTML controls and CSS. Go starts once per page load in WebAssembly.
  No web entry point, web config, Node.js or additional source files are required.
  Dependencies must support js/wasm without cgo. Use platform files for native-only
  operations. A custom Gio layout gets an individual WebGL drawing surface. Set
  `[web]` `renderer = "canvas"` only for a full-window Gio surface.
  Use `State.Set` and `app.Post` for background updates. Keep file dialogs,
  clipboard, sharing, media, camera, audio, screen capture, WebRTC, notifications,
  auth and passkeys in shared code. Use the same Giode packages and GOX handlers
  across targets. Reserve `/web` for browser-specific operations. Use HTTPS,
  request permissions from a user gesture and handle unsupported capabilities.
  Browser paths are page-local. Leave the screen capture source empty. Use a
  same-origin OAuth callback and keep secrets on the server. For Web Push set
  `web.vapid_public_key`, then send the endpoint and keys to your server.
  See `references/web.md` for browser limits and examples.
- **Giode's documentation website** is a separate HTML, CSS and JavaScript site.
  From the repository root run `node web/build.mjs`, then `node --test web/test/*.test.mjs`.
  Serve `web/dist/site/` with a static server. Only the live gallery uses Giode.
  The homepage, Examples and apps release use `web/site/catalog/projects.go`.
  Check app websites against their published homepages and platforms against
  their `giode.toml`. Keep the README app table and icons in sync. Both site
  versions use the current catalog at deployment.
- **Embed web content** with `<webview url={address} style={{Width: "fill", FlexGrow: 1}} />`
  or `html={trustedDocument}`. GOX imports the package on demand. Go uses
  `webview.New` from `github.com/xmhrnx/giode/v2/ui/components/webview`.
  Keep a `webview.Controller` outside the view and pass `controller={&browser}`
  for navigation. Give reordered views stable keys. Use `onError` for missing
  runtimes and native Wayland. See `references/components/webview.md` for
  platform setup, overlay behavior and iframe restrictions. Keep OAuth in `auth`.
- For GOX forms, build `<form onSubmit={save}>` once with `<errorSummary />`,
  `<input name="email" label="Email" required email />` and `<button submit>Save</button>`.
  Bind with `bind={f}` for reset or dirty tracking. Use `<field>` for other controls.
  Named inputs register themselves. See `references/forms.md`.
- **Stateless elements are built every frame; stateful components are created once.**
  `giode.Box`, `Row`, `Stack`, `Text` are cheap values. Components that hold input or
  animation state (`giode.Button`, `giode.Input.Text`, `giode.Dialog`, `giode.Menu`,
  `giode.Scroll`, `giode.Tabs`, ...) are created once, outside the view (or per item with
  `giode.Keyed(scope, id, func() *T { ... })`), and laid out every frame. Recreating
  one each frame loses its state: clicks and typing stop working.
- **Everything UI runs on one goroutine.** The view, `Layout` methods and event handlers
  (`OnClick`, `OnChange`) run there. Background work hands results back with `app.Post(fn)`.
  Changing data the current frame is still reading (deleting the clicked row) goes in
  `giode.AfterLayout(fn)`. Blocking calls (`files.Open`, `files.Pick`, `files.PickFolder`,
  `files.Save`, `elevate.Restart` prompts) must run in a goroutine, never in a click handler.
- **Lengths are dp.** `Width`, `Padding`, `FontSize`, `Gap`, `BorderRadius` are density
  independent; `Width: -1` / `Height: -1` fill the available space.
- **One import for the App and the UI; a package per platform service.** `giode` re-exports
  `app` (`giode.New`, `giode.Config`, `*giode.App` = `*app.App`) and `ui` (elements, components,
  styles). OS services are packages taking the app: `system/files` (`files.Open`, `files.Pick`),
  `system/share`, `system/open` (`open.URL`), `system/notification`, `system/haptic`,
  `system/power`, `system/securestore`, `system/device`, `system/elevate`, `media/sound`,
  `services/passkey`, and the rest under `system/`, `media/` and `services/`. Deeper UI
  packages live under `ui/` (`github.com/xmhrnx/giode/v2/ui/components/titlebar`).
- **Raw Gio is always reachable**: `giode.Raw(func(gtx giode.Context) giode.Dimensions)` (`giode.Context`/`Dimensions` are Gio's layout types, so custom components need no Gio import),
  `app.RunRaw`, `app.Window()`.

## Minimal app

Use GOX for new view code. A tag is a Go expression in a `.gox` file. Use
`<button>Click</button>` in an assignment, argument, or return. Attach fluent event
handlers with `onClick={handler}` or `onChange={handler}`. Pass named constructor
arguments (`<Pagination total={20} />`), quoted strings (`placeholder="Email"`),
and component methods (`disabled`, `lines={1, 3}`, `noTabMenu={}`) as attributes.
Never append a field or method to a GOX tag, even a parenthesized one.
Write the whole expression in Go if you need to chain methods.
Use `<menu bind={m}>` to append child items to an existing menu. A props struct
with a `Label` or `Text` string can receive child text while other strings use
their defaults. Use named props and nested children for custom functions too. Given
`func Chip(label, theme string) giode.Element`, write
`<design.Chip theme="theme.success">{design.Tr("End-to-end encrypted")}</design.Chip>`.
Apply the same rules to methods, function fields and local bindings. A single struct
or pointer argument can receive exported fields, including `Children []giode.Element`,
regardless of its name. A `func() giode.Element` child is evaluated on demand.
Use either the body or the `children` prop. Use `<giode.Button>` to select the
framework control when a local component has the same name.
Use scoped children for builder APIs, such as `<Accordion><item title="Help"><text>Details</text></item></Accordion>`.
Create stateful controls once.
For desktop call timing, run `giode dev` with a matching CLI and framework. Record an
interaction in **Profiler**. Functions shows inclusive timings for Go and GOX calls
in the main module, Calls shows individual invocations, and Frames shows build and
render timings. See `references/cli/commands.md` for limits.

For memory, start with `giode memory -app -sort growth -html memory.html`
on the matching source checkout. Repeat the suspect interaction and inspect
the closest allocation lines. Omit `-app` for runtime and dependency sites.
Assignment hints cannot establish ownership. For explicit sizes use the
optional `devtools/memory.TrackSlice` or `TrackBytes` on every change.
Keep names stable and free of private data. Compare process RAM with the Go
heap before attributing growth to Go. See `references/performance.md`.

Run `giode fmt -w .` to format views and `giode test ./...` to test the module.

```gox
package main

import (
	"image"

	"github.com/xmhrnx/giode/v2"
)

func main() {
	count := 0
	btn := <button onClick={func() { count++ }}>Add</button>

	app := giode.New(giode.Config{Title: "Counter", Size: image.Pt(480, 320), Resizable: true, FollowSystemTheme: true})
	if err := app.Run(func() giode.Element {
		return <stack style={{Width: "fill", Height: "fill", Align: "center", Justify: "center", Gap: 12}}>
			<text style={{FontSize: 20}}>Count: {count}</text>
			{btn}
		</stack>
	}); err != nil {
		panic(err)
	}
}
```

## Layout and styling essentials

- `giode.Box(st, kids...)` is a flex container (`FlexDirection`, `Align` incl.
  `AlignStretch` for equal-height cards, `Justify`, `Gap`, `Wrap`, `FlexGrow`); `Row` and `Stack` are horizontal and vertical boxes.
- Absolute positioning: `Position: giode.PositionAbsolute` with `Top/Left/Right/Bottom`.
  An offset of 0 means unset; use `giode.Flush` for an explicit 0. `ZIndex` orders paint
  and input.
- **Use string styles in GOX.** Write `<box width="50%" padding="8 16" />`
  or `style={{width: "37.5%", gap: "12dp"}}`. Every property accepts a
  string, including string variables. Use the style block when a component
  prop has the same name. Percentages use the parent's available space.
  For Go, use typed `WidthPct: 50` or `giode.ParseStyles(map[string]string{...})`.
  See `references/gox.md` for the accepted forms.
- **Zero means unset** throughout `Styles`. An all-zero `Padding` on a component falls back
  to its default and `Merge` keeps the base's; use `giode.NoInset` for an explicit zero.
- Insets: `giode.UniformInset(n)`, `giode.SymmetricInset(h, v)`, `giode.Inset{Top:, Right:,
  Bottom:, Left:}`; `Start`/`End` follow the reading direction (left/right, swapped right to left).
- Start with unstyled controls. Rows center children vertically by default. Choose gaps and
  page padding. Text and icons inherit color and fall back to `theme.text`.
- Choose `Config{Theme: giode.ThemeOcean, FollowSystemTheme: true}` or call
  `giode.SetTheme` with a preset from `giode.Themes()`. Presets include Slate (default),
  Ocean, Forest, Ember, Rose, Iris, Sand and Graphite. Set both palettes before
  overriding a mode with `giode.SetPalette`. See `references/styles.md`.
- Keep the default native OS frame for themed windows. Customize `giode.ThemedFrame()`
  or palette fields `TitleBar`, `TitleText`, `FrameBorder`. Windows fullscreen hides
  native controls. Maximize to keep them. See `references/window.md`.
- Colors are CSS strings (`"#1e293b"`, `"rgb(...)"`, named) or theme tokens
  (`"theme.surface"`, `"theme.text"`, `"theme.primary/0.5"`) that follow `giode.SetMode`
  (light/dark) and `giode.SetPalette`. `""` / `"currentColor"` inherit the text color.
- Translucent colors blend in linear light and look brighter than in CSS. For tints use
  `giode.Mix(fg, bg, t)`: with a theme token it returns a `color-mix(...)` value that
  follows theme switches, so it can be computed once.
- Box shadows: `BoxShadow: giode.BoxShadow{Y: 8, Blur: 24, Color: "#00000066"}`.
- Custom drawing: `giode.Canvas(st, func(p *giode.Painter) { p.Arc(...); p.Sector(...);
  p.Path()... })` in dp, angles clockwise from 12 o'clock.
- Overlays: `Dialog`, `Sheet`, `Drawer` and `Menu` paint over the window and take no layout space;
  place them anywhere in the tree. Portals (`elements.RegisterPortal...`) render popups
  above everything.
- Responsive: `giode.Responsive(giode.Breakpoint{MaxWidth: 600, Name: "compact", View: ...}, ...)`
  and `giode.Compact()`.

## Components at a glance

`Button`, `IconButton`, `CopyButton`, `Input.Text/Checkbox/Slider/Select/Switch/Segmented/
AutoComplete`, `Chip`, `Badge`, `Avatar`, `Tabs`, `Accordion`, `Pagination`, `Progress`,
`Spinner`, `Tooltip`, `Menu` (context menus, menu bars, submenus), `Dialog`, `Sheet`,
`Drawer`, `Toaster`, `TitleBar`, `Scroll`, `VirtualList`, `LazyList`, `LazyGrid`,
`TreeView`, `Swipeable`, `Transition`, `AppShell`, `Image`, `Icon` (Material, SVG,
IconVG), `Markdown`, `RichText`, `Table`, `Canvas`. Constructors and options are in
`references/components/`.

Use `<card>` and `<group>` for themed panels and wrapping actions. Supply
`<step>` inside `<stepper>`, `<slide>` inside `<carousel>`, and a trigger followed
by one content child inside `<popover>`. `<rangeSlider>` reports two `float32`
fractions. Keep pickers, sliders, editors and navigation controls outside the
view callback. The Go names for `<backgroundImage>` and `<collapse>` are
`BackdropImage` and `Collapsible`.

For large galleries, create `<lazyGrid count={count} minCellWidth={160} item={tile} style={{Gap: 8}} />`
once. Cells default to squares. Set `cellHeight` for a fixed row height.
For a gradient progress fill, set `Styles.BackgroundGradient` to `giode.Linear(...)`.
With `ContentUnderTitleBar`, use `<titleBar window={app} title="Photos" nativeButtons={} />`.
On Windows the native buttons determine the integrated bar height.

## Platform features (on `*giode.App` unless noted)

Use `open.Reveal(ctx, app, path)` to select a file in Explorer or Finder,
`open.With` for the default app, and `share.Share` for sharing.

File dialogs `files.Open`/`files.OpenMany`/`files.Save`/`files.Pick` (`PickedFile.Path` on desktops),
`files.PickFolder`, `files.PickPhoto`, `files.PickPhotos` (several, upright JPEGs), `files.PickMedia` (photos and videos as original files, the Photos picker on iOS), taking a photo (`takephoto.Take`) and saving to the gallery (`gallery.Save`) and dictation (`dictate.Start`) in opt-in packages so only apps using them carry the camera, photo library and microphone code,
`files.SaveToDownloads`, `files.OpenDownloads`, `open.Folder`, `ReadClipboardImage`, `sound.Play` (with `sound.EncodeWAV` for tones made in code); `share.Share` (`share.Files` for several);
receiving shares (`Config.OnShareReceived` with giode.toml's `app.share_target`); `notification.Notify` (`notification.RequestPermission`, `ErrNotificationsOff`); `open.URL`; clipboard; `power.KeepAlive`,
`power.KeepScreenOn`; `Tray` (`SetCloseToTray`, `SetMinimizeToTray` at runtime); start at login
(`SetLaunchAtLogin`, `LaunchAtLogin`, `giode.LaunchedAtLogin()`, `Config.StartInTray`; MSIX
needs `[windows.msix] startup_task = true`); window control (`Minimize`, `Maximize`, `SetFullscreen`,
`SetAlwaysOnTop`, `MoveTo`, `Screen`, `RequestClose` - closes like the system button, honouring close-to-tray); `elevate.IsElevated()` and `elevate.Restart` (UAC,
pkexec, macOS admin prompt); single-instance lock (`Config.SingleInstanceLock`); context
actions in file managers; secure storage; push, in-app purchases and review prompts in
sub-packages; a live camera viewfinder with analysis frames, capture, torch and focus in
`camera`; on-device text recognition in `ocr`; fingerprint/Face ID in `biometric`; the print
dialog in `printing`; Android's Wi-Fi multicast lock in `multicast` (all in `references/platform.md`);
pinch-to-zoom and pan with `giode.Zoomable` (`references/components/zoom.md`); Android Java calls through `github.com/xmhrnx/giode/v2/system/android`
(`android.CallBool(class, method, sig, args...)`).

## Translations and right-to-left

- Opt in with `Config.Intl: &giode.IntlOptions{Dir: "locales"}` (or `FS:` an embedded
  folder, required on Android, iOS and the web): `locales/en.json`, `fa.json`, ... mapping
  keys to text with `{placeholders}` or plural forms.
- `giode.Intl(key, data)` fills placeholders from a map, a struct or name/value pairs; a
  `count` picks the plural form. `giode.SetLocale("fa")` switches at runtime.
- Giode's own strings (window buttons, edit menu, ...) are translated for ~40 languages;
  override them with `giode.*` keys in your files.
- In a right-to-left locale the whole UI mirrors automatically. Use `Inset{Start:, End:}`,
  `giode.SideStart`/`SideEnd`, `giode.ToastBottomEnd` for direction-aware placement.
  Custom components: `kit.RTL(gtx)`, `kit.MirrorRTL`, `kit.GlyphChevronForward`.

## Code organization and clean code

Follow these rules for every Giode app and component you write or change. They apply on
top of the code's existing conventions; when a project already has a structure, keep it.

**One component per file.** Each component - a function returning an `Element`, a
stateful struct with a `Layout` method, or a fluent builder - lives in its own file named
after it in snake_case: `FileCard` in `file_card.go`, `SettingsDialog` in
`settings_dialog.go`. The component's private helpers, option types and constants stay in
its file; anything shared by several components moves to its own file (`theme.go`,
`format.go`). Don't add a second component to an existing file, even a small one; create
a new file. Go reads some file name endings as build constraints: a name ending in `_` and an
OS or architecture (`_windows.go`, `_linux.go`, `_js.go`, `_ios.go`, `_android.go`,
`_arm64.go`, and `_test.go`) builds only there, so a `NewWindow` dialog in
`new_windows.go` or a `ChatAndroid` card in `chat_android.go` silently vanishes from
other builds. Name such files differently (`new_window_dialog.go`, `android_chat.go`).

**Project structure.** Separate the UI from the work it shows:

```
myapp/
  main.go            # giode.New, Config, app.Run: wiring only, no UI or logic
  giode.toml         # app metadata for the CLI
  assets/            # icons, images, fonts (embedded with //go:embed)
  locales/           # en.json, fa.json, ... (Config.Intl)
  internal/
    <domain>/        # the app's logic: no Giode imports, unit-tested on its own
  ui/
    app.go           # the root view and the top-level state it owns
    theme.go         # palette, shared colors, sizes and style helpers
    screens/         # one file per screen or page
    components/      # one file per reusable component
    platform/        # platform-specific code, split by build tag (_android.go, _windows.go, ...)
```

Smaller apps may flatten `ui/` into one package, but keep one component per file and
keep logic out of the UI package.

**Clean code.**
- Views are pure: a view function reads state and returns elements. No file or network
  I/O, no blocking calls and no state changes while building the tree; do the work in event
  handlers or goroutines and hand results back with `app.Post`.
- Create stateful components once (in a constructor such as `newSettingsDialog(app)`) and
  keep them in the struct that owns them; never in the view.
- Keep functions short and single-purpose: split a view longer than about 40-60 lines into
  named components.
- Name things for what they are and do (`saveRecoveredFiles`, `fileRow`), not how they're
  built; exported names get doc comments that say what they do, and comments explain why,
  not what.
- Put styles that repeat in `theme.go` (theme tokens, `giode.Mix` tints, shared `Styles`
  values) instead of copying literals; use theme tokens rather than hard-coded colors so
  light and dark modes work.
- Handle every error: show it to the user (toast, dialog, inline message) or return it;
  never drop it silently.
- No dead code, commented-out code or unused parameters; no global mutable state except
  `giode.State` values meant to be shared.
- Platform-specific code goes behind build tags in separate files, with a stub for the
  other platforms, never `runtime.GOOS` switches scattered through views.
- Run `gofmt`, `go vet` and `go test ./...` before finishing; test logic in `internal/`
  packages, and UI behavior with laid-out elements and semantics (see "Inspecting a running
  app").

## Inspecting a running app

Start any Giode app with `GIODE_MCP=1` (or `Config.MCP: true`): an MCP server on
`http://127.0.0.1:7600/mcp` (`MCPOptions.Host`/`Port`, `GIODE_MCP_PORT`) exposes the UI
tree, screenshots, clicks, typing and scrolling. Use it to check a change visually instead
of guessing. For headless tests, lay elements out with a `layout.Context` and read
`elements.BeginSemantics()`/`EndSemantics()` node bounds; `gioui.org/gpu/headless` renders
pixels where a GPU (or Mesa with `EGL_PLATFORM=surfaceless`) is available.

## The CLI

Install: `go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main` (or the install
scripts in the Giode CLI README).

| Command | What it does |
| --- | --- |
| `giode new [dir]` | Scaffold a project (asks for platforms, id, name; `-y` skips) |
| `giode dev` | Watch the desktop app with the element picker, function profiler and frame timeline in a separate window |
| `giode memory` | Track sampled heap growth in an optimized build, inspect assignment hints and export HTML or pprof |
| `giode run [target]` | Build and run: desktop by default, `android` (device), `ios-sim`, `web` |
| `giode build [target...]` | Build into `dist/<platform>`; no target builds this computer's platform. Targets: `android`, `aab`, `ios`, `ios-sim`, `macos`, `dmg`, `windows`, `windows-installer`, `msix`, `winget`, `linux`, `deb`, `rpm`, `appimage`, `flatpak`, `web`, `desktop`, `all`. `-release` signs |
| `giode doctor` | What this computer is missing per platform, with install commands |
| `giode ci` | Write `.github/workflows/release.yml` from `[ci]` in giode.toml; rerun with `-f` after changing `[ci]` instead of editing the workflow |
| `giode release` | Update feed for desktop auto-update |
| `giode init` | Add a giode.toml to an existing Go module |
| `giode cert`, `giode keystore`, `giode sign` | Windows/macOS certificates, the Android keystore, signing a file |
| `giode bump`, `giode manifest`, `giode devices`, `giode licenses`, `giode links` | Version bumps, manifest and Info.plist preview, connected devices, open-source notices, app-link files |
| `giode upgrade`, `giode clean`, `giode version` | Update the CLI, remove build caches, print the version |

For unsigned macOS apps from Linux or Windows via WSL 2, use the Linux CLI
inside Linux. Run `giode doctor install macos` with the user's Xcode archive
(`GIODE_XCODE` for unattended setup) and then `giode build macos`.
Giode uses xtool 2 beta. `GIODE_XTOOL_SDK` can select an existing absolute
`darwin.xtoolsdk` path. Keep iOS, signing, notarization, DMGs and store
packages on macOS.

`giode.toml` holds `[app]` (name, id, version, build, icon, platforms, tags, ldflags),
`[android]` (permissions, keystore, `icon_foreground`/`icon_background`/`icon_monochrome`,
`java` sources, `application_attributes`, dependencies), `[ios]`, `[macos]`, `[windows]`,
`[linux]`, `[web]`, `[native]` (shared libraries bundled per OS), `[update]` (desktop
auto-update), `[privacy]`, `[[context_actions]]`, `[[file_types]]`, `[ci]` (`trigger`,
`test`, `setup`, `arch`, `windows_msys2`). The CLI builds against a patched copy of Gio (window fixes, Android frame
pacing); `references/cli/distribution.md` lists the patches. Read `references/cli/config.md`
for every key before editing giode.toml.

## Gotchas (each cost real debugging time)

- A stateful component recreated inside the view loses its state; create it once or use `Keyed`.
- App-wide shortcuts belong in `giode.Shortcuts(giode.Shortcut("Mod+T", fn), ...)` (or
  `Config.OnKey` / `giode.OnKey` for raw keys), which only see keys nothing else took; a catch-all `key.Filter` in the view steals keys from fields and dialogs.
- Blocking dialogs called from a click handler deadlock; call them from a goroutine and `Post` the result.
- `Padding: UniformInset(0)` is "unset"; use `giode.NoInset`.
- Offsets of 0 are unset; use `giode.Flush`.
- Mixed colors computed once from fixed hex values don't follow theme switches; mix theme tokens.
- Translucent overlays look too bright; use `Mix` for opaque tints.
- Text uses the embedded Go fonts by default (Latin, Greek and Cyrillic), falling back to
  system fonts; register a font with `giode.RegisterFont` for Arabic, Hebrew, CJK, ...
- Wrapping a component in a `widget.Clickable` clips what it paints, shadows included; use
  `kit.LayoutClickable` or `giode.Pressable`.
- On Android and iOS there are no folders beside the app: embed translations and assets
  with `//go:embed`.
- The CLI's Android icon: without `icon_foreground`, `app.icon` is shrunk into the 66dp
  safe zone; draw your own layers for full control.
