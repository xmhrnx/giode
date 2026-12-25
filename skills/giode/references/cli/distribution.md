# Distribution

Signing, installers, bundled libraries, file associations, CI and the patched Gio the CLI builds with.

## Signing

`giode build -release` builds for distribution and signs everything it can with the
certificates in `giode.toml`; without `-release`, Android uses the debug key and the
rest are unsigned.

| Platform | What signs it | Set up |
| --- | --- | --- |
| Android | `android.keystore` | `GIODE_KEYSTORE_PASS=... giode keystore` creates one. Keep it and its password safe: Google Play only accepts updates signed with it (with Play App Signing, it's your upload key). |
| Windows | `windows.signing`: an Authenticode `.pfx`, or a `command` | Signs the executable and the setup program, with a timestamp so signatures outlive the certificate. Uses `signtool` on Windows and `osslsigncode` elsewhere. For keys in a hardware token or a cloud service (Azure Trusted Signing, a KMS), give `command` with `{file}` where the file goes. `giode cert` makes a self-signed certificate to test with; for public releases, use one from a certificate authority so SmartScreen doesn't warn. |
| macOS | `macos.identity` (or `macos.profile`) | A "Developer ID Application" identity in your keychain. With `macos.notary_id` and the app-specific password in `$GIODE_NOTARY_PASS`, the app is also notarized, so Gatekeeper opens it without warnings. |
| iOS | `ios.profile` | Device builds always need a provisioning profile; the matching identity must be in your keychain. `giode run ios` installs a build on a connected iPhone or iPad, which needs an iOS App Development (or Ad Hoc) profile listing it; it says which UDID to add when the profile doesn't. |

`giode sign <file>...` signs other Windows files the same way.

## Windows installer

`giode build windows-installer` makes `dist/windows/<App>-<version>-<arch>-setup.exe` with NSIS:
a wizard (welcome, optional license, folder, progress, finish with a "Run" box), a Start
menu shortcut (and a desktop one with `desktop_shortcut`), an entry in Settings > Apps
with publisher, version and size, and an uninstaller. By default it installs for the
current user into `%LOCALAPPDATA%\Programs`, without an administrator prompt;
`per_machine = true` installs for everyone into Program Files. It runs silently with
`/S`. The uninstaller isn't signed yet.

### Customizing the installer

Everything under `[windows.installer]`; see the [giode.toml reference](https://github.com/xmhrnx/giode/tree/main/cli#giodetoml) for each setting, and `[macos.dmg]` below for the disk image.

- **Shortcuts:** `start_menu = false` leaves out the Start menu shortcut, `desktop_shortcut`
  adds a desktop one, and `choose_shortcuts = true` adds a page where the user ticks them
  (ticked as those two say). `run_after_install = false` drops the finish page's "Run" box.
- **Pictures:** `welcome_image` runs down the left of the welcome and finish pages (164x314)
  and `header_image` sits at the top right of the others (150x57); PNG or JPEG, scaled and
  cropped to fit. `icon` gives the setup program an icon of its own.
- **Texts:** `welcome_title`, `welcome_text`, `finish_title` and `finish_text` replace the
  welcome and finish pages' texts; `\n` breaks a line.
- **Pages of your own:** each `[[windows.installer.page]]` adds a page with a title, a
  subtitle, text and a picture above it.
- **Options:** each `[[windows.installer.option]]` adds a checkbox to an options page. The
  choices are saved as `installer-options.json` next to the app's executable
  (`{"launch-at-login": true, "telemetry": false}`) for the app to read on its first run; a
  silent install (`/S`) saves the defaults.
- **Order:** `pages` lists the pages in order, built-in (`welcome`, `license`, `shortcuts`,
  `directory`, `options`, `install`, `finish`) and your own by `id`; a page left out isn't
  shown. By default the order is welcome, your pages, license, shortcuts, directory, options,
  install, finish, each when there's something for it.
- **A script of your own:** for anything else, `giode installer-script > assets/installer.nsi.tmpl`
  prints the NSIS script template giode uses; edit it and set `script` to its path. It gets
  the same data as the built-in one (`{{.Name}}`, `{{.Version}}`, `{{range .Files}}`, the
  pages and options above), so it keeps working as the app changes.

### A setup window of your own design

For a setup that looks like your app rather than a Windows wizard, give it its own window
with `[windows.installer.ui]`: a Giode app, frameless with rounded corners, in front of the
NSIS setup, which then installs silently with the choices made in it (the folder, the
shortcuts, the options). Its pages are the same - welcome, your pages, license, shortcuts,
folder, options, installing with a progress bar, finish with Launch - and so are their texts,
from the settings above.

```toml
[windows.installer.ui]
width = 640                    # dp; the window's size (640x420)
height = 420
background_image = "assets/setup-bg.png"     # covers the window
# background = "#0f172a"                     # or a color,
# background_gradient = ["#1e1b4b", "#701a75"]  # or a gradient, top to bottom
logo = "assets/logo.png"       # at the top; logo_height = 48
text = "#ffffff"               # titles
muted = "rgba(255,255,255,0.75)"   # other text
accent = "#a78bfa"             # checkboxes, the progress bar
panel = "rgba(15,10,40,0.45)"  # a box behind each page's content
panel_radius = 14
radius = 16                    # the window's corners (-1: square)
dark = true                    # Giode's dark theme for the controls
# font_family = "Inter"

[windows.installer.ui.button]  # Next, Install, Finish
gradient = ["#7c3aed", "#db2777"]   # or background = "#7c3aed"
color = "#ffffff"
hover_background = "#6d28d9"
radius = 20
height = 40
bold = true

[windows.installer.ui.secondary_button]  # Back, Cancel, Browse
background = "rgba(255,255,255,0.12)"
color = "#ffffff"
border_color = "rgba(255,255,255,0.3)"
border_width = 1
radius = 20
```

`giode installer-preview` opens the window on your computer, whatever its system, with an
installation that only pretends, to design it page by page.

For a window of any design at all, write it yourself: set `ui_package` to a package of the
project with `func Run(i *setup.Installer) error` (package
`github.com/xmhrnx/giode/v2/system/setup`). Lay out a Giode app as you like; `i.Info` has the
app's name, version, license, options and pages from giode.toml, `i.DefaultChoices()` the
starting choices, `i.Install(choices, progress)` installs (from a goroutine, reporting
progress from 0 to 1), and `i.Launch(dir)` starts the app. `setup.DefaultUI(i)` is the
built-in window, to start from.

```go
package installer

import "github.com/xmhrnx/giode/v2/system/setup"

func Run(i *setup.Installer) error {
	// Your own window; or start from the built-in one:
	return setup.DefaultUI(i)
}
```

Either way the setup is one `-setup.exe` that needs the project's giode to have
`system/setup` (`giode upgrade`). The uninstaller is still NSIS's.

`firewall = true` adds an inbound Windows Firewall rule for the app's executable on
private and domain networks (`firewall_public = true` adds public ones), so a server or
LAN discovery in the app works without Windows asking, and the uninstaller removes it. A
per-machine installer adds it while elevated; a per-user one asks for administrator
rights once, for the rule alone, and installs anyway if that's declined.

An MSIX package can't run netsh: with `firewall = true` its manifest declares the rules
instead (`windows.firewallRules`), allowing the app on every TCP and UDP port, or only on
`firewall_ports` (`"tcp:53317-53318"`, `"udp:53317"`).

## MSIX and the Microsoft Store

A packaged app's registry writes stay inside its package, so the File Explorer entries
giode's `InstallContextActions` writes never reach Explorer in a Store install. The MSIX
declares `context_actions` itself (`windows.fileExplorerContextMenus`, on files, by
extension, folders or a folder's background), each a COM class of a small handler packed
beside the program (`GiodeContextMenu.dll`, x64 and ARM64 packages). Choosing an entry
starts the app once with `--giode-action=<id>` and every selected path, as giode's context
actions take them.

## Flathub

Flathub builds open-source apps from source, offline, on its own servers. For a GOX project, the manifest includes the GOX translator source and its pinned dependency. The offline build compiles the translator and reads the views from the tagged app checkout.
`giode build flathub` writes a submission into `dist/linux/flathub`:

- a manifest building the app from its git tag (the tag on the checked-out commit, or
  `v<version>.<build>` or `v<version>`, with its commit), with Go from the
  `org.freedesktop.Sdk.Extension.golang` SDK extension on runtime 25.08;
- every file in `go.sum` as a source, hashed, in a module proxy directory that the build
  uses with no network;
- Gio's zip with giode's patches as `gio-giode.patch`;
- the desktop entry, AppStream file (with `linux.screenshots`, which Flathub requires) and
  icons.

`linux.app_id` sets the Flathub ID when it can't be `app.id`: Flathub accepts only an ID
under a domain you control, or `io.github.<user>.<App>`. Copy the folder into the
submission repository and check it with
`flatpak-builder --user --install-deps-from=flathub --force-clean build <id>.json`. Libraries
in `native.linux` aren't built from source; add them as modules before the app's.

## Mac App Store

`giode build mas` makes `dist/macos/appstore/<App>-<version>.pkg`, the format Transporter
takes for the Mac App Store:

- the app is signed with the certificate in the Mac App Store provisioning profile (Apple
  Distribution), which is embedded, with its entitlements and the App Sandbox's;
- `macos.store.entitlements` names the sandbox's (`network.client`, `network.server`,
  `files.user-selected.read-write`, `files.downloads.read-write`, ...). With user-selected
  files, folders the user chooses keep a bookmark, so giode reopens them after a relaunch;
- it isn't notarized (the store reviews it instead), and has no update feed;
- `productbuild` wraps it in a package signed with the Mac installer certificate ("3rd Party
  Mac Developer Installer"), found in the keychain or named by
  `macos.store.installer_identity`.

The store needs a category: `LSApplicationCategoryType` in `[macos.plist]`. Context actions
are Services in every macOS build (`NSServices`), which the sandbox allows.

In `giode ci`, with `[macos.store]` set, the macOS job builds the package too when the
repository has `MACOS_STORE_CERT_BASE64` and `MACOS_STORE_CERT_PASS` (the Apple Distribution
.p12), `MACOS_INSTALLER_CERT_BASE64` and `MACOS_INSTALLER_CERT_PASS` (the installer .p12),
and `MACOS_PROFILE_BASE64` (the profile). It attaches the .pkg to the release beside the
.dmg; upload it with Transporter.

### The disk image's window

A `dmg` opens in Finder showing the app and a link to Applications to drag it onto.
`[macos.dmg]` lays that window out: a `background` picture (with `background_2x` for Retina
displays, combined into one TIFF), the window's size and position, the icons' size, where
the app, the Applications link and more files (`[[macos.dmg.file]]`, a README, a license)
sit, the disk's name and its icon (the app's by default). Without a background the window is
640x400, the app a quarter in from the left and the link a quarter in from the right.

Finder arranges the window while the image is built - the layout is saved in the disk's
`.DS_Store` - so building needs a logged-in session that lets Terminal (or the CI agent)
control Finder: macOS asks once, under Privacy & Security > Automation. GitHub's macOS runners
allow it. Where Finder can't, the image is made anyway in Finder's default layout, with a
warning.

`-release` builds of `macos` and `dmg` sign with `macos.identity` (Developer ID) when it's set,
and use `macos.profile` only without it.

## Snap Store

`giode build snap` writes a snapcraft project in `dist/linux/snap` with the built app:
`core24`, strict confinement, the GNOME extension for the desktop libraries, and
`linux.snap.plugs`. It packs it into a `.snap` when snapcraft is installed. With
`linux.snap.name` set (register it first with `snapcraft register`), `giode ci`'s workflow
builds the snap on each Linux runner and attaches it to the release. On a tag, it uploads
it to `linux.snap.channel` (stable by default) when the repository has the
`SNAPCRAFT_STORE_CREDENTIALS` secret (`snapcraft export-login -`). Plugs the store doesn't
connect on its own, such as `network-observe` and `removable-media`, need a request in the
Snap forum, or users connect them with `snap connect`.

## Launch screen

`splash_color` fills the screen from launch until the app's first frame, instead of white:
Android's window background and its Android 12+ splash screen (with the app icon on it),
and iOS's launch screen, through a named colour in the app's asset catalog.
`splash_color_light` is the light mode colour; `splash_color` is then the dark mode one.

`ios.launch_image` puts a PNG, such as a logo, in the middle of iOS's launch screen, over
`splash_color`. It's the @3x image, shown at a third of its pixel size in points (600x600
pixels make 200x200 points, about a third of a phone's width), and scaled down for @2x and @1x
screens. iOS caches launch screens: after changing one, delete the app and reinstall it (on a
simulator, also restart it) to see the new one.

## Share target

`share_target = true` puts the app in the system share sheet for any files and text,
received by `giode.Config.OnShareReceived`. On supporting browsers, install
the app as a PWA. Its worker handles incoming shares locally. Android gets an activity registered for
`ACTION_SEND` and `ACTION_SEND_MULTIPLE`. iOS gets a share extension, `Share.appex` with
bundle ID `<app.id>.share`, built, signed and embedded in the app, sharing the App Group
`group.<app.id>` (`ios.app_group`) with it. For device builds, register the extension's
App ID and the App Group in the developer portal, enable the group on both App IDs, and
point `ios.share_profile` at the extension's provisioning profile. Simulator builds are
signed ad hoc and need neither.

## Native libraries

A cgo app linking shared libraries (libmpv and the dozens it brings) needs them in its
packages. With `[native] bundle = true`, giode reads the built binary's imports
(PE, ELF or Mach-O, recursively, so it works when cross-building), leaves out the
system's (Windows' DLLs, macOS' `/usr/lib` and `/System`, a Linux desktop's C library,
graphics, windowing and sound stacks) and bundles the rest:

| Target | Where they go |
| --- | --- |
| `windows`, `windows-installer`, `msix`, `winget` | next to the `.exe`, installed (and uninstalled) with it |
| `macos`, `dmg` | `Contents/Frameworks`, renamed `@rpath/<name>` with every reference rewritten and the executable given the run path (as `dylibbundler` does), signed with the app |
| `linux`, `appimage`, `flatpak`, `deb`, `rpm` | `lib/` next to the binary, or the package's `lib/<command>`; the binary's run path finds them |

```toml
[native]
bundle = true
exclude = ["libvulkan*"]              # never bundled

[native.windows]
search = ["$MSYSTEM_PREFIX/bin"]      # where the DLLs are (MSYS2, a MinGW sysroot)
libraries = ["$MSYSTEM_PREFIX/bin/libEGL*.dll"]  # also bundled

[native.macos]
search = ["/opt/homebrew/lib"]

[native.linux]
system = true                         # .deb and .rpm depend on the system's packages instead
deb_depends = ["libmpv2"]             # the .rpm requires the libraries' sonames
libraries = ["/usr/lib/x86_64-linux-gnu/libva-drm.so.2"]  # also bundled: plugins loaded at run time
```

Paths in `search` and `libraries` may use environment variables (`$VAR`, `${VAR}`,
`%VAR%`), `~/` and globs; relative paths are from giode.toml's folder. A `libraries`
pattern that matches nothing is an error; a `search` folder that doesn't exist is skipped.
Windows' imports include delay-loaded DLLs, and the Visual C++ runtime
(`vcruntime140.dll`, `msvcp140.dll` and the rest) is bundled when found but not warned
about when it isn't.

With `renderer = "opengl"`, Windows builds need ANGLE's `libEGL.dll` and
`libGLESv2.dll`, which the binary loads at run time rather than imports. giode bundles
them without `[native]`: it looks in `[native.windows] search`, `$MSYSTEM_PREFIX/bin`,
MSYS2's `clangarm64`, `clang64`, `ucrt64` and `mingw64` (under `$MSYS2_ROOT` or
`C:\msys64`) and Visual Studio Code's install, taking the first pair built for the target
CPU, along with the DLLs they import. `pacman -S mingw-w64-x86_64-angleproject` (or
`mingw-w64-clang-aarch64-angleproject`) installs them.

Libraries a binary imports that aren't the system's and aren't found are listed in a
warning; on Windows that leaves out DLLs in `System32` (when building on Windows) and the
graphics driver's (`vulkan-1.dll`, `OpenCL.dll`). A program's own folder - the output
folder, with the last build's copies - isn't searched for its DLLs, so a rebuild takes
them from the search folders again. `giode doctor` checks the tools: `install_name_tool` and `codesign` on macOS,
`windows.cc` and pkg-config for Windows cgo builds.

## File associations

`[[file_types]]` puts the app in "Open with" for those files on every desktop:

```toml
[[file_types]]
name = "MKV video"
extensions = ["mkv", "mk3d"]
mime_types = ["video/x-matroska"]

## CI for cgo apps

`giode ci`'s workflow installs what Gio needs; a cgo app's C libraries come from
`[ci] setup`, commands run on each runner before building. `windows_msys2` builds the
Windows packages on a Windows runner in MSYS2's MINGW64 environment, where libraries like
libmpv are a `pacman` away, instead of cross-building them on Linux:

```toml
[ci]
windows_msys2 = true

[ci.setup]
macos = "brew install mpv"
linux = "sudo apt-get install -y libmpv-dev"
windows = "pacman -S --noconfirm ${MINGW_PACKAGE_PREFIX}-mpv"
```

`arch` builds each desktop's packages for more CPUs. With `arm64`, Linux packages are
also built on `ubuntu-24.04-arm`, and Windows ones cross-built for arm64 (or, with
`windows_msys2`, built on `windows-11-arm` in MSYS2's CLANGARM64 environment, where
`$MINGW_PACKAGE_PREFIX` is `mingw-w64-clang-aarch64`). macOS' dmg is universal already.

```toml
[ci]
arch = ["amd64", "arm64"]   # default ["amd64"]
```

The workflow builds the platforms in `app.platforms` (without it, all but iOS). An iOS job
builds an IPA when the repository has the `IOS_CERT_BASE64`, `IOS_CERT_PASS` and
`IOS_PROFILE_BASE64` secrets (`IOS_TEAM_ID` sets `ios.team_id`), and checks the simulator
build otherwise; the profile reaches the build through `$GIODE_IOS_PROFILE`, so giode.toml
needn't name it. With `app.share_target`, the share extension's profile comes from the
`IOS_SHARE_PROFILE_BASE64` secret (through `$GIODE_IOS_SHARE_PROFILE`), and the IPA is
built only when both profiles are there; without it, the job checks the simulator build
and warns rather than failing the release. A test job runs first and stops the release when it fails. Change what it
runs, or turn it off, with `test`. `trigger = "release"` builds when a GitHub release is
published, adding the files to it, instead of on a pushed tag:

```toml
[ci]
trigger = "release"                    # default "tag"
test = "giode test -race ./..."       # default "giode test ./..."; "" runs none
build = "tag"                          # default "run": the build number is the run number
dispatch = false                       # default true for "tag", false for "release"
```

The tag sets the version. A four-part tag (`v1.4.2.7`) also carries the build number in its
last part; with `build = "tag"` the workflow uses it instead of the run number. `dispatch`
adds or removes the Actions tab's "Run workflow" button. App bundles (`giode build aab`)
need bundletool, which the SDK doesn't include: giode uses one from the build tools folder,
or downloads bundletool 1.17.2 into its cache on the first bundle build, so CI runners need
nothing extra.

Rerun `giode ci -f` after changing `[ci]` rather than editing the workflow: it's written
from giode.toml and overwritten.

The workflow pins the CLI that generated it and prints its version when it runs. To select a different release or full commit SHA, run `giode ci --cli-version VERSION -f`.

Every package's name carries its CPU, so builds for two CPUs can share a release:
`<App>-<version>-<arch>-setup.exe`, `<App>-<version>-<arch>.msix` and
`<App>-<version>-universal.dmg` (or `-arm64`/`-amd64` with a single `-arch`).

## Android icon

Android 8 and later draw the launcher icon from two layers, each a 108dp square of which
the launcher shows only the middle, cut to its own shape (a circle, a squircle, ...). Keep
the artwork inside the middle 66dp. Without settings, giode builds them from `app.icon`: the
icon shrunk into that safe zone on a transparent foreground, over the color around its edge
(white for a transparent edge), so a square icon isn't clipped. To draw the layers
yourself:

```toml
[android]
icon_foreground = "assets/android-foreground.png" # the whole 108dp canvas, transparent around the artwork
icon_background = "assets/android-background.png" # or a color: "#0f172a"
icon_monochrome = "assets/android-monochrome.png" # optional: its shape is tinted for themed icons (Android 13+)
```

Without `icon_monochrome`, themed icons show the full-color icon. Android 7 and earlier
use `app.icon` as is.

## Android libraries

Android builds take libraries from Maven repositories, as Gradle would:
`android.dependencies` lists `group:artifact:version` coordinates, which
giode resolves with their dependencies from Google's Maven repository and
Maven Central (cached in the user cache directory), and
`android.libraries` adds local `.aar` and `.jar` files. Their classes are
dexed with the app's (multidex when needed), their resources linked with
R classes for their packages, their manifests merged into the app's, and
their native libraries (for the app's ABIs) and assets packaged.

A Go package can ask for libraries itself: an `android_dependencies.txt`
next to its Go files lists coordinates, and an `android_manifest.xml`
adds permissions and `<application>` components, for every app importing
it. That's how giode's `push` (Firebase Cloud Messaging), `store` (Play
Billing) and `review` (Play In-App Review) packages bring what they need;
`push` also needs `android.google_services`, the `google-services.json`
file from the Firebase console, which giode turns into the resources
Firebase reads, as Google's Gradle plugin does.

## Patched Gio

`giode build` and `giode run` build against a copy of your Gio version with giode's
patches, adding the `giode_gio`, `giode_gio2` and so on build tags:

- **Underlay hooks**, on every platform: what giode's `Config.Underlay`,
  `Config.UnderlayRelease` and `Config.Renderer` use to draw video or 3D under the UI. The
  window calls the hook with the frame's render target before drawing the UI over it
  without clearing, calls another once the UI is drawn (the MCP screenshot reads the frame
  back there) and a third before releasing its GPU resources; Gio's OpenGL renderer saves
  and restores the GL state around its frames, and on Windows it can prefer OpenGL ES
  (ANGLE) over Direct3D. `renderer = "opengl"` under `[app]` adds the `nometal` tag to
  macOS and iOS builds, for Gio's OpenGL renderer there.
- **HDR windows** on Windows, macOS, iOS, Android and Wayland, with Direct3D 11, Metal and
  OpenGL: what `App.SetHDR` switches. The window gets a floating point, linear surface,
  Gio's renderer writes its UI to it at the system's SDR white instead of gamma-encoding
  it, and the underlay is told the
  surface's color space and the display's brightness. Windows that don't ask for it draw
  as before.
- **File drags on Linux**: XDND on X11 and `wl_data_device`'s drag and drop on Wayland,
  for `Config.OnFileDrop` and `OnFileDrag`. Gio's event loop reads those protocols'
  messages, so they can't be handled outside it.
- **Dragging out on Linux**: an XDND source on X11 and `wl_data_device.start_drag` on
  Wayland, for `Draggable.Export`: a drag leaving the window becomes the desktop's, with
  files (`text/uri-list`) and text for other applications.
- **TalkBack on Android**: Gio's accessibility provider is filled from giode's
  accessibility tree - roles, states, headings, dialogs' pane titles, ranges, list
  positions, errors, live regions - with click, scroll, set-text, expand and collapse
  actions and announcements. Gio's own tree has labels, a few roles and focus only.
- **Minimized windows on Windows**: Gio took a minimized window for a restored one, so
  `WindowMinimized`, desktop `OnBackground` and the way back from them never came.
- **Fullscreen on Windows**: Gio showed a fullscreen window maximized without its frame,
  and Windows draws the taskbar over maximized windows. The patched copy makes it a popup
  covering the monitor, and puts it back where and as it was when leaving fullscreen.
- **Fullscreen on macOS**: Gio wrote the window's style mask back after starting AppKit's
  fullscreen transition, setting the fullscreen bit again in the middle of leaving
  fullscreen, and resized the window during the transition; the window's mode was read
  again only when it drew, so a window that wasn't drawing kept its old mode. The patched
  copy leaves the fullscreen bit to AppKit, doesn't resize during transitions, reports the
  mode when a transition ends, and puts a window back to the normal level when `TopMost`
  is turned off.
- **Title bars on macOS**: Gio forgot whether a window had the system's title bar, and
  whether it was on top, until something else told it. An option set before the first
  frame, such as a title, could put Gio's own title bar over the system's, and any later
  one took an always-on-top window back to the normal level. The patched copy keeps both.
- **Apps without the Go fonts** (`go = false` under `[fonts]`): Gio links Go Regular for the
  title bar it draws where the system has none. The patched copy uses the app's fonts there.
- **Input from automation**: the MCP server's `ui_pointer` and `ui_key` deliver pointer
  and key events to the window's input as the platform would.
- **Trackpad pinches**: Gio drops a touchpad's pinch. The patched copy delivers it on
  macOS (`magnifyWithEvent`), Wayland (`zwp_pointer_gestures_v1`) and X11 (XInput 2.4
  gestures, from libXi loaded when the app starts, so building needs nothing more than Gio
  does). As in browsers, a pinch arrives as a scroll with the shortcut modifier held (Ctrl,
  Cmd on macOS) of `-400·ln(scale)` pixels. Zoom handlers that take Ctrl or Cmd with the
  wheel follow it, and `exp(-dy/400)` is the pinch's exact scale. Windows already sends a
  precision touchpad's pinch to apps as Ctrl and the wheel.

And two Android fixes Gio hasn't released:

- **Full refresh rate.** Gio asks Android's Choreographer for the next frame only after
  presenting the current one. Presenting waits for a vsync, so the request misses the next
  one, and a 120Hz display gets 60 frames a second while anything animates. The patched
  copy asks before drawing, and drops a frame callback that arrives after the animation
  stopped instead of drawing a frame for nothing.
- **Held keys repeat.** After every edit Gio restarts the soft keyboard's input connection
  if the editor's snippet of text differs from the keyboard's - which it does after any
  edit, since the editor's snippet window moves with the text. The restart cancels the
  keyboard's key repeat, so holding backspace deleted one character. The patched copy
  restarts only when the text changed under the keyboard (an app clearing or replacing the
  field), not when the editor just moved its window over text the keyboard already has.

Your `go.mod` isn't touched. The copy is made once per Gio version in the user cache
directory (`giode/gio/<version>-giode<n>`, made again when the patches change), and the build gets a temporary `go.mod` with
`replace gioui.org => <copy>`, passed with `-modfile` to the `go build` and `go list`
commands run in your module (`GOFLAGS` is left alone). The patch is skipped, with a note,
when go isn't in module mode, or your module already replaces `gioui.org`, vendors its
dependencies or is in a Go workspace, or when your Gio version doesn't have the code the patch expects. Set
`gio_patches = false` under `[app]` to build against plain Gio (or under `[android]` for
Android builds only).

