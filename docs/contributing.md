# Contributing

Giode is young and contributions are welcome: bug reports, fixes, components, docs and
examples.

## Reporting a bug

Open an [issue](https://github.com/xmhrnx/giode/issues) with:

- what you did, what you expected and what happened;
- the platform (OS and version, phone model), Go version and Giode version;
- the smallest program that shows it, if you can.

## Working on the code

```sh
git clone https://github.com/xmhrnx/giode
cd giode
go install ./cli/cmd/giode
go test ./...
```

The framework and CLI share the root `go.mod`. The command lives in `cli/cmd/giode`
and its compiler and packaging tools live in `cli/internal`.

Run `giode dev -C examples/gox` to try the checked-out framework with your installed
CLI. Reinstall the CLI after editing its embedded DevTools view in
`cli/internal/devtools/_view/window.gox`. CI tests both parts together and builds
starter projects against the checkout. A `v2.*` tag publishes the framework and
the CLI archives on the same GitHub release.

- **Style.** `gofmt`, doc comments on everything exported, and comments that say why
  rather than what.
- **Tests.** Components are tested by laying them out on an `op.Ops` with a fake
  `input.Router` and checking what they do; see any `*_test.go` under `ui/components/`.
- **Platform code.** Files are split by build tags (`_android.go`, `_darwin.go`,
  `_windows.go`, ...). Say in the pull request which platforms you could test on.
- **Re-exports.** The root package's short names are generated from packages `ui` and
  `app`: add a name there and run `go generate` in the repository root.
- **Where code goes.** The App's own state and methods live in `app/`; UI in `ui/`;
  operating-system services in `system/`, media in `media/` and network services in
  `services/`, one package each, taking the `*app.App` as an argument. Platform code they
  share goes under `internal/platform/`.

## Writing docs

The [website](https://github.com/xmhrnx/giode/tree/main/web) uses HTML, CSS and
JavaScript. Its articles come from [Markdown](https://github.com/xmhrnx/giode/tree/main/docs).
Use Go and Node.js 22.18 or newer to build and check the site from the repository root.
Only the live component previews run as a Giode app.

```sh
node web/build.mjs
node --test web/test/*.test.mjs
python3 -m http.server --directory web/dist/site 8080
```

Add a new page to `Navigation` in `web/site/catalog/navigation.go`.

After the next deployment from `main`, the [Next documentation](https://giode.dev/next/#/docs/index)
shows the change. The [release documentation](https://giode.dev/#/docs/index) updates
when a new Giode framework release is published.

## Adding your app to the examples

Built something with Giode? Add a `Project` to `Projects` in
`web/site/catalog/projects.go` and a square icon at `web/public/examples/<slug>/icon.png`.
Use the project's current `Website` address or omit it to link to the GitHub
repository in `Repo`. Keep previous slugs in `Aliases` for old links. Match
`Platforms` to the app's build configuration and update the app table in the
repository README. The apps release workflow reads `Repo` and `Platforms`.

The homepage and Examples page follow the order of the Go slice. Both Release
and Next use the catalog from `main` on the next website deployment.
