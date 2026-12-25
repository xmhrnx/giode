# giode.toml

The project file. Only `app.name` and `app.id` are required.

```toml
[app]
name = "Pocket Agent"         # display name
id = "com.example.agent"      # Android package name and Apple bundle ID
version = "1.4.0"
build = 12                    # Android versionCode, CFBundleVersion: at least 1, raise per upload; giode.AppVersion and giode.AppBuild at run time
                              # (a four-part version, "1.4.0.12", sets both)
icon = "assets/icon.png"      # square PNG, 1024x1024 for the stores
splash_color = "#0A0A0B"      # Android/iOS launch background (dark mode with the next)
splash_color_light = "#F4F4F6"  # light mode's; Android 12+ shows the icon on it
package = "."                 # main package
publisher = "Example Ltd"     # shown by installers and Windows' app list
description = "An AI agent in your pocket."
website = "https://example.com"
schemes = ["agent"]           # URL schemes the app opens
links = ["https://example.com/app/*"]   # universal links / App Links; see giode links
passkeys = ["example.com"]               # domains the app uses passkeys for; see giode links
share_target = true           # in the share sheet for files and text; see distribution.md
calls = true                  # voice and video calls: iOS voip and audio background modes; see ../telecom.md
background_tasks = ["sync"]   # giode/system/background tasks iOS may run (BGTaskScheduler); see ../background.md
tags = ""                     # Go build tags
renderer = "opengl"           # Gio's OpenGL renderer on macOS and iOS (Config.Renderer)
gio_patches = true            # build against Gio with giode's patches (default true)
ldflags = ""                  # extra linker flags; {version}, {build} and {id} are replaced
output = "dist"

[android]
min_sdk = 21
target_sdk = 35
arch = ["arm64", "amd64"]     # default: arm, arm64, 386, amd64
permissions = ["network", "camera", "microphone", "android.permission.VIBRATE"]
keep_alive = true             # declares giode's foreground service for power.KeepAlive
gio_patches = true            # build against Gio with giode's Android fixes (default true)
notifications = true          # POST_NOTIFICATIONS for notification.Notify (default true)
queries = ["com.android.chrome"]
manifest = '<uses-feature android:name="android.hardware.camera" android:required="false"/>'
application = '<meta-data android:name="example" android:value="1"/>'
application_attributes = { requestLegacyExternalStorage = "true" }  # on <application>
java = ["android/java"]       # the app's own Java sources, compiled in (see giode/system/android)
icon_foreground = "assets/android-foreground.png"  # adaptive icon layers (Android 8+): 108dp
icon_background = "#0f172a"   # canvases, artwork in the middle 66dp; background a PNG or color
icon_monochrome = "assets/android-monochrome.png" # themed icons (Android 13+), optional
keystore = "release.keystore" # used by giode build -release
keystore_pass_env = "GIODE_KEYSTORE_PASS"
google_services = "google-services.json"   # from the Firebase console, for giode/services/push
dependencies = ["com.squareup.okhttp3:okhttp:4.12.0"]  # Maven libraries built in
libraries = ["libs/vendor.aar"]   # local .aar and .jar files built in
```

## Fonts

Fonts embedded in the app are most of a small app's own weight. `[fonts]` makes them
smaller at build time; the files in the project stay as they are, and `//go:embed` and
`RegisterFont` need no changes.

```toml
[fonts]
files = ["fonts/*.ttf"]       # the TTF and OTF files the app embeds
characters = ["latin", "U+2713"]  # keep these; leave it out to keep all
go = false                    # leave the Go fonts out of the app
```

- `files` are compressed (WOFF), without hinting and glyph names, which Gio doesn't use.
  Text looks the same. The app gets the smaller copy wherever it embeds the file, so leave
  out fonts it also hands to code that can't read WOFF, such as a PDF writer. Fonts
  embedded by other modules and `.ttc` files can't be packed.
- `characters` takes sets - `latin` (with punctuation, currency signs and arrows),
  `latin-ext` (Vietnamese and transliteration), `greek`, `cyrillic` - and ranges like
  `U+E000-F8FF`, which many icon fonts use. They apply to all of `files`. Ligatures and
  alternates of the characters stay. Other characters come from the app's other fonts or
  the system's, so keep all of them in a font for text people write in any language. Color,
  math and Apple-layout fonts keep all their characters.
- `go = false` saves about 0.6 MB. Text without a `FontFamily` then uses the app's first
  registered font, or `Config.Font`, and the system's font if there's none; code (`Go Mono`)
  uses the system's monospaced font, unless the app registers a `Go Mono`. Browsers have no
  system fonts for Gio to use, so register one for `renderer = "canvas"` and for raw drawing.
  It adds the build tag `giode_nogofont`, which works in plain Go builds too.

Carlito Regular, a 614 KB file, takes 154 KB packed and 80 KB with only `latin`. The packed
copies are cached. Flathub builds from source, without `files`' smaller copies.

## Web

`giode build web` uses the DOM backend for both shared and web-specific entry
points. The entire section is optional. See [Web builds](../web.md) for the
runtime, platform files and browser APIs.

```toml
[web]
# renderer = "canvas"         # optional full-window Gio in place of the default DOM
port = 8080
# pwa = true                  # service worker and offline cache, automatic with canvas, push or share target
# vapid_public_key = "..."    # base64url Web Push public key, requires the service worker
# stylesheet = "styles.css"   # optional project CSS
# script = "main.js"          # optional browser module
# template = "layout.html"    # optional HTML with {{giode.head}} and {{giode.body}}
```
