import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

import { buildSite } from "../build-site.mjs";
import { buildDocs } from "../doc-variants.mjs";

const root = resolve(import.meta.dirname, "../..");
const read = (file) => readFileSync(file, "utf8");

const docs = buildDocs(join(root, "docs"));
const { shell, articles } = buildSite(docs);

test("the Giode web build renders the website and every article", () => {
	assert.match(shell, /^<!doctype html>/);
	assert.match(shell, /<meta name="generator" content="Giode">/);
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

test("home and Examples cards follow Go catalog order", () => {
	const icons = Array.from(shell.matchAll(/src="examples\/([^/]+)\/icon\.png"/g), m => m[1]);
	const slugs = execFileSync("go", ["run", "./web/site/cmd/apps"], {cwd: root, encoding: "utf8"})
		.trim().split("\n").map(row => row.split("\t")[0]);
	assert.ok(slugs.length);
	assert.deepEqual(icons, [...slugs, ...slugs]);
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
