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
npm --prefix support test
```

The framework and CLI share the root `go.mod`. The command is in `cli/cmd/giode`,
its compiler and packaging tools in `cli/internal`, and the Cloudflare Worker in
`support/`. The Go client stays in `services/support`.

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

The docs are the Markdown files in [`docs/`](https://github.com/xmhrnx/giode/tree/main/docs);
the website renders them. Run the site locally with:

```sh
cd web
npm install
npm run dev
```

Add a new page to `NAV` in `web/src/nav.js`.

After a merge to `main`, the [Next documentation](https://giode.dev/next/#/docs/index)
shows the change. The [release documentation](https://giode.dev/#/docs/index) updates
when a new Giode framework release is published.

## Adding your app to the examples

Built something with Giode? Open a pull request adding it to `web/src/projects.js`, with a
square icon in `web/public/examples/<name>/` and your app's website in the entry's `website`
field: each card on the examples and home pages opens that website.
