# Platform services

Services apps reach outside their window: links, the safe area, the system theme, device
details, haptics, notifications, staying awake, secure storage, pickers, the camera, text
recognition, biometrics, printing and dictation.
File dialogs, sharing, the Back button and background/foreground callbacks are in
[window.md](window.md). To embed system controls or another SDK's view inside
a Giode layout, see [native widgets](components/native.md).

Each service is a package of its own, imported where it's used, and most take the app as an
argument (`*giode.App`, the same type as `*app.App`):

| Package | Holds |
| --- | --- |
| `github.com/xmhrnx/giode/v2/system/files` | file dialogs, file, folder, photo and media pickers, Downloads |
| `github.com/xmhrnx/giode/v2/system/share` | the share sheet |
| `github.com/xmhrnx/giode/v2/system/open` | links, files in their default app, folders in the file manager |
| `github.com/xmhrnx/giode/v2/system/notification` | notifications, simple (`Notify`) and rich (`Show`) |
| `github.com/xmhrnx/giode/v2/system/haptic` | haptic feedback |
| `github.com/xmhrnx/giode/v2/system/power` | keeping the screen on and the app running |
| `github.com/xmhrnx/giode/v2/system/securestore` | secrets in the platform's credential store |
| `github.com/xmhrnx/giode/v2/system/settings` | saved settings and progress |
| `github.com/xmhrnx/giode/v2/system/device` | the device's memory, form factor, OS and model |
| `github.com/xmhrnx/giode/v2/system/elevate` | administrator rights |
| `github.com/xmhrnx/giode/v2/system/...` | `background`, `biometric`, `printing`, `spellcheck`, `telecom`, `multicast`, `android`, `pty`, `update`, `crash` |
| `github.com/xmhrnx/giode/v2/media/...` | `sound`, `audio`, `camera`, `video`, `gallery`, `takephoto`, `screencap`, `ocr`, `dictate`, and `media` itself (players) |
| `github.com/xmhrnx/giode/v2/services/...` | `auth`, `passkey`, `push`, `store`, `review`, `rtc`, `mcp` |

The clipboard, safe area, theme and window state stay on the App: `app.SetClipboard`,
`app.ReadClipboardImage`, `giode.SafeArea()`, `Config.FollowSystemTheme`.

| | Android | iOS | macOS | Windows | Linux | Web |
| --- | --- | --- | --- | --- | --- | --- |
| `open.URL` | ✓ | ✓ | ✓ | ✓ | ✓ (`xdg-open`) | ✓ |
| `SafeArea`, `EdgeToEdge` | ✓ | ✓ | no insets | no insets | no insets | CSS safe-area insets |
| `FollowSystemTheme`, `SystemDarkMode` | ✓ | ✓ | ✓ | ✓ | ✓ (XDG portal) | ✓ |
| `device.Get` | ✓ | ✓ | ✓ | ✓ | ✓ | form factor, platform and approximate memory where exposed |
| `haptic.Play` | ✓ | ✓ | – | – | – | Vibration API |
| `notification.Notify` | ✓ | ✓ | ✓ | ✓ | ✓ | Notifications API |
| `power.KeepScreenOn` | ✓ | ✓ | ✓ | ✓ | ✓ | Screen Wake Lock |
| `power.KeepAlive` | manifest entry (see below) | ~30 s | ✓ | ✓ | ✓ (logind) | – |
| `securestore` | Keystore | Keychain | Keychain | DPAPI | Secret Service | – |
| `settings` package | ✓ | ✓ | ✓ | ✓ | ✓ | local storage |
| `files.Pick` | ✓ | ✓ | ✓ | ✓ | ✓ (portal) | ✓ |
| `PickedFile.Path` | – | – | ✓ | ✓ | ✓ | page-local |
| `files.PickFolder` | – | – | ✓ | ✓ | ✓ (portal, zenity, kdialog) | directory selection |
| `elevate.Restart` | – | – | admin prompt | UAC | pkexec | – |
| `files.PickPhoto` / `takephoto.Take` | ✓ / ✓ | ✓ / Info.plist key | file / – | file / – | file / – | file / capture hint |
| `files.PickPhotos` (several) | ✓ | ✓ (iOS 14+) | files | files | files | files |
| `files.PickMedia` (originals) | ✓ (Photo Picker) | ✓ (iOS 14+) | files | files | files | files |
| `gallery.Save` | Pictures (Android 10+) | Photos, Info.plist key | ~/Pictures | Pictures | XDG Pictures | download |
| `camera` package (live preview) | Camera2 | AVFoundation, Info.plist key | AVFoundation | Media Foundation | Video4Linux | getUserMedia |
| `audio` package (streams) | AudioRecord, AudioTrack | audio units, Info.plist key | audio units | WASAPI | PulseAudio, PipeWire | Web Audio |
| `ocr` package | ML Kit (CLI builds) | Vision | Vision | Windows.Media.Ocr | Tesseract (installed) | TextDetector where available |
| `biometric` package | BiometricPrompt (9+) | Face ID / Touch ID | Touch ID | Windows Hello | fprintd | – |
| `printing` package | print service (PDF) | print panel | print panel | Print verb | print portal (PDF), `lp` | browser print dialog |
| `dictate.Start` | ✓ | Info.plist keys | – | – | – | SpeechRecognition where available |
| `share.Share` (`share.Files` too) | share sheet | share sheet | share picker | share sheet | reveal / clipboard | Web Share, including files where supported |
| `ReadClipboardImage` | ✓ | ✓ | ✓ | ✓ | `wl-paste` or `xclip` | ✓ (async clipboard) |
| `sound.Play` | AudioTrack | AVAudioPlayer | NSSound | PlaySound (one at a time) | `pw-play`, `paplay` or `aplay` | Web Audio |
| `OnShareReceived` (share target) | `app.share_target` | share extension, `app.share_target` | – | – | – | installed PWA with `app.share_target` |
| `files.SaveToDownloads` | Download (Android 10+) | Documents, in Files | Downloads | Downloads | XDG Downloads | download |
| `files.OpenDownloads` / `open.Folder` | ✓ / – | Files app | Finder | Explorer | `xdg-open` | – |
| `open.Reveal` | – | – | select in Finder | select in Explorer | select item or open folder | – |
| `open.With` | `ACTION_VIEW` | "Open in…" menu | default app | default app | OpenURI portal or `xdg-open` | supported previews in a new tab |
| `multicast` package | Wi-Fi multicast lock | not needed | not needed | not needed | not needed | – |

See [Shared platform APIs](web.md#shared-platform-apis) for browser permission,
origin, file lifetime and device requirements.

"–" means the call returns `ErrNotSupported` (or, for `haptic.Play`, does nothing). The iOS
code is compiled in CI but hasn't run on a device.

## Links

```go
err := open.URL(ctx, app, "https://gioui.org")
```

Opens the link in the app that handles it. Only `http`, `https`, `mailto`, `tel` and `sms`
links are opened, so a link in untrusted content (a model's reply) can't reach local files
or scripts. `RichText` and `Markdown` links open through it unless they have their own
`OnLink`. To keep a page inside your layout, use the optional
[WebView](components/webview.md). For sign-in, use [auth](auth.md), which
opens the platform's authentication session or browser.

## Safe area and keyboard

`giode.SafeArea()` returns the insets covered by system UI (status bar, navigation bar,
notch, and on iOS the keyboard) in dp. By default the view is laid out inside them; with
`Config.EdgeToEdge` it covers the whole window and you pad with `SafeArea()`. On Android
the window shrinks for the keyboard, so content at the bottom stays above it either way. On
iOS (with the giode CLI's Gio patches) the window keeps its full height and the keyboard is
the bottom inset: an edge-to-edge app pads its bottom - a composer, a bottom bar - with
`SafeArea().Bottom` to stay above it.
`app.HideKeyboard()` hides the keyboard and clears focus.

## System theme and device

`Config.FollowSystemTheme` sets the theme mode from the platform's light/dark appearance
at startup and when it changes (checked every few seconds and whenever the window regains
focus); `Config.OnSystemThemeChange` is called on changes. `giode.SystemDarkMode()` reads
it once.

`device.Get()` returns `TotalRAM`, `Class` (phone, tablet - a window whose shorter side is
at least 600dp - or desktop), `OS`, `OSVersion` and `Model`.

## Haptics and notifications

```go
haptic.Play(haptic.Success) // Light, Medium, Heavy, Success, Warning
err := notification.Notify(app, "Research finished", "3 sources, 2 minutes")
```

`OnLongPress` plays `haptic.Heavy`. On Android, haptics follow the user's touch feedback
setting. `notification.Notify` asks for permission the first time on iOS, macOS and Android 13+, and
shows that notification if the user allows; while notifications stay off it returns
`ErrNotificationsOff` (the user can turn them on in the system's notification settings for
the app). `notification.RequestPermission` asks at a moment the app chooses - when the user
turns a notification setting on, say - and reports whether they're allowed. On Android,
`power.KeepAlive` asks too: its foreground-service notification needs the permission. On iOS and
macOS notifications show as banners while the app is in front too, which the system
otherwise hides; macOS needs an app bundle (a `giode build`, not `go run`). Windows and Linux
use `gioui.org/x/notify`.

## Sounds

`sound.Play` plays a short sound - a chime when a task is done, an alert - and returns
straight away, without waiting for it to finish. It takes the contents of a WAV file: PCM
samples of 8, 16, 24 or 32 bits, or 32-bit floats, mono or stereo. Embed one, or make one
in code with `sound.EncodeWAV`, which turns samples from -1 to 1 into a 16-bit mono WAV:

```go
const rate = 44100
volume := 0.6 // from the app's settings, 0 to 1
samples := make([]float32, rate/4) // a quarter of a second
for i := range samples {
	t := float64(i) / rate
	fade := 1 - float64(i)/float64(len(samples))
	samples[i] = float32(volume * 0.3 * fade * math.Sin(2*math.Pi*520*t)) // soft and low
}
err := sound.Play(sound.EncodeWAV(samples, rate))
```

Scale the samples for the volume; there's no separate setting. Sounds overlap, except on
Windows, where a new sound stops the one still playing. It's an error for data that isn't
such a WAV, and `ErrNotSupported` where nothing can play it.

| Platform | Plays through |
| --- | --- |
| Windows | `sound.Play` (winmm) |
| macOS | `NSSound` |
| iOS | `AVAudioPlayer` in the ambient session: mixed with other audio, silent in silent mode |
| Android | `AudioTrack`, as a notification sound |
| Linux | `pw-play` (PipeWire), `paplay` (PulseAudio) or `aplay` (ALSA), whichever is installed |
| Web | Web Audio; browsers play sound only once the user has interacted with the page |

## Staying awake

`power.KeepScreenOn(app, true)` keeps the screen on while the app is shown, for on-device
generation the user is watching.

`release, err := power.KeepAlive(app, "Researching")` keeps work running: desktops don't go to
idle sleep, and iOS grants its short background grace period (about 30 seconds).

On Android it starts a foreground service, which keeps the app running after it leaves
the screen and shows an ongoing notification with the reason; tapping it brings the app
back. Call it while the app is shown (Android doesn't let a backgrounded app start one),
and call `release` when the work is done. The service is in giode's helper, but Android
only runs a service the app's manifest declares:

```xml
<uses-permission android:name="android.permission.FOREGROUND_SERVICE"/>
<uses-permission android:name="android.permission.FOREGROUND_SERVICE_DATA_SYNC"/>
<application ...>
	<service android:name="org.giode.mobile.KeepAliveService"
		android:foregroundServiceType="dataSync" android:exported="false"/>
</application>
```

The [giode CLI](https://github.com/xmhrnx/giode/tree/main/cli) adds them when `giode.toml` has
`keep_alive = true` under `[android]`; gogio alone can't. Without the declaration
`power.KeepAlive` returns an error wrapping `ErrNotSupported`; keep the app open with
`power.KeepScreenOn` and save progress in `OnBackground` as a fallback. Android 15
limits `dataSync` services to six hours a day, after which the service stops.

## Sleep and wake

`Config.OnSuspend` runs when the computer is about to sleep and `Config.OnResume` when it
woke: close connections and save state before, reconnect after.

```go
app := giode.New(giode.Config{
	OnSuspend: func() { conn.Close() },
	OnResume:  func() { go reconnect() },
})
```

Both run on the UI goroutine. On Linux (systemd-logind) the sleep waits for `OnSuspend` to
return, for up to the system's delay (usually 5 seconds); Windows
(`PowerRegisterSuspendResumeNotification`) and macOS (`NSWorkspace`) don't wait. Phones
don't report sleep: use `OnBackground` and `OnForeground` there.

## Saved settings and progress

Package `settings` keeps small values across restarts: preferences, progress, the last
opened file. They're JSON in `settings.json` in the app's data directory (a folder of its
own under the user's config directory on desktops, the app's private files on Android and
iOS) and in local storage on the web.

```go
import "github.com/xmhrnx/giode/v2/system/settings"

settings.Save("theme", "dark")
theme := settings.Value("theme", "light") // the default when nothing is saved

// A State that loads its saved value on start and saves itself on every change:
var progress = settings.Bind("progress", map[string]bool{})

progress.Update(func(done map[string]bool) map[string]bool {
	next := maps.Clone(done)
	next["kepler"] = true
	return next
})
```

- Values are anything `encoding/json` encodes: strings, numbers, structs, maps, slices.
  `Value` returns the default when the saved value doesn't decode as the type asked for.
- Every change writes the whole document at once, atomically (a new file renamed into
  place), so a crash never leaves it half written. It's meant for kilobytes, not a database.
- `settings.Default` is the app's store, with `Get`, `Set`, `Delete`, `Has` and `Keys`;
  `settings.Open(path)` makes another at a path of your own, and `BindTo` binds to it.
- The methods may be called from any goroutine. They don't encrypt: keep tokens and keys in
  `securestore` (below).

## Secure storage

```go
securestore.Service = "com.example.pocketagent" // set once, before use
err := securestore.Set("anthropic.key", []byte(key))
key, err := securestore.Get("anthropic.key") // ErrNotFound if unset
err = securestore.Delete("anthropic.key")
```

Values live in the platform's credential store: the Android Keystore (AES-GCM with a key
that never leaves the device), the Keychain (on iOS accessible after first unlock, this
device only), DPAPI-encrypted files on Windows, and the Secret Service (GNOME Keyring,
KWallet) on Linux. Calls can block - a Linux keyring may prompt to unlock - so keep them
off the UI goroutine.

## Picking files and photos

```go
picked, err := files.Pick(ctx, app, files.PickOptions{Types: []string{"image/*", "application/pdf"}, Multiple: true})
for _, f := range picked {
	fmt.Println(f.Name, f.MIME, f.Size) // "Q3 report.pdf", "application/pdf", 182345
}

photo, err := files.PickPhoto(ctx, app, files.PhotoOptions{Source: files.PhotoLibrary, MaxSide: 2048})
```

`PickedFile` is an `io.ReadCloser` with `Name`, `MIME` (from the extension, or sniffed from
the content) and `Size` (-1 when unknown). On desktops `Path` is the file's absolute path,
for work that needs the file rather than a stream (a disk image read at random offsets); on
iOS it's the picker's copy in the app's temporary directory; it's empty on Android.
On the web the path points to a page-local file. `files.PickFolder` can return a
snapshot of a directory and `files.Save` opens a save dialog or downloads the result.
See [Shared platform APIs](web.md#shared-platform-apis). On iOS and Android `files.Pick` (and `files.OpenMany`) uses the system document picker,
with several files at once when `Multiple` is set.

`files.PickMedia` picks photos and videos, several at once, and returns the original files (HEIC,
MOV ... at full size, not converted), in the order picked: on iOS through the Photos picker
(iOS 14 and later) and on Android through the system Photo Picker (Android 13, or 11 and 12
with the updated media module), neither needing a permission; elsewhere, and on Android
without the Photo Picker, through the file picker for images and videos.

```go
media, err := files.PickMedia(ctx, app, files.MediaOptions{}) // Limit: 0 for any number; Photos, Videos: both by default
```

`files.PickPhoto` returns an upright JPEG scaled to
`MaxSide`: Android's photo picker (Android 13+, the image picker before) or camera, and
PHPicker on iOS 14+, decode HEIC on the device, so HEIC never reaches the app. On desktops
it picks an image file (JPEG, PNG, GIF, WebP). Like `files.Open`, these block: call them
from a goroutine.

Taking a photo with the camera (`Source: files.Camera`) needs the `takephoto` package
imported, so that only apps that take photos carry the camera code (the App Store asks any
iOS app whose binary uses the camera for a purpose string); without it `files.PickPhoto` returns
an error wrapping `ErrNotSupported`. `takephoto.Take(ctx, app, maxSide)` is the same call.
The iOS camera needs `NSCameraUsageDescription` in Info.plist (`ios.usage.camera`; see
[Info.plist keys on iOS](#infoplist-keys-on-ios)); without it it returns an error wrapping
`ErrNotSupported` rather than letting iOS end the app.

```go
import "github.com/xmhrnx/giode/v2/media/takephoto"

photo, err := takephoto.Take(ctx, app, 2048)
```

`files.PickPhotos` picks several at once, up to a limit (0 for as many as the picker allows), in
the order picked, each an upright JPEG scaled to `MaxSide`:

```go
pages, err := files.PickPhotos(ctx, app, files.PhotoOptions{MaxSide: 2400}, 0)
```

Browsers decode selected images with the available image codecs and return JPEGs.
On desktops both decode the file in Go and turn it upright by its EXIF orientation, as the
phones' pickers do.

The `gallery` package adds a picture or video to the gallery: Android's Pictures (Movies
for videos) through MediaStore, Android 10 or later and no permission; the iOS photo
library, asking for add-only access the first time (`ios.usage.photos_add`); the Pictures
folder on desktops. The last argument is the album folder, the app's name when empty. It is
a package of its own so that only apps that save photos carry the photo library code;
picking photos (`files.PickPhoto` above) needs no permission and stays in package files.

```go
import "github.com/xmhrnx/giode/v2/media/gallery"

err := gallery.Save(ctx, app, "/path/page-1.jpg", "Scans")
```

`share.Files{Paths: pages}` shares several files in one share sheet (`share.Share` above
took one). The MIME type is the files' shared type, `image/*` for mixed images, or `*/*`.

`ReadClipboardImage` reads an image from the clipboard - a screenshot, or an image copied
from a browser, a document or an image editor - and returns nil when the clipboard holds no
image. It blocks: call it from a goroutine.

```go
go func() {
	img, err := app.ReadClipboardImage(ctx)
	if err != nil || img == nil {
		return
	}
	attach(img) // an image.Image
}()
```

Windows reads the PNG browsers and editors copy, or the bitmap every copy (and Print Screen)
provides; macOS and iOS read the pasteboard's image (iOS 16 and later tell the user, or ask);
Android reads an image content URI on the clipboard, as its screenshot and gallery apps copy;
the web uses the browser's async clipboard, which needs the page focused and may ask the user.
On Linux it runs `wl-paste` (Wayland) or `xclip` (X11), one of which must be installed;
without either it returns an error wrapping `ErrNotSupported`.

To attach an image when the user presses Ctrl+V (Cmd+V) in a text field, read it from the
field's `OnPaste` hook - see [Input](components/input.md).

## Downloads and folders

`files.SaveToDownloads` copies a file into the Downloads folder, in a subfolder (the app's name
when empty), and returns where it went; a name that's taken gets " (2)" and so on:

```go
dst, err := files.SaveToDownloads(ctx, app, "/tmp/received/photo.jpg", "EasySend")
```

Android 10 and later put it in Download/EasySend through MediaStore, no permission needed,
and return its content URI. iOS has no Downloads: the file goes to the app's Documents
folder, which the Files app shows under On My iPhone when Info.plist has
`UIFileSharingEnabled` and `LSSupportsOpeningDocumentsInPlace` (`[ios.plist]` in
giode.toml, both `true`). Desktops use the user's Downloads folder.

`OpenDownloads(ctx, folder)` shows that folder: the Downloads app on Android, the Files app
on iOS, Finder, Explorer or the file manager on desktops. `open.Folder(ctx, app, path)` opens any
folder on desktops and iOS (inside the app's sandbox); Android has no way to open a folder
and returns `ErrNotSupported`.

## Selecting a file in its folder

Use `open.Reveal` from `github.com/xmhrnx/giode/v2/system/open` for a “Show in folder”
action. Pass the path of the file itself.

```go
if err := open.Reveal(ctx, app, received.Path); err != nil {
	toast.Show(err.Error())
}
```

Explorer and Finder select the item. Linux and BSD request selection through
`FileManager1.ShowItems` and open the containing folder if that fails.
Android, iOS and web return `giode.ErrNotSupported`. Use `share.Share` when
you want the platform's sharing dialog.

## Opening a file in another app

`open.With(ctx, app, path)` opens a file in the app the system picks for its type, as tapping it
in a file manager would, rather than through the share sheet:

```go
go func() {
	if err := open.With(ctx, app, received.Path); err != nil {
		toast.Show(err.Error())
	}
}()
```

Android sends an `ACTION_VIEW` intent with the type guessed from the extension: the user's
default app opens it, or Android asks which app to use. The file is handed over read-only as
a `content://` URI from Giode's own content provider, which `giode build` declares; apps
built some other way hand over a copy in Downloads instead (Android 10 or later). With no
app for the type it returns an error, so offer `share.Share` then. iOS shows the "Open in…" menu
of the apps that open the file, or a Quick Look preview, with its share button, when none
does. Desktops open the file's default app: NSWorkspace on macOS (the sandbox allows it),
ShellExecute on Windows (which asks with "Open with" when the type has no app), and on
Linux the desktop portal's OpenURI, which Flatpak and Snap apps need: the file is handed
over as an open descriptor, so a sandboxed app's files open too, and `open.With` waits for
the portal's answer, returning `ErrCanceled` when the user dismisses its app chooser.
Without a portal it runs `xdg-open`. Browsers can preview text, PDF, raster images, audio and video in a new tab.

`open.URL` refuses `file:` URLs on purpose, so links in untrusted content can't open local
files; `open.With` is the way to open a file the app chose.

## Receiving shares

An app can appear in the system share sheet, for any files and text, and receive what's
shared in `Config.OnShareReceived`, on the UI goroutine:

```go
app := giode.New(giode.Config{
	OnShareReceived: func(s giode.SharedContent) {
		for _, f := range s.Files {
			// f is an open giode.PickedFile: Name, MIME, Size.
			go upload(f) // closes f when done
		}
		if s.Text != "" {
			note.SetText(s.Text) // shared text or a link; s.Subject is a title some apps add
		}
	},
})
```

It runs whether the share started the app or reached it while running. Giode opens the
files as they arrive, so they stay readable after Android's permission to read them ends;
`Path` is empty, and the receiver closes each file.

Turn it on with `share_target = true` under `[app]` in giode.toml:

- Android: the build registers a small activity for `ACTION_SEND` and
  `ACTION_SEND_MULTIPLE`, any MIME type and text. It opens the files, hands them to the app
  and brings it to the front without showing itself.
- iOS: the build compiles, signs and embeds a share extension (bundle ID `<app id>.share`).
  It copies what's shared into an App Group folder (`group.<app id>` by default,
  `ios.app_group` to change it) and opens the app, which picks the share up as it becomes
  active. Device builds need a second provisioning profile for the extension,
  `ios.share_profile`, and both App IDs need the App Group in the developer portal.

## Multicast on Android

Android drops Wi-Fi multicast and broadcast packets (mDNS discovery, LAN game lobbies)
unless an app holds a multicast lock. The `multicast` package takes one; elsewhere it does
nothing:

```go
release, err := multicast.Acquire("discovery")
if err == nil {
	defer release()
}
```

The package adds `CHANGE_WIFI_MULTICAST_STATE` to the manifest itself. Hold the lock only
while discovering: it costs battery.

## Camera

`takephoto.Take` hands over to the system camera app for one shot. For a
viewfinder inside the app (a scanner outlining the page, auto-capture when it's steady, a
QR reader) use the `camera` package:

```go
import "github.com/xmhrnx/giode/v2/media/camera"

cam, err := camera.Open(ctx, app, camera.Options{
	// Small grey frames for analysis, on their own goroutine, at most 15 a second.
	OnFrame: func(f camera.Frame) {
		quad := findPage(f.Image) // f.Image is an upright *image.Gray, 640 px on its long side
		app.Post(func() { outline = quad })
	},
})
defer cam.Close()

view := cam.Preview(camera.PreviewOptions{
	Fill: true, // crop to fill, as camera apps do; tap to focus is on by default
	Overlay: func(gtx giode.Context, toView func(f32.Point) f32.Point) {
		drawQuad(gtx, outline, toView) // frame coordinates (0..1) to the element's pixels
	},
})

jpeg, err := cam.Capture(ctx) // full resolution, upright; the preview keeps running
cam.Torch(true)
cam.Focus(f32.Pt(0.5, 0.3))
```

`Open` asks for the camera permission first if needed (`RequestPermission` asks at a moment
of your choosing) and returns `camera.ErrPermissionDenied` when refused. Frames arrive
upright whichever way the device is held; the front camera's are mirrored. The preview is
drawn by Giode, so anything can be laid over it. `Options` sets the camera
(`Back`/`Front`), the analysis size and rate, `Color` for color frames too (`f.RGBA`, for
encoding into a [call](rtc.md) or a recording), and `OnError` for errors while running
(another app took the camera). On Android it uses Camera2 and closes the camera while the
app is in the background, reopening it on return; the package adds the camera permission
to the manifest. On iOS and macOS it uses AVFoundation; iOS needs `ios.usage.camera`.
Windows uses Media Foundation (Settings, Privacy, Camera must allow desktop apps) and Linux
Video4Linux (the user must be able to read `/dev/video*`, usually through the `video`
group); there `Capture` encodes the latest frame, as webcams stream at their full size.
On computers `camera.Devices(ctx)` lists the cameras and `Options.Device` picks one.

## Text recognition

```go
import "github.com/xmhrnx/giode/v2/media/ocr"

res, err := ocr.Recognize(ctx, pageImage, ocr.Options{Languages: []string{"en-US"}})
app.SetClipboard(res.Text)
for _, line := range res.Lines {
	for _, w := range line.Words {
		pdf.AddInvisibleText(w.Text, w.Box) // a searchable layer, in the image's pixels
	}
}
```

Recognition runs on the device. iOS and macOS use Vision (accurate by default, `Fast` for
camera frames), which reads many scripts; `Languages` lists the ones to expect. Android
uses ML Kit with its Latin-script model bundled into the app (about 4 MB per architecture),
so it works offline and without Google Play services; it needs the giode CLI, which adds
ML Kit from the package's `android_dependencies.txt`. Windows uses Windows.Media.Ocr, in
the languages whose OCR pack is installed (Settings, Time & language, Language), falling back
to the user's languages. Linux uses Tesseract, loaded when the app runs: the user installs
`tesseract-ocr` and a language's data (`tesseract-ocr-deu`...); a language that isn't installed
reads as English, and without Tesseract `Supported()` is false. `RecognizeData` takes JPEG or
PNG bytes. The web backend uses `TextDetector` where available. Check `ocr.Supported()`.

## Biometric unlock

```go
import "github.com/xmhrnx/giode/v2/system/biometric"

if biometric.Available() != biometric.None {
	err := biometric.Authenticate(ctx, app, biometric.Options{
		Reason:        "Unlock your documents",
		AllowPasscode: true, // offer the device PIN as a fallback
	})
	if err == nil {
		unlocked = true
	}
}
```

Android uses BiometricPrompt (Android 9 or later; the package adds `USE_BIOMETRIC` to the
manifest); iOS and macOS use LocalAuthentication. Face ID needs `ios.usage.faceid`;
without it `Authenticate` returns an error instead of letting iOS end the app. Windows uses
Windows Hello (a face, a fingerprint, or the PIN, which it always offers), over the app's
window on Windows 11. Linux uses fprintd's default fingerprint reader for the current user;
fprintd shows no prompt, so show one in the app ("Touch the sensor") while `Authenticate`
waits, and cancel its context to stop. Errors:
`ErrCanceled`, `ErrNotEnrolled`, `ErrLockout`, `ErrFailed`. The prompt only says the
check passed; keep secrets in `SecureSet` and use the check to decide when to read them.

## Printing

```go
import "github.com/xmhrnx/giode/v2/system/printing"

err := printing.Print(ctx, app, "scan.pdf", printing.Options{JobName: "Receipts"})
```

It opens the system's print dialog: Android's print service (PDFs), the print panel on iOS
and macOS (PDFs and images), and on Windows the file's default app's Print command. On Linux
a PDF goes through the desktop portal's print dialog (GNOME's, KDE's); other files, and PDFs
without a portal, go to CUPS's `lp` on the default printer, without a dialog. Browser builds open a print preview for
PDFs and raster images when the browser's built-in viewer permits printing.

## Administrator rights

`elevate.IsElevated()` reports whether the app runs elevated (UAC on Windows, root on Linux
and macOS). `elevate.Restart(app, args...)` asks the user for administrator rights, starts a
new copy of the app with them (with `args`, or this launch's arguments when nil) and quits
this one; it returns `elevate.ErrDeclined` when the user refuses, leaving this copy running.

```go
if !elevate.IsElevated() {
	err := elevate.Restart(app) // UAC, pkexec or the macOS password prompt
}
```

With a `SingleInstanceLock`, the new copy waits for this one to exit and takes the lock
over. Running the whole UI elevated is what some disk tools need; when the work allows, a
small elevated helper process is the safer design.

## Dictation

Dictation is in its own package, `github.com/xmhrnx/giode/v2/media/dictate`, so that only apps
that dictate link the speech recognizer and record from the microphone: the App Store
asks any iOS app whose binary does for microphone and speech recognition purpose strings.

```go
import "github.com/xmhrnx/giode/v2/media/dictate"

results, err := dictate.Start(ctx, app, "en-US")
for r := range results {
	composer.SetText(r.Text) // the whole transcript so far
	if r.Final { break }
}
```

On Android it uses `SpeechRecognizer`, asking for the
microphone permission the first time; the package adds it to the manifest. On iOS it uses
`SFSpeechRecognizer` with the microphone, asking for both permissions the first time, and
ends after a two second pause, as Android does. It needs `NSMicrophoneUsageDescription`
and `NSSpeechRecognitionUsageDescription` in Info.plist (`ios.usage.microphone` and
`ios.usage.speech` in giode.toml); without them it returns an error wrapping
`ErrNotSupported`. See `examples/dictation`.

## Info.plist keys on iOS

iOS ends an app that uses the camera, microphone or speech recognition without a line in
its Info.plist explaining why, shown in the permission prompt. With the
[giode CLI](https://github.com/xmhrnx/giode/tree/main/cli), list them in `giode.toml`:

```toml
[ios.usage]
camera = "To attach photos you take."
microphone = "To dictate messages."
speech = "To dictate messages."
```

gogio writes Info.plist itself and has no option to add keys, so with gogio add them to
the built app before installing it:

```sh
gogio -target ios -arch amd64 -appid com.example.app -o App.app .
plutil -insert NSCameraUsageDescription -string "To attach photos you take." App.app/Info.plist
plutil -insert NSMicrophoneUsageDescription -string "To dictate messages." App.app/Info.plist
plutil -insert NSSpeechRecognitionUsageDescription -string "To dictate messages." App.app/Info.plist
codesign -f -s - App.app   # re-sign after editing; use your identity for a device build
```

For a device `.ipa`, unzip it, edit `Payload/App.app/Info.plist` the same way, and
re-sign the app with your identity and its entitlements before zipping it again.

## Links that open the app

`Config.OnOpenURL` receives the links that open the app, or reach it while it runs, on the
UI goroutine:

```go
giode.Config{
	OnOpenURL: func(u *url.URL) {
		// myapp://chat/42 or https://example.com/app/chat/42
		router.Go(u.Path)
	},
}
```

- **URL schemes** (`myapp://...`): list them in `giode.toml` as `app.schemes`. They work on
  Android, iOS, macOS, Windows and Linux (from the `.desktop` file the CLI writes).
- **Universal links and Android App Links** (`https://example.com/app/...`): list them as
  `app.links`; `giode links` writes the two files your site must serve (see the CLI's
  README). iOS and macOS need the Associated Domains capability in the provisioning profile.

With a `SingleInstanceLock`, a link that starts a second desktop instance is handed to the
running one.

## Updating desktop apps

The `update` package updates a desktop app from a feed you host: it checks for a newer
version, downloads it, verifies it, replaces the app and restarts it.

```go
import "github.com/xmhrnx/giode/v2/system/update"

u := update.New() // feed URL, public key and version from giode.toml, via the giode CLI
if rel, err := u.Check(ctx); err == nil && rel != nil {
	// Offer rel.Version and rel.Notes; then:
	dl, err := u.Download(ctx, rel, func(done, total int64) { progress.Set(done, total) })
	if err == nil {
		err = dl.Install() // replaces the app and restarts it; doesn't return on success
	}
}
```

Set it up with the CLI: `giode update-key` makes an Ed25519 key pair (keep the private key
out of the repository; it signs releases), and `giode release -base-url https://...` writes
`dist/update/` - the signed `feed.json`, `feed.json.sig` and a download per platform - to
upload to that URL. The app accepts only a feed signed with its key and downloads whose
SHA-256 the feed lists.

| Platform | What the feed offers | Installing |
| --- | --- | --- |
| Windows | the program (`exe`) or the setup program (`installer`) | renames the running program aside and puts the new one in place; or runs the setup program silently once the app exits |
| macOS | the zipped universal app (`app.zip`) | swaps the `.app` bundle |
| Linux | the program (`binary`) or AppImage (`appimage`) | replaces the file |

The app restarts with the same arguments; the old version is deleted on the next start.
Apps installed by a package manager or store (`.deb`, `.rpm`, Flatpak, Snap, MSIX, the Mac
App Store) are updated by it: `Check` returns `update.ErrManaged`.

## The Mac App Store's sandbox

Mac App Store builds (`giode build mas`) run in the App Sandbox, with the entitlements in
`[macos.store]`. giode works within it:

- `SetLaunchAtLogin` registers a login item with SMAppService, which needs macOS 13. Below
  13 it returns `ErrNotSupported`, so hide the setting there. `LaunchedAtLogin` is false in
  the sandbox.
- A folder from `files.PickFolder` keeps a security-scoped bookmark in the app's container, and
  giode reopens it at every start, so a download folder chosen once keeps working. This
  needs `files.user-selected.read-write`, which adds the bookmark entitlement.
- `open.URL`, `open.Folder`, `open.With` and `open.Reveal` use NSWorkspace.
  `open.Reveal` selects the item in Finder.
  `files.SaveToDownloads` writes through the container's link to the user's Downloads, which
  needs `files.downloads.read-write`.
- The single-instance lock lives in the container's temporary folder. A second launch
  hands its arguments over a local connection, which needs `network.client` and
  `network.server`.
- Context actions are Services (`NSServices`), which the sandbox allows. Finder gives the
  app access to the files it sends.

## Crash reports

The `crash` package records the app's crashes and hands them back on the next start, on
every platform:

```go
import "github.com/xmhrnx/giode/v2/system/crash"

func main() {
	crash.Init(crash.Options{Version: "1.4.0"})
	if reports := crash.Reports(); len(reports) > 0 {
		// Offer to send them; then:
		for _, r := range reports {
			if r.Send(ctx, "https://example.com/api/crashes") == nil {
				r.Delete()
			}
		}
	}
	...
}
```

A crash is an unrecovered panic or a fatal error on any goroutine, including background
ones: the Go runtime writes the message and every goroutine's stack to the crash file as
the app dies (`runtime/debug.SetCrashOutput`). A `Report` has the message, the full trace,
the app and Go versions and the platform; `Send` posts it as JSON, and the newest ten are
kept. Crashes in Java (Android) or Objective-C (Apple) threads aren't Go's and aren't
recorded.

## Push notifications

The `push` package receives remote notifications: Firebase Cloud Messaging on Android,
APNs on iOS and macOS, WNS on Windows, UnifiedPush on Linux and
[Web Push](notifications.md#browser-notifications-and-web-push) in browsers.

```go
import "github.com/xmhrnx/giode/v2/services/push"

func main() {
	app := giode.New(giode.Config{Title: "Chat"})
	push.Listen(app, push.Handlers{
		Token:   func(t string) { sendTokenToServer(t) },  // a new or rotated token
		Message: func(m push.Message) { app.Post(func() { showBanner(m) }) },
		Open:    func(m push.Message) { app.Post(func() { openChat(m.Data["chat"]) }) },
	})
	go func() {
		push.RequestPermission(ctx, app) // iOS, macOS, Android 13+
		if t, err := push.Token(ctx); err == nil {
			sendTokenToServer(t)
		}
	}()
	app.Run(view)
}
```

Messages arriving in the background are shown by the system; tapping one opens the app
and calls `Open`, also when it launched the app (events from before `Listen` are kept
for it). Messages arriving while the app runs, and data-only messages, go to `Message`,
and nothing is shown unless the app shows it. Handlers run on their own goroutine.

Setup in `giode.toml`:

- Android: `android.google_services = "google-services.json"`, the file from the Firebase
  console for the app's id. The CLI adds Firebase Messaging and the package's service.
- iOS: `ios.push = "production"` (or `"development"`), with push enabled for the app id
  and in its provisioning profile. Silent pushes (`content-available`) wake the app.
- macOS: `macos.push`, which needs `macos.profile`, a provisioning profile.
- Windows: an MSIX build (`giode build -target msix`) associated with the app's
  Microsoft Store listing. `Token` is the WNS channel URI; the server sends to it with
  the listing's credentials. Toasts arriving while the app isn't running are shown by
  Windows, and a click starts the app and calls `Open` with the toast's `launch`
  arguments in `Data["launch"]`. Raw notifications arrive while the app runs. Channels
  expire after 30 days: get the token at each start and send it when it changed.
- Linux: a UnifiedPush distributor on the user's desktop (KDE's KUnifiedPush, ntfy's
  desktop client, NextPush). `Token` is the app's endpoint URL, or `push.ErrNoDistributor`
  when there's none; the server POSTs messages to it. Encrypt them as Web Push does
  (RFC 8291, aes128gcm) with `push.Keys()`, the device's `p256dh` and `auth`: any Web Push
  library does it, and the package decrypts them. A message is JSON with `title`, `body`
  and `data` (as on the other systems), a flat JSON object (all data), or text
  (`Data["message"]`). A message for an app that isn't running starts it through D-Bus
  activation: giode build's packages install the service file, and an app run otherwise
  writes one under `~/.local/share/dbus-1/services` the first time. Nothing is shown on
  its own: show it with [notifications](notifications.md) from `Message`.

On Android, a tap on a notification while the app is still running in the background
brings it forward without calling `Open`; only launches carry the message.

## In-app purchases

The `store` package sells products and subscriptions through Google Play Billing and the
App Store:

```go
import "github.com/xmhrnx/giode/v2/services/store"

store.OnUpdate(func(p store.Purchase) { grant(p) }) // early: purchases finishing later
products, err := store.Products(ctx, "pro", "coins_100")
p, err := store.Buy(ctx, app, products[0])
switch {
case errors.Is(err, store.ErrCanceled):
case err == nil && !p.Pending:
	// Verify p.Receipt (and p.Signature, on Google Play) on the server, grant, then:
	store.Finish(ctx, p, false) // true consumes it, so it can be bought again
}
```

`Product` has the localized `Price`, `PriceMicros` and `Currency`, and for subscriptions
the billing `Period` (ISO 8601, `P1M`). `Owned` lists what the user holds, for restoring
purchases on a new device; on the App Store it may ask the user to sign in, so call it
from a "Restore purchases" button. Google Play refunds purchases not finished within three
days; the App Store redelivers them through `OnUpdate` on every launch. Pending purchases
(paid in cash later, or waiting for a parent's approval) arrive through `OnUpdate` once
paid. The Apple side uses StoreKit's original API, which Objective-C can call.

`store.BillingRequired()` reports whether the app came from a store that requires its own
payments (the App Store, the Mac App Store, Google Play), where tips and digital goods
must go through `Buy`.

## Rating prompt

`review.Request(ctx, app)` shows the store's rating prompt: Play's in-app review on
Android, the App Store's on iOS and macOS. The stores decide whether it appears (the App
Store at most three times a year) and don't say what the user did, so ask after the user
finished something worthwhile, not from a button.

## Languages and right-to-left layout

Translations are opt-in. Set `Config.Intl` and giode loads the message files from a folder
at startup; `giode.Intl(key, data)` reads them:

```
locales/
  en.json   {"greeting": "Hello, {name}!",
             "unread": {"one": "{count} message", "other": "{count} messages"}}
  fa.json   {"greeting": "سلام {name}!", ...}
```

```go
app := giode.New(giode.Config{
	Intl: &giode.IntlOptions{Dir: "locales"}, // the default folder
})

giode.Text(giode.Intl("greeting", map[string]any{"name": user.Name})) // "Hello, Ana!"
giode.Text(giode.Intl("greeting", user))                              // a struct: its fields
giode.Text(giode.Intl("greeting", "name", user.Name))                 // name, value pairs
giode.Text(giode.Intl("unread", map[string]any{"count": n}))          // plural form by count

giode.SetLocale("fa") // the UI redraws in Persian, right to left
```

The data fills the message's `{placeholders}`: a map, a struct (fields by name, by `json`
tag, or with a lower-case first letter) or name, value pairs. When the message has plural
forms, a `count` (or `n`) value picks one. A missing key returns the key itself.

A relative `Dir` is looked for in the working directory, next to the executable, then in a
macOS app bundle's `Resources`. To ship the translations inside the executable, which
Android, iOS and the web need since apps there have no folder beside them, embed the folder
and pass it as `FS`:

```go
//go:embed locales
var locales embed.FS

giode.Config{Intl: &giode.IntlOptions{FS: locales, Dir: "locales", Fallback: "en"}}
```

The `i18n` package underneath has the same functions for code that doesn't import giode
(`i18n.Intl`, `i18n.Load`, `i18n.LoadDir`, `i18n.T`, `i18n.N`).

A message file maps keys to text or to plural forms (`zero`, `one`, `two`, `few`, `many`,
`other`), chosen by the language's plural rules (CLDR's, built in for English, French,
Russian, Polish, Czech, Lithuanian, Latvian, Slovenian, Romanian, Arabic, Hebrew, Irish,
Welsh and others; Latvian uses `zero` for 0, 10-20, 30, ..., and Slovenian `two` and
`few` for 2 and 3-4, 102, 103-104, ...).

giode's own text - the title bar's window buttons, the edit menu (Cut, Copy, Paste, Select
all), the copy button, the toast's dismiss button, the licenses screen - follows the app's
locale, with translations built in for about 40 languages. Translations work without
`Config.Intl`. To change one, or to add a language that's missing, put its key in your own
message files: `"giode.close"`, `"giode.minimize"`, `"giode.maximize"`, `"giode.restore"`,
`"giode.cut"`, `"giode.copy"`, `"giode.paste"`, `"giode.select_all"`, `"giode.copied"`,
`"giode.dismiss"`, `"giode.license"`, `"giode.no_license"`. Lookups fall back from `fa-IR` to `fa` to the fallback
locale (English) to the key itself.

The locale is the system's unless `Config.Locale` says otherwise; `giode.SetLocale` switches
it at runtime and the UI redraws. Load a font with the script's glyphs (see
[styles.md](styles.md)): the bundled fonts cover Latin, Greek and Cyrillic.

### Right-to-left languages

In a right-to-left locale (Arabic, Persian, Hebrew, Urdu, Sorani Kurdish, Pashto, Sindhi,
Uyghur, Yiddish, Dhivehi, and any locale written in Arabic or Hebrew script, such as `pa-Arab`) giode mirrors the UI, as CSS does for `direction: rtl`, with no code in the
app:

- Rows run from the right, columns align to the right, and text aligns from the right (and
  mixes in left-to-right words correctly).
- Sliders, progress bars and switches fill from the right; a switch is on with its knob at
  the left.
- Segmented controls, tabs and pagination start at the right, and chevrons that point
  "forward" (submenus, accordion and tree rows) point left.
- Menus open leftward from the pointer or their trigger's right edge, submenus open to the
  left, and dropdowns align with their trigger's right edge.
- The title bar's window buttons move to the left edge, close first, as Windows does; the
  mac variant's traffic lights move to the right.
- Scroll bars run along the left edge, and a horizontal `Scroll` starts at its right end
  (`OffsetX` counts from there).
- A badge pins to the top-left corner; swipeable rows reveal leading actions on the right.
- The app shell's navbar is on the right and its aside on the left; drawers and toasts
  placed with `SideStart`/`SideEnd` and `ToastBottomEnd` (the default)/`ToastTopStart`/...
  follow the direction.

Physical positions stay physical, as in CSS: `Left`/`Right` of absolutely positioned boxes,
`SideLeft`/`SideRight`, `ToastBottomRight`. For padding and margins that follow the
direction, use the logical sides of `Inset`: `giode.Inset{Start: 16}` is a left inset, or a
right one right to left (like `padding-inline-start`); `End` is the other side.

Custom components can check `kit.RTL(gtx)`, flip drawing that has no text with
`kit.MirrorRTL(gtx, width)` (pointer positions flip with it), use `kit.GlyphChevronForward`
and `GlyphChevronBack`, and open portals at a point with `elements.RegisterPortalEnd`.
To try a layout right to left without changing the system language, set
`Config.Locale: "ar"` or call `giode.SetLocale("fa")`.

## Open-source notices

Apps must show the licenses of the code they include. `giode licenses` (in the CLI) writes
the licenses of every Go module the app is built from, on any platform, plus Go's own, to
`assets/licenses.json`; set `app.licenses` in `giode.toml` and every build refreshes it.
Show it with `LicensesView`, a list of modules that expand to their license text:

```go
//go:embed assets/licenses.json
var licensesJSON []byte

var licenses = giode.LicensesView(licensesJSON)

// In an "Open-source licenses" screen:
licenses
```

## Optional app services

Import only the packages you need under `github.com/xmhrnx/giode/v2/`.
Their ordinary Go functions work in GOX event handlers, lifecycle callbacks
and background workers. Pass a cancellable context and keep I/O off the UI thread.

| Package | Usage and limits |
| --- | --- |
| system/permissions | Call Check(ctx, kind) without prompting. Browsers query the permissions service. Native checks return the last request in this process or Unknown. Request(ctx, app, kind) supports Camera, Microphone and Notifications. Location requests are available in browsers. OpenSettings opens privacy settings on Windows and Apple platforms. |
| system/connectivity | Current and Watch(ctx, period) report link availability. Type is best effort. Only trust Metered when MeteredKnown is true. Reachable(ctx, url) sends HEAD to your endpoint. |
| system/files | DataDir, CacheDir, TempDir and DocumentsDir return paths and errors. Documents can require a picker. Browser paths last for the page lifetime. |
| system/storage | Open(ctx, name) uses bbolt files natively and IndexedDB on the web. Get/Put/Delete handle bytes, Load/Save handle JSON, Batch commits multiple changes atomically. Close when finished. Use securestore for secrets. |
| system/transfer | Manager.Download(ctx, url, path) resumes partial downloads using strong ETags and HTTP ranges. Upload(ctx, tusURL, path) resumes an existing tus resource. Set Retries and Progress. Cancel via context. Register work with system/background for OS-scheduled execution where available. Browser requests need CORS and exposed response headers. |
| services/offline | Open(ctx, db, name) loads a durable FIFO. Use one owner per queue. Enqueue with a stable operation ID. Run retries with backoff and wakes on reconnection. Deduplicate by ID on the server. |
| services/realtime | Configure Client with URL, Heartbeat, OnStatus and OnMessage. Start Run(ctx) once. Send accepts bytes and a binary flag. Set Ping to an application heartbeat for browsers. The client reconnects until canceled. |
| system/session | Save a Snapshot of windows, path, router.History(), named scroll offsets and selected IDs. Restore before the initial view. ApplyWindow and ApplyScroll restore controls. Call router.Restore(path, history) and use the selected IDs in your model. |

```gox
// db is a shared *storage.DB. ctx belongs to the screen.
save := <button onClick={func() {
    value := message.Get()
    go func() {
        if err := db.Save(ctx, "draft", value); err != nil {
            status.Set(err.Error())
        }
    }()
}}>Save draft</button>
```

## Optional device and media packages

These packages work from normal Go functions and GOX handlers. Each package
is imported separately. Unsupported devices, missing services and denied
access return errors. Check the error before using a result. Start browser
pickers directly from a click. A browser may require HTTPS and explicit
permission even when the OS already granted access.

| Import suffix | API | Available backends |
| --- | --- | --- |
| system/location | Current(ctx), Watch(ctx, period) return degrees and accuracy in meters | Browser Geolocation and Linux GeoClue with a desktop ID and authorization |
| system/bluetooth | Scan(ctx, services, visit), Device.Connect and Connection.Characteristic | Linux BlueZ, Windows, macOS, Web Bluetooth. Use canonical service UUIDs. Browser selection returns one device. Close the connection after use. |
| system/contacts | Pick(ctx, app), Read and Write | Browser Contact Picker where supported, otherwise a user-selected vCard address book |
| system/calendar | Open(ctx, app), Create(ctx, app, event), Read and Write | iCalendar files through the platform picker. Importing an event into a calendar remains a user action. |
| system/sensors | Read(ctx, kind) and Watch(ctx, kind, period) | Browser orientation, compass, acceleration and rotation. Linux IIO acceleration, rotation and magnetic heading where exposed. |
| system/battery | Current and Watch | Windows, macOS, Linux power supply files and browser Battery Status. Check PowerSaveKnown before using PowerSave. |
| media/barcode | Decode(frame.Image) in a camera analysis callback | Local QR, Data Matrix, Aztec, EAN, UPC and common linear codes |
| media/tts | Voices(ctx), Speak(ctx, text, voice) | Browser speech synthesis, macOS say, Windows System.Speech and Linux espeak-ng or espeak. Pass an empty voice for the default. |
| media/session | Open(metadata, callback), Update and Close | Browser Media Session and Linux MPRIS playback actions. Dispatch actions to the player on the appropriate goroutine. |
| system/shortcut | Register(ctx, "ctrl+shift+k", callback) returns a release function | Windows, macOS with Accessibility permission and desktop Linux X11. Use ui/shortcut for focused app shortcuts. |

```gox
speak := <button onClick={func() {
    go func() {
        if err := tts.Speak(ctx, message.Get(), ""); err != nil {
            status.Set(err.Error())
        }
    }()
}}>Read aloud</button>
```
