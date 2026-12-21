// Supply trusted, highlighted samples and the site's content to the GOX views.
// Compile the same web target users build with the CLI.
import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { INSTALL, FEATURES, SAMPLES, demos } from "./site/content.mjs";
import { PROJECTS, PLATFORM_NAMES } from "./src/projects.js";
import { NAV, PAGES } from "./src/nav.js";
import { syntaxTabs, render } from "./src/markdown.js";
import { icon, platformIcon } from "./src/pages/icons.js";

const cwd = import.meta.dirname;

function read(file) {
	return readFileSync(path.join(cwd, file), "utf8");
}

function samples(file) {
	const parts = read(file).split(/^\/\/ ([A-Z]+)\r?\n/m);
	const result = {};
	for (let i = 1; i < parts.length; i += 2) result[parts[i].toLowerCase()] = parts[i + 1].trim();
	return result;
}

function content(documents) {
	const articles = Array.from(documents, ([file, source]) => {
		const route = file.replace(/\.md$/, "").replace(/\/README$/, "");
		const index = PAGES.findIndex((page) => page.path === route);
		const { html, toc } = render(source);
		const title = (source.match(/^#\s+(.*)$/m)?.[1] || "Docs").replaceAll("`", "");
		return {
			file, path: route, title, body: html, toc,
			section: PAGES[index]?.section,
			previous: PAGES[index - 1],
			next: index < 0 ? null : PAGES[index + 1],
		};
	});
	const go = samples("snippets/home/main.go");
	const gox = samples("snippets/home/gox/main.gox");
	const code = Object.fromEntries(Object.keys(go).map((key) => [key, syntaxTabs(gox[key], go[key])]));
	const icons = Object.fromEntries(FEATURES.map((feature) => [feature.icon, icon(feature.icon)]));
	for (const [name, size] of [["copy", 16], ["arrow", 16], ["arrow", 18], ["spark", 14], ["external", 14]]) {
		icons[name + size] = icon(name, size);
	}
	const platforms = Object.entries(PLATFORM_NAMES).map(([id, name]) => ({ id, name }));
	for (const { id } of platforms) {
		for (const size of [14, 16, 28]) icons[id + size] = platformIcon(id, size);
	}
	const gallery = Array.from(demos, ([id, demo]) => ({
		id, ...demo,
		source: syntaxTabs(read("gallery/_gox/" + id + ".gox").trimEnd(), read("gallery/" + id + ".go").trimEnd()),
	}));
	return {
		articles, icons, code, platforms, gallery,
		projects: PROJECTS, navigation: NAV, install: INSTALL, features: FEATURES, samples: SAMPLES,
	};
}

export function buildSite(documents) {
	const dir = mkdtempSync(path.join(tmpdir(), "giode-site-"));
	const data = path.join(cwd, "site/content.json");
	let created = false;
	try {
		writeFileSync(data, JSON.stringify(content(documents)), { flag: "wx" });
		created = true;
		execFileSync("go", ["run", "./cli/cmd/giode", "build", "web", "-C", "web/site", "-o", dir], {
			cwd: path.resolve(cwd, ".."),
			stdio: "inherit",
		});
		const page = readFileSync(path.join(dir, "index.html"), "utf8");
		const body = page.match(/<div id="giode-root">([\s\S]*)<\/div><\/body>/)?.[1];
		if (!body || page.includes('src="./giode.js"')) throw new Error("Expected a static Giode website");

		// Keep article bodies out of the initial page. Each route loads its own file.
		const articles = new Map();
		const shell = body.replace(/<template data-article="([^"]+)">([\s\S]*?)<\/template>/g,
			(_, file, article) => {
				articles.set(file.replace(/\.md$/, ".html"), article);
				return "";
			});
		if (articles.size !== documents.size) throw new Error("Missing prerendered Giode articles");
		return { shell, articles };
	} finally {
		if (created) rmSync(data, { force: true });
		rmSync(dir, { recursive: true, force: true });
	}
}
