# Architecture

## Layout

```
giode.go, reexport.go
    The root package: a single import that re-exports packages app and ui
    (reexport.go is generated: go generate; internal/cmd/reexport).
app/
    The App: New, Config, Run, the window and its state, the frame loop,
    menus, the tray, portal windows, clipboard, accessibility preferences
    host/            Window-free platform services for custom hosts: KeepScreenOn,
                     KeepAwake, LockInstance, ServeClipboard
ui/
    The re-exported UI names and Frame, without App or gioui.org/app: for custom hosts
    styles/          Styles, Merge, and properties/ (one file per CSS property)
    elements/        Stateless building blocks (Box, Row, Stack, Text, Canvas, ...)
    components/      One directory per component; kit/ has helpers for custom ones
    fonts/ i18n/ router/ state/ form/ richdoc/ formula/ datetime/ shortcut/
system/
    The operating system: files, share, open, notification, haptic, power,
    securestore, settings, device, elevate, background, biometric, printing,
    spellcheck, telecom, multicast, android, pty, update, crash
media/
    Playback (package media itself), sound, audio, camera, video, gallery,
    takephoto, screencap, ocr, dictate
services/
    auth, passkey, push, store, review, support, rtc, mcp
internal/
    Platform code shared by the packages above (internal/platform/...), the
    bridge they reach the App through (apphost), generators (cmd/)
examples/
    Example apps
```

## Adding a property

1. Create `ui/styles/properties/<name>.go` with the type, constants and resolution logic.
2. Add the field to `Styles` in `ui/styles/styles.go`.
3. Add the overlay rule to `Merge` in `ui/styles/merge.go`.
4. Consume it in `elements` (or the relevant component).
5. Re-export constants from `reexport.go` if useful.

## Adding a component

1. Create `ui/components/<name>/` with one file per function/struct.
2. Stateful components hold Gio widgets (`widget.Clickable`, `widget.Editor`, gestures)
   and are created once with a `New` constructor.
3. Build visuals out of `elements` (dogfooding) and raw Gio where needed.
4. Accept `styles.Styles` where sensible, using `styles.Merge` for defaults.
5. Use the `ui/components/kit` helpers (color shading, overlay clamping) — the same
   helpers the built-in components use.
6. Re-export from `reexport.go`.

See [extending.md](extending.md) for the full recipe for custom components.

## State model

Immediate mode rebuilds the tree every frame, so persistent state lives in the stateful
handles, never in the view function. Stateless elements keep no state at all.
