import { defineConfig } from "vite";
import { buildSite } from "./build-site.mjs";
import { buildDocs } from "./doc-variants.mjs";
import path from "node:path";

const docsDir = path.resolve(import.meta.dirname, "../docs");

// Serve and publish the same Markdown with generated syntax alternatives.
function giodeSite() {
	let files, site;
	const documents = () => files ??= buildDocs(docsDir);
	const render = () => site ??= buildSite(documents());
	return {
		name: "giode-site",
		transformIndexHtml(html) {
			return html.replace("<!--giode-site-->", () => render().shell);
		},
		configureServer(server) {
			server.watcher.add(docsDir);
			server.watcher.on("all", (_, file) => {
				if (!file.startsWith(docsDir + path.sep) && !/\.go(x)?$/.test(file)) return;
				files = site = undefined;
				server.ws.send({ type: "full-reload" });
			});
			server.middlewares.use("/docs/", (req, res, next) => {
				const file = decodeURIComponent(req.url.split("?")[0]).replace(/^\/+/, "");
				const markdown = file.endsWith(".md");
				if (!markdown && !file.endsWith(".html")) return next();
				const source = (markdown ? documents() : render().articles).get(file);
				if (source === undefined) {
					res.statusCode = 404;
					res.end("not found");
					return;
				}
				res.setHeader("Content-Type", markdown ? "text/markdown; charset=utf-8" : "text/html; charset=utf-8");
				res.end(source);
			});
		},
		generateBundle() {
			for (const [file, source] of [...documents(), ...render().articles]) {
				this.emitFile({ type: "asset", fileName: "docs/" + file, source });
			}
		},
	};
}

export default defineConfig({
	// Relative asset URLs so the build works when served from a
	// subpath, as on GitHub Pages.
	base: "./",
	plugins: [giodeSite()],
});
