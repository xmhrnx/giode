# The giode CLI

The command-line tool for Giode apps: create a
project, run it on your computer, a phone, a simulator or the browser, and build signed
packages and installers for Android, iOS, macOS, Windows, Linux and the web.

```sh
giode new                  # asks for the platforms, name, ID and version, then creates the app
cd my-app                   # the folder you named
giode run                  # on this computer
giode run android          # on a connected phone: build, install, launch, follow the log
giode run windows          # build the Windows app and run it (with Wine off Windows)
giode build android windows-installer web
giode doctor               # what's installed, and what's missing for each target
giode doctor install android # set up what a target needs: the Android SDK, NDK and a JDK here
```

It builds on [gogio](https://gioui.org/doc/install), Gio's packaging tool, whose code it
includes, and adds what gogio can't do: Android manifest entries (services, any
permission, raw XML), Info.plist keys (permission texts, background modes), Windows
installers, Authenticode signing, Linux desktop packaging, a project file instead of
long flag lists, and the run, doctor and device commands.

Use the CLI to compile GOX, open DevTools and build packages for other platforms.
You can also run a desktop project written entirely in Go with `go run .`.

## Install

```sh tab="macOS / Linux"
curl -fsSL https://raw.githubusercontent.com/xmhrnx/giode/main/cli/install.sh | sh
```

```powershell tab="Windows"
irm https://raw.githubusercontent.com/xmhrnx/giode/main/cli/install.ps1 | iex
```

```sh tab="With Go"
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main
```

The install scripts download the latest release for your system and put `giode` on your PATH
(`/usr/local/bin` or `~/.local/bin`; `%LOCALAPPDATA%\Programs\giode` on Windows). Set
`GIODE_VERSION` to a shared release tag for a specific version. Until the first
combined release, the scripts build the CLI from `main` using Go. Reinstall once
when moving from the standalone CLI to change the source of future updates. `go install` puts `giode` in
`$(go env GOPATH)/bin`. `giode self-update` updates a release
install. Building apps needs Go 1.26 or later; `giode doctor` lists what else each
target needs, and `giode doctor install <target>` sets it up.

Check it with:

```sh
giode version
giode doctor     # what this computer has, and what each platform still needs
giode doctor install android   # install what a platform needs
```

## What builds where

| Target | Builds on | Needs |
| --- | --- | --- |
| `android`, `aab` | Linux, macOS, Windows | Android SDK with build tools, a platform and the NDK; a JDK |
| `macos` | macOS, Linux, Windows via WSL 2 | Xcode on Mac or xtool 2 with your Xcode archive on Linux/WSL for unsigned apps |
| `ios`, `ios-sim`, `dmg` | macOS | Xcode; for `ios`, a provisioning profile |
| `mas` | macOS | Xcode; the Mac App Store profile, and the Apple Distribution and Mac installer certificates in the keychain |
| `windows` | Linux, macOS, Windows | nothing extra for pure-Go apps (Gio doesn't need cgo on Windows); a cgo app needs a MinGW-w64 compiler and pkg-config for Windows: `windows.cc` |
| `msix`, `winget` | Linux, macOS, Windows | nothing extra for `msix` (giode writes it); `winget` builds the setup program, so NSIS |
| `windows-installer` | Linux, macOS, Windows | [NSIS](https://nsis.sourceforge.io) (`winget install NSIS.NSIS`, `brew install makensis`, `apt install nsis`) |
| `linux` | Linux | gcc and Gio's Wayland/X11/EGL development packages |
| `deb`, `rpm` | Linux | as `linux`; packages are written by giode itself |
| `appimage` | Linux | as `linux`, plus [appimagetool](https://github.com/AppImage/appimagetool/releases) on PATH |
| `flatpak` | Linux | as `linux`; with `flatpak-builder` a `.flatpak` bundle, without it the manifest |
| `snap` | Linux | as `linux`; with `snapcraft` a `.snap`, without it the snapcraft project |
| `flathub` | Linux, macOS | git and Go: a manifest building the app from its git tag, for a Flathub submission |
| [`web`](../web.md) | anywhere | Node.js 22+ for HTML, only Go for canvas |

`giode doctor` checks all of these, and `giode doctor install <target>` installs them, except
Xcode, which comes from Apple, and appimagetool, flatpak-builder and snapcraft.

## Build a macOS app on Linux or Windows

Experimental support uses [xtool 2 beta](https://github.com/xtool-org/xtool/pull/449)
on x86-64 or ARM64 Linux. On Windows, install Go and the **Linux** Giode CLI
inside [WSL 2](https://learn.microsoft.com/windows/wsl/install) and run the
commands there. Keep the SDK on the Linux filesystem.

1. Download a compatible `Xcode.xip` from [Apple](https://developer.apple.com/download/all/?q=Xcode)
   with your Apple account. Review Apple's SDK terms for your environment. The
   [xtool beta guide](https://github.com/xtool-org/xtool/blob/2.0.0-beta.2/Documentation/xtool.docc/Installation-Linux.md)
   uses Xcode 27.1. Giode never downloads or redistributes Xcode.
2. Run `giode doctor install macos` and enter the path to your archive or
   extracted `Xcode.app`. For an unattended install, provide the path directly.

```sh
GIODE_XCODE="$HOME/Downloads/Xcode_27.1.xip" giode doctor install macos -y
giode build macos
```

For a file in Windows Downloads, use a WSL path such as
`/mnt/c/Users/Alex/Downloads/Xcode_27.1.xip`. The installer checks for Clang,
verifies SHA-256 checksums for xtool and its tools, prepares a private SDK
under `$XDG_DATA_HOME/giode/xtool` (default `~/.local/share/giode/xtool`),
and checks that Objective-C links for both architectures. Allow several GB
of free disk space for extraction.

Giode also recognizes xtool 2's `~/.config/xtool/darwin.xtoolsdk`. Set
`GIODE_XTOOL_SDK` to the absolute path of a different `darwin.xtoolsdk`
to use it directly. On Linux, `doctor install all` includes this optional
setup when `GIODE_XCODE` or `GIODE_XTOOL_SDK` is set.

The result is an unsigned `dist/macos/<App>.app` for Apple silicon and Intel.
Use `-arch arm64` or `-arch amd64` for one architecture. Go compiles the app
with cgo and xtool's linker. Cross-builds omit DWARF debug information.
Use a Mac for running the app, bundling third-party dylibs, `-release`,
Developer ID signing, notarization, DMGs, Mac App Store packages and iOS.
Gatekeeper may block downloaded unsigned apps.

## Next

- [Commands](commands.md) - every command and its options.
- [giode.toml](config.md) - the project file.
- [Distribution](distribution.md) - signing, installers, native libraries, file
  associations, CI and Android libraries.
