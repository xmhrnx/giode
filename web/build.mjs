// Build the documentation website independently of the Giode app runtime.
// Both channels share a shell and catalog. Only the docs, samples and live
// gallery come from the selected checkout.
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { buildDocs } from "./doc-variants.mjs";
import { escapeHtml as html, render, syntaxTabs } from "./markdown.mjs";
import { home } from "./site/home.mjs";
import { icon, platformIcon } from "./site/icons.mjs";

const web = import.meta.dirname;
const root = resolve(process.argv[2] || dirname(web));
const out = join(root, "web/dist/site");
const catalog = JSON.parse(execFileSync("go", ["run", "./web/site/cmd/apps", "-json"], { cwd: dirname(web) }));
const read = file => readFileSync(join(root, "web", file), "utf8");
const docs = buildDocs(join(root, "docs"));
const route = file => file.replace(/\.md$/, "").replace(/\/README$/, "");
const paths = new Set([...docs.keys()].map(route));
const groups = catalog.Navigation.map(({ Title, Items }) => ({
	Title, Items: Items.filter(item => paths.has(item.Path)),
})).filter(group => group.Items.length);
const pages = groups.flatMap(group => group.Items.map(item => ({ ...item, section: group.Title })));
const platforms = new Map(catalog.Platforms.map(p => [p.ID, p.Name]));
for (const p of catalog.Projects) p.URL = p.Website || "https://github.com/" + p.Repo;

function samples(file) {
	const parts = read(file).split(/^\/\/ ([A-Z]+)\r?\n/m);
	const result = {};
	for (let i = 1; i < parts.length; i += 2) result[parts[i].toLowerCase()] = parts[i + 1].trim();
	return result;
}

function card(p) {
	const chips = p.Platforms.map(id => `<span class="chip">${platformIcon(id)}${html(platforms.get(id))}</span>`).join("");
	return `<article class="example-card" data-aliases="${html((p.Aliases || []).join(" "))}" data-slug="${html(p.Slug)}" style="--accent:${html(p.Accent)}">
		<div class="example-top">
			<img class="app-icon" src="examples/${html(p.Slug)}/icon.png" alt="" width="64" height="64" loading="lazy">
			<span class="category">${html(p.Category)}</span>
		</div>
		<h2><a class="card-link" href="${html(p.URL)}" target="_blank" rel="noopener">${html(p.Name)}</a></h2>
		<p>${html(p.Tagline)}</p>
		<div class="chips">${chips}</div>
		<span class="more">${p.Website ? "Visit website" : "View repository"} ${icon("external", 14)}</span>
	</article>`;
}

function gallery({ ID, Name, TryIt, Docs }) {
	const links = catalog.Gallery.map(item =>
		`<a href="#/gallery/${item.ID}"${item.ID === ID ? ' aria-current="page"' : ""}>${html(item.Name)}</a>`);
	const code = syntaxTabs(read("gallery/_gox/" + ID + ".gox").trimEnd(), read("gallery/" + ID + ".go").trimEnd());
	return `<template id="gallery-${ID}" data-title="${html(Name)} · Component gallery - Giode">
		<section class="container gallery">
			<h1>Component gallery</h1>
			<nav class="gallery-nav" aria-label="Components">${links.join("")}</nav>
			<div class="gallery-details"><h2>${html(Name)}</h2><a href="#/docs/${Docs}">API reference</a></div>
			<p>${html(TryIt)}</p>
			<iframe class="gallery-preview" src="./preview/index.html#${ID}" title="Interactive ${html(Name)} preview"></iframe>
			<h2>Source</h2>
			<p>Add the file to your main package and pass <code>${ID}View()</code> to <code>app.Run</code>.</p>
			${code}
		</section>
	</template>`;
}

function sidebar({ Title, Items }) {
	const links = Items.map(item => `<a class="side-link" href="#/docs/${item.Path}">${html(item.Label)}</a>`);
	return `<div class="side-section"><div class="side-title">${html(Title)}</div>${links.join("")}</div>`;
}

function pageLink(item, cls, label) {
	if (!item) return "<span></span>";
	return `<a class="pn ${cls}" href="#/docs/${item.Path}"><span>${label}</span>${html(item.Label)}</a>`;
}

function article(file, source) {
	const path = route(file);
	const i = pages.findIndex(item => item.Path === path);
	const title = (source.match(/^#\s+(.*)$/m)?.[1] || "Docs").replaceAll("`", "");
	const { html: body, toc } = render(source);
	const crumbs = i < 0 ? "" : `<div class="crumbs"><a href="#/docs/index">Docs</a><span>/</span>${html(pages[i].section)}</div>`;
	const links = toc.map(h => `<a class="l${h.level}" data-id="${h.id}" href="#/docs/${path}#${h.id}">${html(h.text)}</a>`);
	const index = toc.length < 2 ? "" : `<div class="toc"><div class="toc-title">On this page</div>${links.join("")}</div>`;
	return `<article class="docs-main" data-title="${html(title)} - Giode">
		${crumbs}
		<div class="prose">${body}</div>
		<div class="doc-foot"><a href="https://github.com/xmhrnx/giode/edit/main/docs/${file}" target="_blank" rel="noopener">Edit this page on GitHub</a></div>
		<nav class="prevnext" aria-label="Previous and next pages">
			${pageLink(pages[i - 1], "prev", "Previous")}
			${pageLink(i >= 0 && pages[i + 1], "next", "Next")}
		</nav>
	</article><aside class="docs-toc">${index}</aside>`;
}

const go = samples("snippets/home/main.go");
const gox = samples("snippets/home/gox/main.gox");
const code = Object.fromEntries(Object.keys(go).map(key => [key, syntaxTabs(gox[key], go[key])]));
const slots = {
	home: home(catalog, code),
	apps: catalog.Projects.map(card).join("\n"),
	gallery: catalog.Gallery.map(gallery).join("\n"),
	sidebar: groups.map(sidebar).join("\n"),
};
const shell = readFileSync(join(web, "index.html"), "utf8");
mkdirSync(out, { recursive: true });
writeFileSync(join(out, "index.html"), shell.replace(/<!--(home|apps|gallery|sidebar)-->/g, (_, key) => slots[key]));
cpSync(join(web, "public"), out, { recursive: true });
cpSync(join(web, "src"), join(out, "src"), { recursive: true });
for (const [file, markdown] of docs) {
	const dest = join(out, "docs", file);
	mkdirSync(dirname(dest), { recursive: true });
	writeFileSync(dest, markdown);
	writeFileSync(dest.replace(/\.md$/, ".html"), article(file, markdown));
}

// The gallery iframe is the only Giode application on the site.
execFileSync("go", ["run", "./cli/cmd/giode", "build", "web", "-C", join(root, "web/gallery"), "-o", join(out, "preview")],
	{ cwd: dirname(web), stdio: "inherit" });
