import { defineConfig } from "vite";
import fs from "node:fs";
import { buildDocs } from "./doc-variants.mjs";
import path from "node:path";

const docsDir = path.resolve(import.meta.dirname, "../docs");

// Serve and publish the same Markdown with generated syntax alternatives.
function docsPlugin() {
	let files;
	function documents() {
		return files ??= buildDocs(docsDir);
	}
	return {
		name: "giode-docs",
		configureServer(server) {
			server.watcher.add(docsDir);
			server.watcher.on("all", (_event, file) => {
				if (file.startsWith(docsDir + path.sep)) files = undefined;
			});
			server.middlewares.use("/docs/", (req, res, next) => {
				const file = decodeURIComponent(req.url.split("?")[0]).replace(/^\/+/, "");
				if (!file.endsWith(".md")) return next();
				const source = documents().get(file);
				if (source === undefined) {
					res.statusCode = 404;
					res.end("not found");
					return;
				}
				res.setHeader("Content-Type", "text/markdown; charset=utf-8");
				res.end(source);
			});
		},
		generateBundle() {
			for (const [file, source] of documents()) {
				this.emitFile({ type: "asset", fileName: "docs/" + file, source });
			}
		},
	};
}

// Extract matching landing-page samples from the two source programs.
function readSamples(file) {
	const parts = fs.readFileSync(file, "utf8").split(/^\/\/ ([A-Z]+)\r?\n/m);
	const samples = {};
	for (let i = 1; i < parts.length; i += 2) {
		samples[parts[i].toLowerCase()] = parts[i + 1].trim();
	}
	return samples;
}

function snippetsPlugin() {
	const id = "virtual:snippets";
	const dir = path.resolve(import.meta.dirname, "snippets/home");
	return {
		name: "giode-snippets",
		resolveId(src) {
			return src === id ? "\0" + id : null;
		},
		load(src) {
			if (src !== "\0" + id) return null;
			const samples = {};
			for (const [lang, name] of [["go", "main.go"], ["gox", "gox/main.gox"]]) {
				const file = path.join(dir, name);
				this.addWatchFile(file);
				samples[lang] = readSamples(file);
			}
			return "export default " + JSON.stringify(samples) + ";";
		},
	};
}

export default defineConfig({
	// Relative asset URLs so the build works when served from a
	// subpath, as on GitHub Pages.
	base: "./",
	plugins: [docsPlugin(), snippetsPlugin()],
});
