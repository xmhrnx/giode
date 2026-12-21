# Native widgets

Use a system text field for OS editing behavior, a platform date picker, or a
control supplied by another SDK. Native widgets share the window with Giode
elements and the optional [WebView](webview.md). Giode positions them and the
platform handles input and drawing.

The package is optional. GOX imports it when you use a `native.` tag. For Go
code and callbacks that name `native.View`, import
`github.com/xmhrnx/giode/v2/native`. Ordinary `<button>` and `giode.Button`
keep using the Giode renderer.

## Edit a name

Keep the data in Go. Giode reuses each mounted control when a view function
runs again. A stable `key` keeps focus and in-progress edits attached to the
right control if siblings move.

```gox tab="GOX"
var name string
app.Run(func() giode.Element {
	return <stack style={{Gap: 8}}>
		<native.TextInput
			key="name"
			placeholder="Your name"
			accessibilityLabel="Name"
			value={name}
			onChange={func(s string) { name = s }}
			autoFocus={true}
			style={{Width: "fill"}}
		/>
		<native.Button key="save" disabled={name == ""} onClick={func() { save(name) }}>
			Save
		</native.Button>
	</stack>
})
```
```go tab="Go"
var name string
app.Run(func() giode.Element {
	return giode.Stack(giode.Styles{Gap: 8},
		native.TextInput("Your name", giode.Styles{Width: -1}).
			Key("name").AccessibilityLabel("Name").Value(name).
			OnChange(func(s string) { name = s }).AutoFocus(true),
		native.Button("Save").Key("save").Disabled(name == "").
			OnClick(func() { save(name) }),
	)
})
```

## Choose an option

Use `<option>` children or `options={labels}` with a `[]string`. Both forms
use zero-based indexes. Event handlers belong on the tag.

```gox tab="GOX"
picker := <native.Select value={period} onChange={func(i int) { period = i }}>
	<option>Day</option>
	<option>Week</option>
	<option>Month</option>
</native.Select>
```
```go tab="Go"
picker := native.Select([]string{"Day", "Week", "Month"}).
	Value(period).OnChange(func(i int) { period = i })
```

## Controls and values

The names below follow `native.` in GOX and Go. Every Go constructor accepts
an optional final `giode.Styles` argument. `onChange` receives one value of
the listed type. Changing the Go value updates the widget without firing an
extra change event.

| Control | Input | Event |
| --- | --- | --- |
| `Button`, `FloatingActionButton` | Child text or `label`, Go takes the label | `onClick` · `func()` |
| `TextInput`, `TextArea`, `PasswordInput`, `SearchField` | `placeholder` and `value`, Go takes the placeholder | `string` |
| `Checkbox` | Child text or `label` and `checked`, Go takes the label | `bool` |
| `Switch` | `checked`, optional `label` where supported | `bool` |
| `Slider` | `value` from 0 to 1 | `float32` |
| `Progress` | `value` from 0 to 1, Go takes the fraction | Display only |
| `Select`, `SegmentedControl` | Options and `value`, Go takes `[]string` | `int` |
| `Calendar`, `DatePicker` | `value` as a calendar day | `time.Time` in local time |
| `TimePicker` | `value` with hours and minutes | `giode.TimeOfDay` |

Use the platform namespace to request a specific implementation. The
corresponding Go packages live under `github.com/xmhrnx/giode/v2/native/`.

| GOX | Go |
| --- | --- |
| `<native.ios.SegmentedControl options={labels} />` | `ios.SegmentedControl(labels)` |
| `<native.macos.SearchField placeholder="Find" />` | `macos.SearchField("Find")` |
| `<native.windows.Calendar />` | `windows.Calendar()` |
| `<native.linux.Calendar />` | `linux.Calendar()` |
| `<native.android.FloatingActionButton onClick={add}>+</native.android.FloatingActionButton>` | `android.FloatingActionButton("+").OnClick(add)` |

## Platform support

| Target | Implementation and differences |
| --- | --- |
| Windows | Win32 common controls. Switch uses a checkbox. Search uses an edit control. |
| macOS | AppKit controls, including NSSearchField and NSSegmentedControl. |
| iOS | UIKit controls. Checkbox uses UISwitch. Give the wheel selector and inline calendar extra height. |
| Linux | GTK 3 on X11 or XWayland. Build with the current Giode CLI for safe X11 window teardown. Plain `go build`, older CLI builds, native Wayland and missing GTK use the fallback. The time control uses hour and minute spinners. |
| Android | Android views, date and time dialogs, and a circular button for the floating action. The CLI includes the Java helper when this package is imported. |
| WebAssembly | Live DOM controls in both renderers. Calendar uses the browser date input and segments use a select menu. |

Segmented controls use a Giode replacement outside Apple platforms and browsers. The
portable floating action button uses a regular button outside Android.
Platform-specific tags use the fallback on other systems.

### Maps, documents, video and camera

| GOX | Go | Native backend |
| --- | --- | --- |
| `<native.Map latitude={lat} longitude={lon} />` | `native.Map(lat, lon)` | MapKit on macOS and iOS. Coordinates are degrees. |
| `<native.PDF url={document} />` | `native.PDF(document)` | Apple PDFKit for local `file:///` URLs. On the web a sandboxed frame depends on browser PDF support and embedding policy. |
| `<native.Video url={source} />` | `native.Video(source)` | AVKit on Apple, Android VideoView, or HTML video. Use an absolute URL allowed by the platform. |
| `<native.Camera />` | `native.Camera()` | Apple, Android and browser preview. On the web the browser asks permission when mounted and releases the camera on removal. |

Declare the camera usage description or Android camera permission in the
[mobile configuration](../mobile.md). The preview does not request access
or record footage. Only load trusted documents and media. Platform codecs,
network rules, and file access still apply. Use an explicit fallback for
these views on unsupported targets. A successful mount does not guarantee
that a remote resource will load or play.

## Fallbacks

`giode.Config{NativeFallback: native.FallbackGiode}` is the default. It
substitutes the corresponding Giode control where available. For widgets
without an equivalent, the slot stays empty and Giode reports the failure.
`native.FallbackHidden` reserves the space silently. `native.FallbackError`
reports a failure through `onError` or the app logger and leaves the slot
empty. A supplied `onError` receives mount failures in all modes.

A per-widget `fallback` takes priority over the default replacement. It
appears on the next frame after a failed mount. Change the key to retry,
for example after a permission grant.

```gox tab="GOX"
preview := <native.Camera
	key="preview"
	fallback={<text>Camera preview unavailable</text>}
	onError={func(err error) { log.Print(err) }}
	style={{Width: "fill", Height: 240}}
/>
```
```go tab="Go"
preview := native.Camera(giode.Styles{Width: -1, Height: 240}).
	Key("preview").Fallback(giode.Text("Camera preview unavailable")).
	OnError(func(err error) { log.Print(err) })
```

## Lifetime and native access

Keys are unique within a window. Without a key, identity follows the order
of native controls. Removing a widget, switching its kind or replacing its
parent window releases the old object. `hidden={true}` keeps it mounted.
Use `onMount` to obtain a `native.View` and `onUnmount` to clear references.

```gox tab="GOX"
var field native.View
search := <native.SearchField
	key="search"
	placeholder="Find"
	onMount={func(v native.View) { field = v }}
	onUnmount={func() { field = native.View{} }}
/>
```
```go tab="Go"
var field native.View
search := native.SearchField("Find").Key("search").
	OnMount(func(v native.View) { field = v }).
	OnUnmount(func() { field = native.View{} })
```

Call `field.Focus()` or `field.WithHandle(func(h uintptr) { ... })` on
the Giode UI goroutine. A detached view returns `native.ErrDetached`.
The callback runs on the owning thread. Use the handle only inside the
callback. It represents a child HWND, GtkWidget pointer, NSView, UIView,
or local JNI view reference. In a `_js.go` file, use
`field.WithElement(func(node js.Value) { ... })` for DOM access.
In a `_windows.go` file, `windows.WithButton(view, func(b windows.Button) { b.SetShield(true) })`
exposes the Win32 elevation shield. The shield is a visual hint only.

### Embed a third-party widget

Implement `native.Widget` on a pointer. Keep one instance per mounted view,
created outside the view function. Use the same pointer on every frame.

```gox tab="GOX"
panel := <native.View key="panel" widget={panelWidget} style={{Width: "fill", Height: 300}} />
```
```go tab="Go"
panel := native.New(panelWidget, giode.Styles{Width: -1, Height: 300}).Key("panel")
```

| Method | Responsibility |
| --- | --- |
| `Mount(native.Host) error` | Save the host. Use `host.Run(func(parent uintptr) { ... })` for window-thread work. Release partial allocations before returning an error. |
| `Update(native.Bounds)` | Position the widget using `Frame` and clip it to `Clip` in window pixels. `Scale` is pixels per dp. |
| `SetVisible(bool)` | Show or hide the child. The initial state is hidden. |
| `Unmount()` | Disconnect listeners and destroy the child on the correct thread. |

Use `host.Post` to send SDK events to Giode. Implement `Focus() error` or
`WithHandle(func(uintptr)) error` to expose those operations on your widget.
Avoid waiting for the Giode UI goroutine from a native callback.

### Layout limits

Native controls sit above the canvas. Giode clips them to rectangular
viewports and hides a control while an overlapping Giode portal is open.
Avoid overlapping native siblings or relying on canvas transforms, rounded
clipping, opacity, or a shared tab order across the two focus systems.
Set size and spacing in Giode. OS themes, fonts, accessibility labels,
and tint support vary by control. Use a visible label where appropriate.
