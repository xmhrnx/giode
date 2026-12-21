import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

import { docLink } from "../src/pages/doc-links.js";
import { buildDocs } from "../doc-variants.mjs";

const root = resolve(import.meta.dirname, "../..");
const read = (file) => readFileSync(file, "utf8");

const docs = buildDocs(join(root, "docs"));
const out = join(root, "web/dist/site");
const shell = read(join(out, "index.html"));
const articles = new Map();
for (const [file, source] of docs) {
	const article = file.replace(/\.md$/, ".html");
	assert.equal(read(join(out, "docs", file)), source, file);
	articles.set(article, read(join(out, "docs", article)));
}

test("the standalone site build renders the website and every article", () => {
	assert.match(shell, /^<!doctype html>/);
	assert.ok(shell.includes('src="./src/main.js"'));
	assert.match(shell, /<head>[\s\S]*property="og:title"[\s\S]*<\/head>/);
	assert.match(shell, /<header class="topbar">/);
	assert.match(shell, /<h1>Native apps/);
	assert.match(shell, /href="#\/docs\/privacy"/);
	assert.match(shell, /id="gallery-dialog"/);
	assert.ok(shell.includes('src="./preview/index.html#dialog"'));
	assert.match(shell, /id="examples-page"/);
	assert.doesNotMatch(shell, /giode\.wasm|data-article=/);
	assert.equal(articles.size, docs.size);
	const forms = articles.get("forms.html");
	assert.match(forms, /<article class="docs-main"/);
	assert.match(forms, /class="lang-gox"/);
	assert.match(forms, /&lt;form /);
	assert.match(forms, /&lt;input /);
});

test("the site publishes every module, icon and gallery asset", () => {
	const seen = new Set();
	function checkModule(file) {
		if (seen.has(file)) return;
		seen.add(file);
		for (const [, specifier] of read(file).matchAll(/^import .* from "([^"]+)";/gm)) {
			assert.ok(specifier.startsWith("."), specifier);
			checkModule(resolve(file, "..", specifier));
		}
	}
	checkModule(join(out, "src/main.js"));
	assert.ok(seen.size > 1);
	for (const [, file] of shell.matchAll(/(?:href|src)="((?:examples|\.\/(?:fonts|favicon|src))[^"]*)"/g)) {
		assert.ok(readFileSync(join(out, file)).length, file);
	}
	const preview = read(join(out, "preview/index.html"));
	assert.match(preview, /id="giode-root"/);
	assert.match(preview, /src="\.\/giode\.js"/);
	const gallery = read(join(root, "web/gallery/main.go"));
	for (const [, id] of shell.matchAll(/src="\.\/preview\/index.html#([^"]+)"/g)) {
		assert.ok(gallery.includes(`"${id}"`), id);
	}
	assert.ok(readFileSync(join(out, "preview/giode.wasm.bin")).length);
});

test("catalog order, websites and release metadata match the documented projects", () => {
	const projects = execFileSync("go", ["run", "./web/site/cmd/apps"], {cwd: root, encoding: "utf8"})
		.trim().split("\n").map(row => row.split("\t"));
	const slugs = projects.map(([slug]) => slug);
	const icons = Array.from(shell.matchAll(/src="examples\/([^/]+)\/icon\.png"/g), m => m[1]);
	assert.deepEqual(icons, [...slugs, ...slugs]);
	assert.deepEqual(readdirSync(join(root, "web/public/examples")).sort(), slugs.toSorted());

	const table = read(join(root, "README.md")).split("## Apps built with Giode")[1].split("\n## ")[0];
	const rows = [...table.matchAll(/^\| \[([^\]]+)\]\(https:\/\/github.com\/([^)]+)\) \| .+? \| ([^|]+) \| \[(?:Website|Repository)\]\(([^)]+)\) \|$/gm)];
	assert.ok(rows.length);
	assert.deepEqual(projects.map(row => row.slice(1)), rows.map(row => row.slice(1, 4)));
	const urls = rows.map(row => row[4]);
	for (const name of ["show-card", "card-link"]) {
		const links = Array.from(shell.matchAll(new RegExp('<a class="' + name + '" href="([^"]+)"', "g")), m => m[1]);
		assert.deepEqual(links, urls, name);
	}
	const aliases = new Map();
	for (const [, names, slug] of shell.matchAll(/data-aliases="([^"]*)" data-slug="([^"]+)"/g)) {
		for (const name of [slug, ...names.split(" ").filter(Boolean)]) {
			assert.ok(!aliases.has(name), "duplicate project route " + name);
			aliases.set(name, slug);
		}
	}
	for (const [name, slug] of Object.entries({doclens: "goscan", middlelan: "middleman", remanence: "datadoc", remanance: "datadoc"})) {
		assert.equal(aliases.get(name), slug);
	}
	assert.equal(new Set(urls).size, projects.length);
	assert.doesNotMatch(shell, /xmhrnx\.github\.io/i);
	for (const [i, url] of urls.entries()) {
		const [slug, , repo] = projects[i];
		assert.equal(new URL(url).protocol, "https:");
		if (url.startsWith("https://github.com/")) assert.equal(url, "https://github.com/" + repo);
		if (new URL(url).hostname.endsWith(".giode.dev")) assert.equal(url, "https://" + slug + ".giode.dev/");
	}
});

test("navigation and search cover every guide and internal documentation links resolve", () => {
	const routes = new Map();
	for (const [file, page] of articles) {
		const path = file.replace(/\.html$/, "").replace(/\/README$/, "");
		routes.set(path, new Set(Array.from(page.matchAll(/ id="([^"]+)"/g), m => m[1])));
	}
	const nav = Array.from(shell.matchAll(/class="side-link" href="#\/docs\/([^"]+)"/g), m => m[1]);
	assert.deepEqual(nav.sort(), [...routes.keys()].filter(path => path !== "README").sort());
	function check(href, from) {
		if (!href.startsWith("#/docs/")) return;
		const [path, id] = href.slice("#/docs/".length).split("#");
		assert.ok(routes.has(path) && (!id || routes.get(path).has(id)), from + " → " + href);
	}
	for (const [, href] of shell.matchAll(/href="([^"]+)"/g)) check(href, "site");
	for (const [file, html] of articles) {
		for (const [, href] of html.matchAll(/<a\b[^>]* href="([^"]+)"/g)) {
			check(docLink(href, file.slice(0, -5)).href, file);
		}
	}
});

test("deployment rejects a release site with stale project links", (t) => {
	const dir = mkdtempSync(join(tmpdir(), "giode-catalog-"));
	t.after(() => rmSync(dir, { recursive: true, force: true }));
	const release = join(dir, "release");
	mkdirSync(release);
	writeFileSync(join(release, "index.html"), shell.replace(/class="show-card" href="[^"]+"/, 'class="show-card" href="https://old.example/"'));
	assert.throws(() => execFileSync(process.execPath, [
		join(root, ".github/scripts/stage-site.mjs"), release, out, "v2.0.32-alpha.1", join(dir, "site"),
	], { stdio: "pipe" }), /same app catalog/);
});

test("older releases and Next publish the current notice and self-hosted fonts", (t) => {
	const dir = mkdtempSync(join(tmpdir(), "giode-site-"));
	t.after(() => rmSync(dir, { recursive: true, force: true }));
	const release = join(dir, "release");
	const next = join(dir, "main");
	const site = join(dir, "site");
	for (const build of [release, next]) mkdirSync(join(build, "docs"), { recursive: true });

	writeFileSync(join(release, "index.html"), `<head>
		<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
		<link href="https://fonts.googleapis.com/css2?family=Inter" rel="stylesheet">
		</head><header></header><footer class="footer"><a href="#/docs/contributing">Contributing</a></footer>`);
	writeFileSync(join(release, "docs/privacy.md"), "Old notice");
	writeFileSync(join(next, "index.html"), shell);
	writeFileSync(join(next, "docs/privacy.html"), articles.get("privacy.html"));
	writeFileSync(join(release, "docs/privacy.html"), "Old page");
	cpSync(join(root, "web/public/fonts"), join(next, "fonts"), { recursive: true });
	const notice = read(join(root, "docs/privacy.md"));
	writeFileSync(join(next, "docs/privacy.md"), notice);
	execFileSync(process.execPath, [join(root, ".github/scripts/stage-site.mjs"), release, next, "v2.0.20-alpha.1", site]);

	for (const build of [site, join(site, "next")]) {
		const html = read(join(build, "index.html"));
		assert.match(html, /id="other-docs-version"/);
		assert.match(html, /src="\.\/version-link\.js"/);
		assert.doesNotMatch(html, /\{\{(?:href|channel|other)\}\}/);
		assert.doesNotMatch(html, /fonts\.(googleapis|gstatic)\.com/);
		assert.match(html, /<footer[^>]*>[\s\S]*href="#\/docs\/privacy">Privacy<\/a>[\s\S]*<\/footer>/);
		assert.equal(read(join(build, "docs/privacy.md")), notice);
		assert.equal(read(join(build, "docs/privacy.html")), articles.get("privacy.html"));
		assert.match(html, /href="\.?\/fonts\/fonts.css"/);
		const css = read(join(build, "fonts/fonts.css"));
		assert.match(css, /font-family: 'Inter'/);
		assert.match(css, /font-family: 'JetBrains Mono'/);
		assert.doesNotMatch(css, /https?:/);
		for (const [, path] of css.matchAll(/url\(([^)]+)\)/g)) {
			const font = readFileSync(join(build, "fonts", path));
			assert.equal(font.toString("ascii", 0, 4), "wOF2", path);
		}
	}
});
