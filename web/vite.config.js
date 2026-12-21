import { defineConfig } from "vite";
import { buildSite } from "./build-site.mjs";
import { buildDocs } from "./doc-variants.mjs";
import path from "node:path";

const docsDir = path.resolve(import.meta.dirname, "../docs");

// Giode emits the full page. Vite only bundles the site's optional browser
// enhancements and serves the same generated pages during development.
function giodeSite() {
	let files, site;
	const documents = () => files ??= buildDocs(docsDir);
	const render = () => site ??= buildSite(documents());
	return {
		name: "giode-site",
		configureServer(server) {
			server.watcher.add(docsDir);
			server.watcher.on("all", (_, file) => {
				if (!file.startsWith(docsDir + path.sep) && !/\.(go|gox|toml|css)$/.test(file)) return;
				files = site = undefined;
				server.ws.send({ type: "full-reload" });
			});
			server.middlewares.use(async (req, res, next) => {
				try {
					const url = req.url.split("?")[0];
					if (url === "/" || url === "/index.html") {
						const page = render().shell.replace('src="./app.js"', 'src="./src/main.js"');
						res.setHeader("Content-Type", "text/html; charset=utf-8");
						res.end(await server.transformIndexHtml(url, page));
					} else if (url === "/giode.css" || url === "/app.css") {
						res.setHeader("Content-Type", "text/css; charset=utf-8");
						res.end(render().styles.get(url.slice(1)));
					} else if (url.startsWith("/docs/")) {
						const file = decodeURIComponent(url.slice(6));
						const markdown = file.endsWith(".md");
						const source = (markdown ? documents() : render().articles).get(file);
						if (source === undefined) {
							res.statusCode = 404;
							res.end("not found");
							return;
						}
						res.setHeader("Content-Type", markdown ? "text/markdown; charset=utf-8" : "text/html; charset=utf-8");
						res.end(source);
					} else next();
				} catch (error) {
					next(error);
				}
			});
		},
		generateBundle() {
			const { shell, articles, styles } = render();
			this.emitFile({ type: "asset", fileName: "index.html", source: shell });
			for (const [fileName, source] of styles) this.emitFile({ type: "asset", fileName, source });
			for (const [file, source] of [...documents(), ...articles]) {
				this.emitFile({ type: "asset", fileName: "docs/" + file, source });
			}
		},
	};
}

export default defineConfig({
	base: "./",
	build: { rollupOptions: { input: "src/main.js", output: { entryFileNames: "app.js" } } },
	plugins: [giodeSite()],
});
