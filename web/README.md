# Website (Vite)

Giode's website: the home page, the live component gallery, the examples pages and the documentation, which renders
the Markdown in [`../docs`](../docs). Plain JavaScript powers the site. Gallery previews run Giode in WebAssembly.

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
| `index.html` | The shell: top bar, footer, theme bootstrap. |
| `src/main.js` | The hash router (`#/`, `#/docs/<page>`, `#/examples/<slug>`), theme toggle, copy buttons and tabs. Old links like `#/styles` redirect to `#/docs/styles`. |
| `src/pages/home.js` | The home page. Its GOX and Go samples come from the two programs in `snippets/home/`. |
| `src/pages/docs.js` | Docs: navigation, search, table of contents, previous/next, edit links. |
| `gallery/`, `src/pages/gallery.js` | Live component previews and their Go and GOX source at `#/gallery`. |
| `src/pages/examples.js` | The examples list and each app's page with its downloads. |
| `src/nav.js` | The docs' navigation. |
| `src/projects.js` | The apps on the examples pages. |
| `src/download.js` | Detects the visitor's system and picks the right file from the app's latest GitHub release. |
| `src/markdown.js` | The Markdown renderer and syntax highlighter. |
| `src/style.css` | The design: tokens for dark and light, then each page. |
| `public/` | The favicon and the examples' icons and screenshots. |
| `snippets/` | Go and GOX source for the home page and Go source for the recipes. Matching section comments in both home programs identify each sample. |

## Writing code examples

A fenced `go` example on the website opens in GOX. Readers can switch to Go or
copy the visible sample. Vite runs `internal/cmd/docvariants` once for all the
Markdown sources and generates GOX for recognized Giode expressions. Ordinary
Go statements can be used verbatim in either file type.

When teaching a particular spelling, put two fenced blocks next to each other
with the info strings `gox tab="GOX"` and `go tab="Go"`. These show the exact
code you supply. A standalone `gox` fence displays only the authored GOX.
Shell, configuration and platform-specific examples keep their original languages
and tab labels.

## Adding an example app

Add an entry to `src/projects.js` and put a 256px square `icon.png` (and screenshots, as
`.webp`) in `public/examples/<slug>/`. Downloads need nothing more: the app's page reads
the repository's latest release and offers the file for the visitor's system, matching
file names (`.dmg`, `-setup.exe`, `.msix`, `.AppImage`, `.deb`, `.rpm`, `.apk`, and
archives named for a system).

## Deploy to giode.dev

The [release site](https://giode.dev/) uses the most recently published Giode framework
release, including alpha releases. [Next](https://giode.dev/next/) shows `main` as of the last deployment.
The version link on each site opens the same URL hash on the other version.

The [release workflow](../.github/workflows/release.yml) deploys both sites after
it publishes the CLI archives. To update Next between releases, select **Deploy docs
to giode.dev → Run workflow** in GitHub Actions. Branch and tag pushes do not deploy.
The [deployment workflow](../.github/workflows/deploy-site.yml) builds each checkout with its own
docs, navigation, examples and assets. The `apps` release collects application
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
