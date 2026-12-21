// Prepare only Markdown and syntax-highlighted samples. The Giode app owns
// the page, metadata, catalog, navigation and all other site content.
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { buildDocs } from "./doc-variants.mjs";
import path from "node:path";
import { syntaxTabs, render } from "./markdown.mjs";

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
		const { html, toc } = render(source);
		const title = (source.match(/^#\s+(.*)$/m)?.[1] || "Docs").replaceAll("`", "");
		return { file, path: route, title, body: html, toc };
	});
	const go = samples("snippets/home/main.go");
	const gox = samples("snippets/home/gox/main.gox");
	const code = Object.fromEntries(Object.keys(go).map((key) => [key, syntaxTabs(gox[key], go[key])]));
	const gallery = {};
	for (const file of readdirSync(path.join(cwd, "gallery/_gox"))) {
		if (!file.endsWith(".gox")) continue;
		const id = path.basename(file, ".gox");
		gallery[id] = syntaxTabs(read("gallery/_gox/" + file).trimEnd(), read("gallery/" + id + ".go").trimEnd());
	}
	return { articles, code, gallery };
}

// Run by both giode build web and giode run web. Keep documentation and
// gallery files out of the homepage response and out of the source tree.
export default async function prerender({ render, outDir, giode }) {
	const documents = buildDocs(path.resolve(cwd, "../docs"));
	const page = await render(content(documents));
	if (page.Interactive) throw new Error("The documentation shell must be static");

	const articles = new Map();
	page.Body = page.Body.replace(/<template data-article="([^"]+)">([\s\S]*?)<\/template>/g,
		(_, file, html) => {
			if (!documents.has(file) || articles.has(file)) throw new Error("Unexpected article " + file);
			articles.set(file, html);
			return "";
		});
	for (const [file, markdown] of documents) {
		if (!articles.has(file)) throw new Error("Missing prerendered article " + file);
		const dest = path.join(outDir, "docs", file);
		mkdirSync(path.dirname(dest), { recursive: true });
		writeFileSync(dest, markdown);
		writeFileSync(dest.replace(/\.md$/, ".html"), articles.get(file));
	}

	// Browsers resolve the entry module's relative imports next to app.js.
	for (const asset of ["pages", "widgets.js", "download.js"]) {
		cpSync(path.join(cwd, "src", asset), path.join(outDir, asset), { recursive: true });
	}
	cpSync(path.join(cwd, "public"), outDir, { recursive: true });
	execFileSync(giode, ["build", "web", "-o", path.join(outDir, "preview")],
		{ cwd: path.join(cwd, "gallery"), stdio: "inherit" });
	return page;
}
