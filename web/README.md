# Giode website

[The GOX entry point](site/web.gox) defines the page, head metadata and version
switcher. Giode generates the complete HTML document. Edit the [Go catalog](site/catalog/)
to change the site's content. The [project list](site/catalog/projects.go) controls
both sets of example cards and the apps release workflow.

The site has extra publishing steps for the [Markdown docs](../docs) and interactive
gallery. `build-site.mjs` supplies highlighted articles and code samples to the
Giode CLI. Vite bundles the site's custom browser behavior and publishes Giode's
output. The home page loads without a Go runtime. The gallery build compiles `gallery/` into `public/preview/`.
Each iframe selects a preview by URL fragment. Native controls work immediately.
The first event that needs Go loads the shared WebAssembly module.

## Run it

Use Node 22 or newer and the Go version specified in the root `go.mod`. Both the development server and the production build compile the gallery for the browser.

```sh
npm install
npm run dev       # http://localhost:5173
npm test          # checks the renderer and every documentation example
npm run build     # dist/, including both syntax variants in the docs
npm run preview   # serves dist/
```

## Layout

| File | What it is |
| --- | --- |
| `site/*.gox` | Navigation, footer, home page, docs layout, gallery and examples. |
| `site/catalog/content.go` | Install commands, feature text, sample descriptions and gallery entries. |
| `site/catalog/navigation.go` | Sidebar sections, search pages and previous/next order. |
| `site/catalog/projects.go` | Example apps, platform labels, redirects and release repositories. |
| `build-site.mjs`, `vite.config.js` | Prepare the articles and snippets, run the CLI, bundle browser behavior and publish the generated pages. |
| `src/main.js` | The hash router (`#/`, `#/docs/<page>`, `#/examples/<slug>`), theme toggle, copy buttons and tabs. Old links like `#/styles` redirect to `#/docs/styles`. |
| `src/pages/home.js` | Home page interactions. GOX and Go samples come from the programs in `snippets/home/`. |
| `src/pages/docs.js` | Load prerendered articles and handle search and scrolling. |
| `gallery/`, `src/pages/gallery.js` | Live component previews and their Go and GOX source at `#/gallery`. |
| `src/pages/examples.js` | Resolve legacy example routes from the rendered cards. |
| `src/download.js` | Detect the visitor's platform for the install command. |
| `src/markdown.js` | The Markdown renderer and syntax highlighter. |
| `src/style.css` | The design: tokens for dark and light, then each page. |
| `public/` | The favicon and the examples' icons and screenshots. |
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
copy the visible sample. Vite runs `cli/internal/cmd/docvariants` once for all the
Markdown sources and generates GOX for recognized Giode expressions. Ordinary
Go statements can be used verbatim in either file type.

When teaching a particular spelling, put two fenced blocks next to each other
with the info strings `gox tab="GOX"` and `go tab="Go"`. These show the exact
code you supply. A standalone `gox` fence displays only the authored GOX.
Shell, configuration and platform-specific examples keep their original languages
and tab labels.

## Adding an example app

Add an entry to `Projects` in [site/catalog/projects.go](site/catalog/projects.go)
and put a 256px square `icon.png` in `public/examples/<slug>/`. Set `Website` to
the URL for the card and keep old slugs in `Aliases` so existing links work.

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
The [deployment workflow](../.github/workflows/deploy-site.yml) builds each checkout with its own
docs, navigation, examples and assets. Staging uses the current privacy notice
for both versions and replaces Google Fonts links in older releases with local
files. The `apps` release collects application
downloads and does not supply a documentation version. Both sites ship together
because Cloudflare Pages replaces the previous deployment with each upload.

To check the combined site locally, build the website in a release checkout and your
working checkout, then run these commands from the working repository root. Give the
staging script a new output directory and the tag used for the release build.

```sh
node .github/scripts/stage-site.mjs ../giode-release/web/dist web/dist v2.0.11-alpha.1 /tmp/giode-pages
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
