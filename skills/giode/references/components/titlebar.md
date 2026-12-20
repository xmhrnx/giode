# TitleBar

A custom window title bar for frameless windows: a drag handle with the title, an optional
icon and menus, and minimize / maximize-restore / close buttons.

Place controls inside `<leading>` and `<trailing>` when building a title bar
in GOX. Each group passes its child elements to the corresponding Go method.
Groups may repeat, and each appends its elements in declaration order.

```gox tab="GOX"
app := giode.New(giode.Config{
	Title:     "My app",
	Frameless: true, // drop the OS title bar
	Resizable: true,
})

bar := <titleBar window={app} title="My app" borderWidth="1" borderColor="theme.border" icon={<icon width="16">logo</icon>}>
	<leading><fileMenu.Trigger>{fileButton}</fileMenu.Trigger></leading>
	<trailing>{accountButton}</trailing>
</titleBar>

app.Run(func() giode.Element {
	return <stack width="fill" height="fill">{bar}{content()}</stack>
})
```
```go tab="Go"
app := giode.New(giode.Config{
	Title:     "My app",
	Frameless: true, // drop the OS title bar
	Resizable: true,
})

bar := giode.TitleBar(app, "My app", giode.Styles{BorderWidth: 1, BorderColor: "theme.border"}).
	Icon(giode.Icon("logo", giode.Styles{Width: 16})).
	Leading(fileMenu.Trigger(fileButton)). // menus after the title
	Trailing(accountButton)                 // controls before the window buttons

app.Run(func() giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Height: -1}, bar, content())
})
```

For an editor showing the open file's name between the menus and the window buttons:

```gox tab="GOX"
bar := <titleBar window={app} title="Editor" titlePlacement={giode.TitleBarTitleCenter} titleMaxWidth={320}>
	<leading>{fileTrigger}{editTrigger}{viewTrigger}</leading>
</titleBar>
```
```go tab="Go"
bar.Leading(fileTrigger, editTrigger, viewTrigger).
	TitlePlacement(giode.TitleBarTitleCenter).
	TitleMaxWidth(320)
```

Create it once and lay it out every frame at the top of the window. Don't set
`Config.Draggable`: the bar is the drag handle, so only it moves the window.

## Behavior

- Dragging empty bar space moves the window. On Windows the bar is a real caption, so
  double-clicking maximizes and dragging to a screen edge snaps (Aero Snap); elsewhere the
  bar handles double-click itself.
- The maximize button shows a restore glyph while the window is maximized, following
  `App.WindowState()`, whether the change came from the app or the user.
- Everything placed in `Leading`/`Trailing` stays clickable inside the drag area.
- When the window loses focus, the title and buttons dim, as native title bars do.
- On macOS a click on the bar of a window that isn't in front works at once - the close
  button closes, a tab switches, a drag moves the window - as on a native title bar. A click
  elsewhere in such a window only brings it forward, as in other Mac apps.
- A frameless window keeps its resize borders on Windows.
- When the leading and trailing elements don't all fit, the ones nearest the middle go
  into a "•••" button's panel: the trailing ones first, then the leading ones. The title
  shrinks first, ending in an ellipsis.
- An element wrapped in `giode.TitleBarFlex(el, min)` - a DocTabs strip, a search field -
  shrinks to the room the others leave instead, down to `min` dp (120 when 0), and goes into
  the panel only when even that doesn't fit; the other elements go there first. DocTabs
  narrows its tabs, then scrolls them:

  ```go
  tabs := giode.DocTabs()
  bar := giode.TitleBar(app, "Editor").Leading(fileMenu, giode.TitleBarFlex(tabs, 0))
  ```

## Options

| Method | Effect |
| --- | --- |
| `Icon(el)` | Element before the title. |
| `Leading(els...)` | Elements after the title: menus, tabs, search. |
| `Trailing(els...)` | Elements before the window buttons. |
| `Variant(v)` | `TitleBarWindows` (default: square buttons on the right, red close hover), `TitleBarMac` (traffic lights on the left, centered title), `TitleBarGNOME` (round gray buttons on the right, centered bold title) or `TitleBarKDE` (bare glyphs on the right, round close hover). `giode.TitleBarSystemVariant()` returns the one for the system the app runs on. |
| `Hide(buttons...)` | Removes `TitleBarMinimize`, `TitleBarMaximize` and/or `TitleBarClose`. |
| `OnClose(fn func() bool)` | Runs on close; return `false` to keep the window open (unsaved changes). Otherwise the button closes as the system's does (`App.RequestClose`), hiding to the tray with `CloseToTray`. |
| `Title(s)` | Replaces the title. |
| `TitlePlacement(p)` | `TitleBarTitleAuto` (default: before the menus for the Windows look, centered over the bar for the Mac look), `TitleBarTitleStart` (before the menus) or `TitleBarTitleCenter` (centered in the space after the menus, between them and the trailing elements). The title takes no presses, so that space still drags the window and double-clicks to maximize. |
| `TitleMaxWidth(dp)` | Caps the title's width; it ends in an ellipsis past it. |
| `Styles(st)` | Replaces the styles: solid in a window, a transparent fade over fullscreen video. |
| `Press(button)` | Performs a button's action programmatically. |
| `NativeButtons()` | Use with `NativeFrame.ContentUnderTitleBar`. On Windows 11 22H2 and later, the bar matches the native buttons even when `Height` is set. On macOS it reserves room for the traffic lights. See [Native frame](../window.md#native-frame). |

Styles: `Background` (default `theme.surface`), `Color` (title and glyphs, default
`theme.text`), `Height` (default 36dp, 28dp for the Mac look, actual caption button height with Windows native buttons), `FontSize`, `FontWeight`,
`Padding`, and `BorderWidth` + `BorderColor` for a line under the bar.

## Window state

The bar uses these `App` methods, which are also available on their own:

```go
app.WindowState()   // WindowNormal, WindowMinimized, WindowMaximized, WindowFullscreen
app.Maximized()
app.ToggleMaximize()
app.Fullscreen()
app.SetFullscreen(on)
app.Focused()

giode.Config{OnWindowStateChange: func(s giode.WindowState) { ... }}
```

With `TitleBarMac`, the green button enters and leaves full screen, as on macOS, and
Option-click zooms (maximizes) instead, when the bar's window can go full screen
(`TitleBarFullscreener`: `Fullscreen() bool` and `SetFullscreen(on bool)`, which `*App` and
`*PortalWindow` have). The other looks maximize.

To build your own bar, mark its area with `kit.DragArea(gtx, size)` *before* laying out its
contents; buttons inside carve themselves out with `kit.BlockDrag`. Call `elements.FirstClickArea(size)` there too, so that on
macOS its buttons work at the first click while the window is in the background.
