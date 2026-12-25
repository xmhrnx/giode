# Giode

[![Go Reference](https://pkg.go.dev/badge/github.com/xmhrnx/giode/v2.svg)](https://pkg.go.dev/github.com/xmhrnx/giode/v2)
[![CI](https://github.com/xmhrnx/giode/actions/workflows/ci.yml/badge.svg)](https://github.com/xmhrnx/giode/actions/workflows/ci.yml)

<p align="center">
  <img src="docs/images/tour.gif" width="900" alt="A Giode task app: adding a task, checking items off, switching to the light theme and between views">
</p>

**Giode is CSS-style styling and ready-made components for [Gio](https://gioui.org), Go's GPU-drawn UI toolkit.**
Lay out with flex, gap and padding, then style with radius, gradients, shadows and themes,
all as plain Go structs. Gio draws the UI on the GPU on Windows, macOS, Linux, Android and iOS.
Run `giode build web` on the same app for browser controls and CSS with your Go
logic running in WebAssembly. Add optional
[native widgets](docs/components/native.md) for system controls such as
`<native.TextInput />`, or a [WebView](docs/components/webview.md) for a page
inside your window.

The app above is [`examples/tour`](examples/tour/main.go), about 150 lines. See the
[apps built with Giode](#apps-built-with-giode) for larger projects.

Save this counter as `main.gox` and run it with the development CLI (`giode run`). The website shows
GOX and Go side by side. A component such as `<Pagination total={20} onChange={loadPage} />`
calls `giode.Pagination(20).OnChange(loadPage)`.
[Go and GOX examples](https://giode.dev/next/#/docs/getting-started)

```gox
package main

import "github.com/xmhrnx/giode/v2"

func main() {
	count := 0
	button := <button onClick={func() { count++ }}>Click me</button>

	app := giode.New(giode.Config{Title: "Hello", Theme: giode.ThemeOcean, FollowSystemTheme: true})
	app.Run(func() giode.Element {
		return <stack style={{Width: "fill", Height: "fill", Gap: 12, Align: "center", Justify: "center"}}>
			<text style={{FontSize: 20}}>Clicked {count} times</text>
			{button}
		</stack>
	})
}
```

## How it compares

|  | **Giode** | **Gio** | **Fyne** | **Wails** |
| --- | --- | --- | --- | --- |
| Drawing | Gio, on the GPU | On the GPU | Its own renderer (OpenGL) | The system webview |
| UI written in | Go and GOX | Go | Go | HTML, CSS and JS, with a Go backend |
| Styling | CSS-like properties on every element, with light and dark theme tokens | Code: you draw each widget; a Material theme for the basic ones | An app-wide theme; a custom look per widget means writing a widget | CSS |
| Layout | Flex rows and stacks, gap, padding, positioning, breakpoints | `layout.Flex`, `Inset`, `Stack` | Containers (Border, Grid, VBox, …) | CSS |
| Components | 40+, from buttons to virtual lists, tree views, menus, sheets and toasts | A handful; you build the rest | A large standard set | The web's |
| Model | Immediate: the view is rebuilt from your state each frame; components keep their own | Immediate | Retained widget tree, with data binding | Your frontend framework's |
| Platforms | Windows, macOS, Linux, Android, iOS, web | The same, plus FreeBSD and OpenBSD | The same, plus BSD | Windows, macOS, Linux |
| Packaging | `giode` CLI: installers, MSIX, DMG, deb, rpm, AppImage, Flatpak, APK, AAB, IPA, PWA, signing | `gogio`: APK, IPA, web | `fyne` CLI: packages and store builds | `wails` CLI: app bundles, NSIS installer |

**Coming from Gio:** Giode is Gio with styling, components and app services on top, not a
replacement for it. Every Giode element is a Gio widget, and `giode.Raw` puts any Gio
layout function in a Giode tree, so existing Gio code keeps working.

**Pick something else when:**

- You want a stable API today. Fyne is mature, with a large community. Giode is in alpha
  and its API still changes between releases.
- You'd rather own every pixel and dependency. Use plain Gio, which Giode builds on anyway.
- Your team already has a web frontend or wants npm packages. Wails runs it in a webview,
  on the desktop only.

## Install

```sh
go get github.com/xmhrnx/giode/v2
```

Requires Go 1.26 or later. On Linux, Gio needs the usual development packages (Wayland,
X11, EGL, Vulkan headers); see [Gio's install guide](https://gioui.org/doc/install).

The Giode framework and [CLI](cli/) share one Go module and release tag.

The CLI creates projects and builds and
runs them on every platform:

```sh
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main
giode new myapp && cd myapp && giode dev
```

Mobile builds can also use Gio's `gogio` tool directly; see [docs/mobile.md](docs/mobile.md).

## Apps built with Giode

Browse [all example apps](https://giode.dev/#/examples) or open a project below.
The weekly [Apps release](https://github.com/xmhrnx/giode/releases/tag/apps)
collects available installers and packages. Each repository has its own release history.

| App | What it does | Platforms | Project |
| --- | --- | --- | --- |
| [GoPlay](https://github.com/xmhrnx/goplay) | A video player for people who just want to watch something. | Windows, macOS, Linux | [Website](https://goplay.giode.dev/) |
| [GoCode](https://github.com/xmhrnx/gocode) | A coding agent that doesn't eat your RAM. | Windows, macOS, Linux, Android, iOS | [Website](https://gocode.giode.dev/) |
| [Orchard](https://github.com/xmhrnx/orchard) | Keep every git repository on your computer up to date and in good shape. | Windows, macOS, Linux | [Website](https://orchard.giode.dev/) |
| [Serverus](https://github.com/xmhrnx/serverus) | Manage remote servers: SSH terminals, files, monitoring, services and Docker in one app. | Windows, macOS, Linux, Android | [Website](https://serverus.giode.dev/) |
| [AnyFile](https://github.com/xmhrnx/anyfile) | Tells you what any file really is, and lets you explore everything inside it. | Windows, macOS, Linux | [Website](https://anyfile.giode.dev/) |
| [Pocket Agent](https://github.com/xmhrnx/pocket-agent) | A private AI workspace for Android, iPhone and iPad. | Android, iOS | [Website](https://pocket-agent.giode.dev/) |
| [Silicon DB](https://github.com/xmhrnx/silicondb) | The specifications of every processing chip, from every manufacturer and era. | Android, iOS | [Website](https://silicondb.giode.dev/) |
| [Gedanken](https://github.com/xmhrnx/gedanken) | Physics from motion to black holes, with the math and the history. | Android, iOS | [Website](https://gedanken.giode.dev/) |
| [Design Tool](https://github.com/xmhrnx/DesignTool) | Design interfaces, build interactive prototypes and export layouts to code. | Windows, macOS, Linux | [Website](https://designtool.giode.dev/) |
| [GoPDF](https://github.com/xmhrnx/GoPDF) | A fast, native PDF editor: annotate, organize, merge, split and protect PDFs. | Windows, macOS, Linux | [Website](https://gopdf.giode.dev/) |
| [TouchUp](https://github.com/xmhrnx/touchup) | Upscale images, video and audio with AI engines that run on your own computer. | Windows, macOS, Linux | [Website](https://touchup.giode.dev/) |
| [Sonora](https://github.com/xmhrnx/sonora) | A speech studio — text to speech and speech to text — with no code and no setup. | Windows, macOS, Linux, Android, iOS | [Website](https://sonora.giode.dev/) |
| [DataDoc](https://github.com/xmhrnx/remanance) | Free, open-source data recovery, plus tools for disk space, duplicates, sync and renaming. | Windows, macOS, Linux, Android, iOS | [Website](https://datadoc.giode.dev/) |
| [GoEncode](https://github.com/xmhrnx/goencode) | Remux, encode and transcode media in batches with ffmpeg. | Windows, macOS, Linux, Android | [Website](https://goencode.giode.dev/) |
| [MiddleMan](https://github.com/xmhrnx/middlelan) | See every connection, know every device: a network monitor for your computer and your LAN. | Windows, macOS, Linux, Android | [Website](https://middleman.giode.dev/) |
| [EasySend](https://github.com/xmhrnx/easysend) | Send files, folders and text between any devices — nearby, across the internet, or to someone without the app. | Windows, macOS, Linux, Android, iOS | [Website](https://easysend.giode.dev/) |
| [GoScan](https://github.com/xmhrnx/doclens) | A document scanner that finds the page, flattens it and makes it searchable. | Android, iOS | [Website](https://goscan.giode.dev/) |
| [NoiseFree](https://github.com/xmhrnx/noisefree) | Real-time AI noise removal for your microphone, on any GPU and any CPU. | Windows, macOS, Linux | [Website](https://noisefree.giode.dev/) |
| [Profile Manager](https://github.com/xmhrnx/ProfileManager) | Switch sign-ins between accounts for CLIs and desktop apps. | Windows, macOS, Linux | [Website](https://profilemanager.giode.dev/) |
| [GoDownload](https://github.com/xmhrnx/GoDownload) | Manage downloads, torrents and video streams, and play files while they download. | Windows, macOS, Linux | [Website](https://godownload.giode.dev/) |
| [Crucible](https://github.com/xmhrnx/crucible) | Generate images and video locally with models that run on your own hardware. | Windows, macOS, Linux, Android, iOS | [Website](https://crucible.giode.dev/) |
| [Coffer](https://github.com/xmhrnx/coffer) | Store signing certificates, provisioning profiles and CI secrets in an encrypted project vault. | Windows, macOS, Linux | [Website](https://coffer.giode.dev/) |
| [ModMan](https://github.com/xmhrnx/ModMan) | Organize game mods, track versions and manage dependencies. | Windows, macOS, Linux | [Repository](https://github.com/xmhrnx/ModMan) |
| [Mssg](https://github.com/xmhrnx/Mssg) | Send private messages and make encrypted peer-to-peer calls without an account. | Windows, macOS, Linux, Android, iOS | [Repository](https://github.com/xmhrnx/Mssg) |
| [Reliquary](https://github.com/xmhrnx/reliquary) | Protect photos, files and notes in an encrypted vault on your phone. | Android, iOS | [Repository](https://github.com/xmhrnx/reliquary) |

## Features

- **Elements and styling**: `Box`, `Row`, `Stack`, `Text`, `Table`, `Divider`, `Raw`, with
  40+ CSS-like properties (flex layout, gaps, padding, borders, gradients, shadows,
  transforms, transitions) in dp, and `OnHover`/`OnClick` on any box.
- **Components**: Button, IconButton, the form controls under `Input` (Text, Checkbox,
  Slider, Select, AutoComplete), Tabs, Scroll, VirtualList, TreeView, Dialog, Drawer, Menu
  with nested submenus, Tooltip, Toaster, Accordion, Pagination, AppShell, TitleBar for
  frameless windows, Transition, Progress, Spinner, icons and images.
- **Responsive layouts**: `Responsive` breakpoints in dp, with `giode.Compact()` telling
  any component inside which layout is active.
- [Eight themes](docs/styles.md#themes) include light and dark palettes, styled controls,
  matching native desktop frames where supported, and Android system bars.
  [Try the live theme switcher](https://giode.dev/next/#/gallery/themes).
- **State and routing**: `State[T]`, an observable value safe to use from any goroutine;
  a `Router` with history, links and the Back button.
- **Window**: size bounds, frameless and draggable windows, fullscreen, start state, icon,
  single-instance lock, clipboard, file drop, lifecycle callbacks and runtime actions.
- **Mobile**:
  - Back and Escape close the topmost dialog, drawer, menu or picker, then go back through
    the router; `HandleBack` adds your own handlers.
  - Touch-friendly defaults: 48dp touch targets, long-press tooltips, taps that land
    anywhere in a text field, on-screen keyboard types, and pickers that open as a bottom
    sheet on narrow screens.
  - `files.Open`/`files.Save` through the system picker, `share.Share` through the share sheet, and
    `OnBackground`/`OnForeground` for saving before Android pauses the app.
- **Performance**: `Memo` replays unchanged parts of the UI from cache, so large views stay
  cheap to redraw.
- **Automation**: a built-in [MCP](https://modelcontextprotocol.io) server lets AI agents
  inspect, click, type into, scroll, resize and screenshot the running app, and read its
  frame times.
- **Extensible**: write your own components with the same kit the built-ins use, or drop to
  raw Gio with `Raw`, `RunRaw` and `App.Window()`.

## Examples

```sh
go run ./examples/tour        # the task app at the top of this page
go run ./examples/hello       # a minimal app
go run ./examples/showcase    # every element and component
go run ./examples/workbench   # a file browser: TreeView, VirtualList, file drop, toasts
go run ./examples/mcp         # the MCP server
```

`titlebar`, `transitions` and `custom` show frameless windows, animations and custom
components.

## Documentation

The full documentation is in [`docs/`](docs/index.md), also published as a website:

- [Getting started](docs/getting-started.md)
- [Web builds](docs/web.md) — the DOM backend, platform files and optional browser APIs.
- [GOX views](docs/gox.md) — JSX-like, case-insensitive tags in `.gox` files. Run or build the app with the Giode CLI.
- [Window configuration](docs/window.md): config fields, files, sharing, Back button,
  background and foreground
- [Mobile (Android)](docs/mobile.md): building with gogio, permissions, storage, testing
  phone layouts on a desktop
- [Elements](docs/elements.md) and [style properties](docs/styles.md)
- [Components](docs/components/README.md)
- [Global state](docs/state.md), [routing](docs/routing.md) and
  [threading](docs/threading.md)
- [Rendering performance](docs/performance.md)
- [MCP server](docs/mcp.md)
- [Extending the library](docs/extending.md), [architecture](docs/architecture.md) and
  [low-level access](docs/low-level.md)

## Continuous integration

[Giode and CLI CI](https://github.com/xmhrnx/giode/actions/workflows/ci.yml) runs when
a pull request opens or reopens. Branch and tag pushes start no workflows, including
updates to open pull requests. To test a later commit, select **Run workflow** in GitHub Actions.

Publishing a GitHub release for a `v2.*` tag starts [Release Giode and CLI](.github/workflows/release.yml).
It tests the project, uploads the CLI archives and [deploys the docs](web/README.md#deploy-to-giode-dev).
You can also run the release workflow manually with an existing tag.

## Agent skill

[`skills/giode`](skills/giode) is a skill for AI coding agents (Claude Code and others that
read `SKILL.md`): Giode's mental model, the CLI, code organization rules and the gotchas,
with the documentation bundled in `references/`. Install it for every project with:

```sh
mkdir -p ~/.claude/skills && cp -r skills/giode ~/.claude/skills/
```

`go generate` in the repository root refreshes `references/` from `docs/`.

## License

Apache License 2.0; see [LICENSE](LICENSE).
