// Prepare only Markdown and syntax-highlighted samples. The Giode app owns
// the page, metadata, catalog, navigation and all other site content.
import { execFileSync } from "node:child_process";
import { readFileSync, readdirSync, writeFileSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { syntaxTabs, render } from "./src/markdown.js";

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
		if (!page.includes('id="giode-root"') || page.includes('src="./giode.js"')) throw new Error("Expected a static Giode website");

		// Keep article bodies out of the initial page. Each route loads its own file.
		const articles = new Map();
		const shell = page.replace(/<template data-article="([^"]+)">([\s\S]*?)<\/template>/g,
			(_, file, article) => {
				articles.set(file.replace(/\.md$/, ".html"), article);
				return "";
			});
		if (articles.size !== documents.size) throw new Error("Missing prerendered Giode articles");
		const styles = new Map(["giode.css", "app.css"].map(file => [file, readFileSync(path.join(dir, file), "utf8")]));
		return { shell, articles, styles };
	} finally {
		if (created) rmSync(data, { force: true });
		rmSync(dir, { recursive: true, force: true });
	}
}
