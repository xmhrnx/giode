# Giode website

[The GOX entry point](site/web.gox) defines the page, head metadata and version
switcher. Giode generates the complete HTML document. Edit the [Go catalog](site/catalog/)
to change the site's content. The [project list](site/catalog/projects.go) controls
both sets of example cards and the apps release workflow.

## Run and build

Use the Go toolchain from the repository's `go.mod` and Node.js 22 or newer.
The HTML renderer runs Node during the build. No frontend packages or
separate development server are needed. Install the CLI from this checkout
so it understands the project's prerender setting.

```sh
# From the repository root, with the Go bin directory on PATH
go install ./cli/cmd/giode
cd web
giode run web
```

Open **http://127.0.0.1:8080/**. Stop with Ctrl+C and rerun to pick up edits.
To build and test without starting the server, run these commands from `web/`.

```sh
giode build web
node --test test/*.test.mjs
```

The publishable site is in `dist/web/`. The CLI reads `giode.toml`, compiles
`./site`, and runs the build-only module `prerender.mjs`. It prepares the
Markdown and example code, passes the data to Go in memory, writes individual
articles under `docs/` in the output, and builds `gallery/` into `preview/`.
Browser scripts use standard ES module imports. The homepage runs without
WebAssembly. Gallery previews load Go only when an interaction needs it.

## Layout

| File | What it is |
| --- | --- |
| `site/*.gox` | Navigation, footer, home page, docs layout, gallery and examples. |
| `site/catalog/content.go` | Install commands, feature text, sample descriptions and gallery entries. |
| `site/catalog/navigation.go` | Sidebar sections, search pages and previous/next order. |
| `site/catalog/projects.go` | Example apps, platform labels, redirects and release repositories. |
| `giode.toml`, `prerender.mjs` | Web target, article preparation, static files and gallery build. |
| `src/main.js` | The hash router (`#/`, `#/docs/<page>`, `#/examples/<slug>`), theme toggle, copy buttons and tabs. Old links like `#/styles` redirect to `#/docs/styles`. |
| `src/pages/home.js` | Home page interactions. GOX and Go samples come from the programs in `snippets/home/`. |
| `src/pages/docs.js` | Load prerendered articles and handle search and scrolling. |
| `gallery/`, `src/pages/gallery.js` | Live component previews and their Go and GOX source at `#/gallery`. |
| `src/pages/examples.js` | Resolve legacy example routes from the rendered cards. |
| `src/download.js` | Detect the visitor's platform for the install command. |
| `markdown.mjs` | The Markdown renderer and syntax highlighter. |
| `src/style.css` | The design: tokens for dark and light, then each page. |
| `public/` | The favicon, fonts and example app icons. |
| `snippets/` | Go and GOX source for the home page and Go source for the recipes. Matching section comments in both home programs identify each sample. |

## Website privacy

The footer links to [the website privacy notice](../docs/privacy.md) at
`#/docs/privacy`. Keep it current when changing analytics, external services or
browser storage. Cloudflare Pages manages Web Analytics. The site saves the
theme only when a visitor selects one.

The site serves variable WOFF2 fonts from `public/fonts/`. The regular styles,
Unicode ranges and licenses come from `@fontsource-variable/inter@5.3.2` and
`@fontsource-variable/jetbrains-mono@5.3.1`. When updating them, copy the
`*-wght-normal.woff2` files and both OFL notices. Use each package's
`wght.css` with local paths and the family names `Inter` and `JetBrains Mono`.
Browsers load only the subsets needed for the page.

## Writing code examples

A fenced `go` example on the website opens in GOX. Readers can switch to Go or
copy the visible sample. The prerender module runs `cli/internal/cmd/docvariants` once for all the
Markdown sources and generates GOX for recognized Giode expressions. Ordinary
Go statements can be used verbatim in either file type.

When teaching a particular spelling, put two fenced blocks next to each other
with the info strings `gox tab="GOX"` and `go tab="Go"`. These show the exact
code you supply. A standalone `gox` fence displays only the authored GOX.
Shell, configuration and platform-specific examples keep their original languages
and tab labels.

## Adding an example app

Add an entry to `Projects` in [site/catalog/projects.go](site/catalog/projects.go)
and put a square `icon.png` in `public/examples/<slug>/`. Use the app's canonical
`Website` URL when it has one. Otherwise leave it empty to link to the GitHub
repository in `Repo`. Keep old slugs in `Aliases` so existing links work.
Check the platforms against the app's `giode.toml` and update the
[README app table](../README.md#apps-built-with-giode) in the same order.
The website tests compare both sets of cards and the release data with that table.

To reorder cards, move the entries in that Go slice. `Cards` in
[site/examples_web.gox](site/examples_web.gox) uses the same order for the
homepage and Examples. The Examples page appends “Your app here” last.

## Deploy to giode.dev

The [release site](https://giode.dev/) uses the most recently published Giode framework
release, including alpha releases. [Next](https://giode.dev/next/) shows `main` as of the last deployment.
The version link on each site opens the same URL hash on the other version.

The [release workflow](../.github/workflows/release.yml) deploys both sites after
it publishes the CLI archives. To update Next between releases, select **Deploy docs
to giode.dev → Run workflow** in GitHub Actions. Branch and tag pushes do not deploy.
The [deployment workflow](../.github/workflows/deploy-site.yml) builds the CLI
from main and runs `giode build web` in each checkout. The compatibility step
for `v2.0.32-alpha.1` uses that tag's original Giode article renderer until a
release includes `web/giode.toml`. Each version keeps its own framework docs.
Both builds use the project catalog, example cards and app icons from `main`
so project changes reach both sites on the next deployment. Staging uses the current privacy notice
for both versions and replaces Google Fonts links in older releases with local
files. The `apps` release collects application
downloads and does not supply a documentation version. Both sites ship together
because Cloudflare Pages replaces the previous deployment with each upload.
A separate [Go uploader](../.github/scripts/pages) uses the Pages Direct Upload
API and waits for deployment status. Only the deployment step receives the
Cloudflare credentials.

To check the combined site locally, build the website in a release checkout and your
working checkout, then run these commands from the working repository root. Give the
staging script a new output directory. Set `RELEASE` to the tag used for the release build.

```sh
node .github/scripts/stage-site.mjs ../giode-release/web/dist/web web/dist/web "$RELEASE" /tmp/giode-pages
python3 -m http.server --directory /tmp/giode-pages 8000
```

Open `http://localhost:8000/` and `http://localhost:8000/next/`. For production,
configure two repository secrets under **Settings → Secrets and variables → Actions**.

| Secret | Value |
|---|---|
| `CLOUDFLARE_ACCOUNT_ID` | The account ID shown on the Cloudflare dashboard's overview. |
| `CLOUDFLARE_API_TOKEN` | An API token with the **Account → Cloudflare Pages → Edit** permission. |

The first run creates the `giode` Pages project. Then add the domain once, in Cloudflare
under **Workers & Pages → giode → Custom domains**: `giode.dev`, and `www.giode.dev` if
wanted. The build uses relative URLs, so a preview at `giode.pages.dev` works too.
