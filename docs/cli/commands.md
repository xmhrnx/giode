# CLI commands

| Command | What it does |
| --- | --- |
| `giode new [dir]` | Creates a project: a counter app with a GOX view in `view.gox`, startup code in `main.go` and a test, `go.mod` with the framework version matching the CLI, `giode.toml` set up for the chosen platforms, placeholder assets (`assets/icon.png`, `assets/README.md`), `.gitignore` and a README. In a terminal it asks first: a checklist of every platform (Windows, macOS, Linux, Android, iOS, Web - whether or not this computer builds them; arrow keys move, Space checks, Enter goes on), then the name, app ID, version, module path, publisher, description and website, each with a suggestion Enter takes. `-y` skips the questions; `-platforms android,ios`, `-id`, `-name` and `-version` answer them. |
| `giode build` (no target) | Builds for this computer's platform: `macos`, `windows` or `linux`, the same as `giode build desktop`. |
| `giode init` | Adds `giode.toml` to an existing Go module. |
| `giode build <target>...` | Builds into `dist/<platform>`. Targets: `android` (APK), `aab` (Play bundle), `ios` (IPA), `ios-sim`, `macos` (universal), `dmg`, `mas` (Mac App Store package), `windows`, `windows-installer` (setup program), `msix`, `winget`, `linux`, `deb`, `rpm`, `appimage`, `flatpak`, `snap`, `flathub` (a Flathub submission built from source), `web`, `desktop` (this computer) and `all` (every target this computer has the tools and settings for, within `app.platforms`; it lists what it skips and why). `-release` signs with your certificates. Each step shows live as it runs, with a summary at the end. |
| `giode dev [-vm] [-C directory]` | Watches the desktop project and opens Elements and Profiler in a separate window. Use `-vm` for experimental hot reload. |
| `giode test [-C directory] [Go test flags and packages]` | Runs Go tests with GOX translated through a temporary overlay. |
| `giode run [target]` | Builds for a target and runs it: `desktop` (default: `go build`, then the program), `linux`, `windows` (Wine off Windows), `windows-installer`, `macos`, `android` (builds the device's architecture, installs, launches, follows the log), `ios` (a connected iPhone or iPad: builds, signs with `ios.profile`, installs and launches with the app's output, through Xcode 15's `devicectl`; `-device` picks one by name or UDID), `ios-sim`, `web` (serves `dist/web`). `-mcp` starts giode's MCP server so an AI agent can drive the app. |
| `giode fmt [-w or -check] [file.gox or dir ...]` | Formats GOX. Prints the result by default. Use `-w` to rewrite files or `-check` to check formatting without rewriting. |
| `giode lsp` | The language server for `.gox` files, which Giode's [editor extensions](../editors.md) run: document formatting, completion and docs for tags, attributes and `style={{...}}` values from the project's style schema, GOX syntax and style diagnostics, and Go completion, hover, definitions and errors through gopls. Views stay in memory while editing. `--gopls` names the gopls to use, or `off`; `--log file` records every message. |
| `giode devices` | Lists Android devices, booted iOS simulators, and the iPhones and iPads paired with this Mac. |
| `giode doctor` | Checks Go, the Android SDK, build tools, platform, NDK and JDK, Xcode, and Gio's Linux libraries, with install commands for what's missing. |
| `giode doctor install <target>...` | Sets up what's missing for `android` (a Temurin JDK when none is installed, the SDK command-line tools, then platform tools, build tools, platform and NDK through the Android CLI's `android sdk install`, in `ANDROID_HOME` or Android Studio's SDK folder, with no Android Studio needed), `linux` (Gio's libraries with apt, dnf, pacman, zypper or apk), `windows` (NSIS and osslsigncode for installers), `macos` and `ios` (Xcode's command-line tools, selection and license; the iOS simulator runtime), or `all`. It asks before each download or install; `-y` doesn't. |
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
Switch between three views of the same capture.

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

### Experimental hot reload

Run this in a desktop project created with the latest Giode CLI and framework.

```sh
giode dev -vm
```

In the starter, click **Count** a few times, edit the label in `view.gox` and save.
The label updates in the same window and the counter resets. Try changing the starting
count in `main.go` too. The DevTools window stays open. Once the app is running,
the terminal reports errors in edited files, including a panic on the replacement
view's first call. Fix it and save again. The last working view stays available.

The CLI builds a native desktop host once per session. [Yaegi](https://github.com/traefik/yaegi)
runs the application code. Giode handles layout, rendering and input natively.
The watcher follows imports in the main module and caches translated files in memory.
Each edit starts a fresh interpreter for the application. It reruns initialization
and `main`, including any side effects. Only run trusted projects. The VM writes no
generated Go into the project and `giode build` keeps using the native Go compiler.

#### Background work

Use `go` statements as usual. A worker can update a `giode.State` directly.
For example, put this in `main` and display `count.Get()` in the view.

```go
count := giode.NewState(0)
go func() {
    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()
    for range ticker.C {
        count.Update(func(n int) int { return n + 1 })
    }
}()
```

For ordinary variables, use `app.Post(fn)` to apply the result on the UI
goroutine. Use `app.RunOnUI(ctx, fn)` from a worker when it needs to wait for
the update. Both can queue work before the first frame. See [Threading](../threading.md).

A successful reload retires the old app. It interrupts interpreted loops,
channel waits and `time.Sleep`, discards queued UI calls and cancels pending
`time.AfterFunc` callbacks. A failed edit leaves the current workers running.
Inside the VM, `context.Background()` and `context.TODO()` are tied to the
current app. Pass a derived context to requests and other native operations
that support cancellation. Native work that ignores cancellation can continue
until it returns.

#### Embedded assets

Go and GOX files can use `//go:embed` with `embed.FS`, `string` or `[]byte`.
For example, with an `icons` folder next to the source file, import `"embed"`
and register the SVGs before the first view.

```go
//go:embed icons/*.svg
var icons embed.FS

func init() {
    if err := giode.RegisterIconsFS(icons, "icons"); err != nil {
        panic(err)
    }
}
```

Patterns are relative to the declaring package. You can list several patterns,
quote paths with spaces, or embed a directory recursively. A directory pattern
skips names starting with `.` or `_` unless you use `all:`, as in
`//go:embed all:assets`. Each pattern must match. A `string` or `[]byte`
declaration must select one file.

Editing, adding or deleting a matching file reloads the app with fresh state.
If a pattern stops matching, the last working view stays open until you fix it.
The VM provides a read-only snapshot with `Open`, `ReadFile` and `ReadDir`.
Use `fs.FS` when passing it to compiled dependencies. A compiled parameter
requiring the concrete standard-library `embed.FS` cannot accept the VM snapshot.

#### What the host loads

At startup the CLI links the project's imported Go dependencies and uses Go's
type checker to find concrete uses of generic helpers such as `giode.NewState(0)`,
`*giode.State[int]` and `giode.Keyed`. Edits to the worker, UI and local packages
reload in memory. Adding a new external package or a new combination of type
arguments to a native helper can require restarting `giode dev -vm`.

You can use app-defined types in generic functions and types from dependencies.
For example, `giode.NewState(item)`, `maps.Clone(byID)` and
`slices.SortFunc(items, compare)` can all use an `Item` struct from an
`internal` package. The host uses the underlying Go types that the VM creates
for your data. Changing the fields of a struct passed to a compiled helper
can require restarting the command. The VM reports unresolved bindings
together with their source locations.

Some calls stay entirely within the running session. You can edit the type
used by these calls without rebuilding the host, provided no compiled helper
also needs the new type.

- `sync.OnceValue` and `sync.OnceValues` initialize on first use. Concurrent
  callers share the result. A panic is replayed on later calls. Reloading
  starts a fresh session with a new initializer.
- `slices.DeleteFunc`, `Delete`, `CompactFunc` and `Compact` run in the VM
  for app-defined types, including recursive types. For example, you can
  filter a slice of nodes where each node has a `Children []Node` field.
  Keep the returned slice. These functions reuse the backing array and
  clear the unused entries up to the original length.
- `slices.Clip`, `Clone`, `Grow`, `Reverse`, `Contains`, `ContainsFunc`, `Index`,
  `IndexFunc`, `Equal`, `EqualFunc` and `CompareFunc` run in the VM when
  their arguments use app-defined types.

The VM supports one `giode.New(...).Run(view)` window. Restart after changing
build settings, dependencies or native window configuration such as the window
icon. The title can change during a reload. Compiled helpers cannot represent
every app type. Recursive structs, interfaces with methods, and constraints
that require methods defined by the app can still fail. Some standard
library APIs are also unsupported.

VM startup errors stop the command and print the cause. The CLI never switches
to the rebuild loop on its own. Startup must reach `app.Run` within ten seconds.
Errors in later callbacks or layout can still terminate the host.
Run `giode test ./...` before shipping.

#### Troubleshooting VM versions

If `slices.DeleteFunc` reports that a recursive app type cannot be represented
in the native host, check both versions in the app directory. The CLI reads
the app before building the VM host. The host uses the framework selected by
the project. The same check applies to older errors about binding
`sync.OnceValue` or `slices.Clip` and to `embed embed.FS requires native giode dev`.

```sh
giode version
go list -m github.com/xmhrnx/giode/v2
```

For older projects, stop the dev session and run these commands to use the
same revision with support for recursive slice operations and `embed.FS` in the VM.
Running the CLI directly also works if a second CLI is
earlier on your `PATH` or a Go proxy returns an older revision for `@main`.

```sh
go get github.com/xmhrnx/giode/v2@5656ec2be659
go run github.com/xmhrnx/giode/v2/cli/cmd/giode@5656ec2be659 dev -vm
```

If the project already uses a newer version, use that revision for the CLI.
If `go list -m` shows a local replacement (`=>`), check that checkout too.

To install the same CLI for regular use, run
`go install github.com/xmhrnx/giode/v2/cli/cmd/giode@5656ec2be659`.
If `giode dev -vm` still reports the error, check which executable your shell selects with `type -a giode` on macOS
or Linux, or `Get-Command giode -All` in PowerShell. Put Go's install directory
(`go env GOBIN`, or the `bin` folder under `go env GOPATH` when empty) first on
`PATH` and restart the terminal. The same checks apply to the older
`goroutines require native giode dev` error.
