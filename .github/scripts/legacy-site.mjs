// Bridge v2.0.32-alpha.1 until the next framework release. Its Giode app
// already renders the full document and articles, but assumed a separate
// packaging step. Keep its docs and entry point with the corrected navigation.
import { cpSync, mkdirSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { pathToFileURL } from "node:url";

const root = process.cwd();
const current = resolve(import.meta.dirname, "../../web");
for (const file of ["site/catalog/navigation.go", "src/pages/docs.js", "src/pages/doc-links.js",
	"src/pages/examples.js", "src/style.css"]) {
	cpSync(join(current, file), join(root, file));
}
cpSync(join(current, "markdown.mjs"), join(root, "src/markdown.js"));
const load = file => import(pathToFileURL(join(root, file)));
const { buildSite } = await load("build-site.mjs");
const { buildDocs } = await load("doc-variants.mjs");
const docs = buildDocs(resolve(root, "../docs"));
const { shell, articles, styles } = buildSite(docs);
if (!styles || !shell.includes('id="giode-root"')) throw new Error("Unsupported release site");

const out = join(root, "dist/web");
cpSync("public", out, { recursive: true });
for (const name of ["pages", "widgets.js", "download.js"]) {
	cpSync(join("src", name), join(out, name), { recursive: true });
}
cpSync("src/main.js", join(out, "app.js"));
writeFileSync(join(out, "index.html"), shell);
for (const [name, css] of styles) writeFileSync(join(out, name), css);
for (const [name, content] of [...docs, ...articles]) {
	const file = join(out, "docs", name);
	mkdirSync(dirname(file), { recursive: true });
	writeFileSync(file, content);
}
