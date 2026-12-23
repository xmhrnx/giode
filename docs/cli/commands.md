# CLI commands

| Command | What it does |
| --- | --- |
| `giode new [dir]` | Creates a project: a counter app with a GOX view in `view.gox`, startup code in `main.go` and a test, `go.mod` with the framework version matching the CLI, `giode.toml` set up for the chosen platforms, placeholder assets (`assets/icon.png`, `assets/README.md`), `.gitignore` and a README. In a terminal it asks first: a checklist of every platform (Windows, macOS, Linux, Android, iOS, Web - whether or not this computer builds them; arrow keys move, Space checks, Enter goes on), then the name, app ID, version, module path, publisher, description and website, each with a suggestion Enter takes. `-y` skips the questions; `-platforms android,ios`, `-id`, `-name` and `-version` answer them. |
| `giode build` (no target) | Builds for this computer's platform: `macos`, `windows` or `linux`, the same as `giode build desktop`. |
| `giode init` | Adds `giode.toml` to an existing Go module. |
| `giode build <target>...` | Builds into `dist/<platform>`. Targets: `android` (APK), `aab` (Play bundle), `ios` (IPA), `ios-sim`, `macos` (universal), `dmg`, `mas` (Mac App Store package), `windows`, `windows-installer` (setup program), `msix`, `winget`, `linux`, `deb`, `rpm`, `appimage`, `flatpak`, `snap`, `flathub` (a Flathub submission built from source), `web`, `desktop` (this computer) and `all` (every target this computer has the tools and settings for, within `app.platforms`; it lists what it skips and why). `-release` signs with your certificates. Each step shows live as it runs, with a summary at the end. |
| `giode dev [-C directory]` | Watches the desktop project and opens Elements and Profiler in a separate window. |
| `giode memory [-C directory] [profile.pprof]` | [Trace memory](#profile-an-optimized-desktop-app) to Go and GOX functions and assignments in an optimized desktop app or saved profile. |
| `giode debug [-C directory] [-o binary]` | Compiles a desktop debug binary and launches Delve. With `-o`, only writes the binary. |
| `giode test [-C directory] [Go test flags and packages]` | Runs Go tests with GOX translated through a temporary overlay. |
| `giode run [target]` | Builds for a target and runs it: `desktop` (default: `go build`, then the program), `linux`, `windows` (Wine off Windows), `windows-installer`, `macos`, `android` (builds the device's architecture, installs, launches, follows the log), `ios` (a connected iPhone or iPad: builds, signs with `ios.profile`, installs and launches with the app's output, through Xcode 15's `devicectl`; `-device` picks one by name or UDID), `ios-sim`, `web` (serves `dist/web`). `-mcp` starts giode's MCP server so an AI agent can drive the app. |
| `giode fmt [-w or -check] [file.gox or dir ...]` | Formats GOX. Prints the result by default. Use `-w` to rewrite files or `-check` to check formatting without rewriting. |
| `giode lsp` | The language server for `.gox` files, which Giode's [editor extensions](../editors.md) run: document formatting, completion and docs for tags, attributes and `style={{...}}` values from the project's style schema, GOX syntax and style diagnostics, and Go completion, hover, definitions and errors through gopls. Views stay in memory while editing. `--gopls` names the gopls to use, or `off`; `--log file` records every message. |
| `giode devices` | Lists Android devices, booted iOS simulators, and the iPhones and iPads paired with this Mac. |
| `giode doctor` | Checks Go, the Android SDK, build tools, platform, NDK and JDK, Xcode, xtool on Linux/WSL, and Gio's Linux libraries, with install commands for what's missing. |
| `giode doctor install <target>...` | Sets up what's missing for `android` (a Temurin JDK when none is installed, the SDK command-line tools, then platform tools, build tools, platform and NDK through the Android CLI's `android sdk install`, in `ANDROID_HOME` or Android Studio's SDK folder, with no Android Studio needed), `linux` (Gio's libraries with apt, dnf, pacman, zypper or apk), `windows` (NSIS and osslsigncode for installers), `macos` (Xcode setup on Mac or Clang and xtool 2 on Linux/WSL with your Xcode archive) and `ios` (Xcode and the simulator runtime on Mac), or `all`. It asks before each download or install; `-y` doesn't. |
| `giode keystore` | Creates an Android release keystore and points `giode.toml` at it. |
| `giode cert` | Creates a self-signed Windows code signing certificate for testing and points `giode.toml` at it. |
| `giode sign <file>...` | Signs Windows executables and installers with the configured certificate. |
| `giode links` | Writes `.well-known/assetlinks.json` and `apple-app-site-association` for each host in `app.links` and `app.passkeys`, to upload to your site (fingerprints from `android.keystore` and `android.fingerprints`, team from `ios.team_id`). |
| `giode update-key` | Creates the Ed25519 key pair signing update feeds: the private key in `update.key` (added to `.gitignore`), the public key in `[update]`. |
| `giode release [targets]` | Builds desktop targets and writes `dist/update/`: the downloads, `feed.json` and its signature, for apps using the giode `update` package. |
| `giode bump [major\|minor\|patch\|build]` | Raises `app.version` and always `app.build`. In CI, `$GIODE_VERSION` (a tag like `v1.4.2`) and `$GIODE_BUILD` override both. |
| `giode ci` | Writes `.github/workflows/release.yml`: on a version tag (or a published release, with `ci.trigger = "release"`), runs the tests, builds packages for the platforms in `app.platforms` (iOS included), signed with the repository's secrets when present, and attaches them to the GitHub release. |
| `giode licenses` | Writes the licenses of the app's Go modules (on any platform) and Go's to `assets/licenses.json` (or `app.licenses`, refreshed on every build) for `giode.LicensesView`. |
| `giode upgrade [version]` | Updates the project's giode dependency and tidies `go.mod`. It first rewrites the project's imports: `github.com/xmhrnx/giode` (v0 and v1) and `github.com/mehran9675/giode` become `github.com/xmhrnx/giode/v2` - from v2 on, Go puts the major version in the module path - and a `replace` of the old path with a local folder moves too, and packages giode has moved get their new paths (`components/...` and `elements` under `ui/`, `camera` under `media/`, `notification` under `system/`, `auth` under `services/`, ...). Calls to App methods that moved into packages (`app.OpenFile` is now `files.Open(ctx, app)`) are left for you: see [Platform services](../platform.md). |
| `giode manifest [android\|ios\|macos]` | Prints what `giode.toml` adds to the manifest and Info.plist. |
| `giode installer-script` | Prints the NSIS template the Windows setup program is built from, to edit and use with `windows.installer.script`. |
| `giode installer-preview` | Opens the setup program's own window (`[windows.installer.ui]`) on this computer, with an installation that only pretends, to design it. |
| `giode clean` | Removes `dist`. |
| `giode self-update` | Updates the CLI to the latest release. |

Every command takes `-C dir` to run on a project elsewhere, and build commands take `-x`
to print what they run. Targets have short names too: `apk`, `bundle`, `win`, `mac`,
`sim`, `installer`, `browser`.

`build`, `release`, `upgrade`, `self-update`, `licenses` and `clean` print how long they
took when they finish (`Done in 21.3s.`), and `build` and `release` each target's time next
to its output. `run` prints how long the build (and on a device, the install) took before
the app starts.

## Desktop development

The CLI and framework share one version. `giode new` selects the framework matching
your installed CLI. To upgrade an existing project to the development version, run
these commands from the project directory.

```sh
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main
go get github.com/xmhrnx/giode/v2@main
```

Run `giode dev` from the app directory. The app and **Giode DevTools** open in separate
windows on a desktop app built with the DevTools-enabled Giode framework. In **Elements**, click **Pick element**, then click in the app to inspect the
element at that point. The component tree expands to reveal the picked element. Click a chevron to fold a branch, or select a row to highlight its bounds in the app. The **Properties** pane shows the selection’s size and origin in pixels, plus its label, spacing and responsive breakpoint when available. Color and background values include a swatch beside the hex value. On narrow windows the properties move below the tree.

In **Profiler**, click **Record**, interact with the app, then click **Stop recording**.
Switch between four views of the same capture.

- **Memory** shows process heap growth, live bytes after GC, objects, allocations and collections.
- **Functions** ranks functions by total elapsed time. Each row gives the source file
  and line, call count, total, average and slowest call. Widen the window to see all columns.
- **Calls** shows the latest 2,048 completed calls, newest first, with their start time
  relative to Record and their duration. Function totals cover the entire recording.
- **Frames** stacks build and render time for the last 240 frames, with frame rate,
  average, 95th percentile and peak times, and a newest-first frame history.

The CLI instruments Go and GOX function bodies, methods and closures in the app's
main module, including calls on background goroutines. Each call that starts and
finishes during recording is timed. Durations include nested calls and time spent
waiting, so adding rows together can double-count time. Standard library and dependency
internals, assembly and `//go:nosplit` functions have no separate rows.

Instrumentation adds overhead. Only `giode dev` adds the hooks and the Giode/GOX
window through a temporary build overlay. Starting a new recording clears the previous one.

Edits rebuild the app in the background. A compile error leaves the running window open.
A successful build restarts the app with fresh state. Use `giode run --watch` for the
same reload behavior with just the app window.

Use `giode build web` to produce `dist/web` or `giode run web` to serve the app locally.
See [Web builds](../web.md) for renderer options and per-platform source files.

### Profile an optimized desktop app

```sh
giode memory
giode memory -interval 3s -app -sort growth -o latest.pprof -html memory.html
giode memory -base before.pprof -sort growth after.pprof
```

`giode memory` compiles the current desktop target with Go optimizations,
inlining, `-trimpath` and stripped symbols. It uses the project's Go and
GOX sources and desktop settings. The temporary build adds a sampler and
the `giode_memory` tag. There is no call timer, inspector window or listening
port. Normal builds are unchanged. Close the app or press Ctrl+C to finish.

| Option | Purpose |
| --- | --- |
| `-C dir` | Select the project. Output and profile paths are relative to the invoking directory. |
| `-interval 5s` | Wait between captures. The minimum is 100 ms. The initial delay is the smaller of the interval and one second. |
| `-gc=false` | Skip the forced GC before each capture to reduce interference. Samples can lag behind the app. |
| `-rate 65536` | Sample about once per 64 KiB from process startup. The default keeps Go's rate. A rate of 1 records every allocation at significant cost. |
| `-app` | Show sites with a frame from this module. Overall totals still cover the process. |
| `-sort live`, `-sort growth`, `-sort alloc` | Rank sites by live bytes, change since baseline or cumulative allocations. |
| `-top 12`, `-stacks` | Limit the terminal list and optionally show an example call stack per site. |
| `-o latest.pprof`, `-html memory.html` | Replace these files on every capture. The searchable HTML report opens locally. |
| `-base before.pprof` | Use a saved baseline for a live run or a comparison with a second profile. |
| `-- args` | Pass arguments to the app. |

Heap profiling measures sampled allocation sites. For interpreting results,
tracking a particular variable and comparing profiles from existing builds,
see [Trace memory in an optimized app](../performance.md#trace-memory-in-an-optimized-app).

### Source debugging and additional DevTools panels

Run `giode debug` with `dlv` on PATH. At the Delve prompt, enter
`break counter.gox:5`, then `continue`. The Go compiler receives line
directives for GOX files via an overlay. Inlining and optimizations are
disabled for this command. No generated source files are needed in the project.

**Network** retains the latest 256 events. The development build wraps
the default HTTP transport. For custom clients, wrap their transport with
`inspect.Transport{Base: transport}`. Timing ends at response headers.
Only the host, method, duration, status and declared length are collected.
Set `Trace: inspect.Socket` on a realtime.Client for WebSocket direction,
type and length. The panel excludes headers, query strings and bodies.

**State** displays values explicitly registered with
`release := inspect.State("draft", draft)` from
`github.com/xmhrnx/giode/v2/devtools/inspect`. Edit the JSON value and
press Enter. Call release when the component disappears. Exclude secrets.

The optional devtools/playground package hosts stories with a View and
Controls function returning Giode elements, including GOX. Create a gallery
once with playground.New and pass its View to a dedicated development app.
Adjust preview width, palette, light and dark mode and your own controls there.

Use devtools/uitest.New with a viewport size and a view. Check Find for
a semantic kind and label, Click or Tap, then Resize and check the result.
On desktop with a compatible GPU driver, Screenshot renders a frame and
Compare checks it against a reference with a per-channel tolerance. Close
the harness at the end. The Browser compatibility workflow only runs
when manually dispatched and checks Chromium, Firefox and WebKit.
