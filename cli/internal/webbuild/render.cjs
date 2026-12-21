// Use the same js/wasm binary at build time and in the browser.
const fs = require("node:fs");
const { pathToFileURL } = require("node:url");
const [, , driver, wasm, output, hook, outDir, giode] = process.argv;
if (!globalThis.crypto) globalThis.crypto = require("node:crypto").webcrypto;
require(driver);

let rendered = false;
async function render(data) {
	if (rendered) throw new Error("render() can only be called once");
	rendered = true;
	const go = new Go();
	go.exit = code => { process.exitCode = code; };
	let page;
	globalThis.giodePublish = json => { page = JSON.parse(json); };
	if (data !== undefined) globalThis.giodePrerenderData = JSON.stringify(data);
	const { instance } = await WebAssembly.instantiate(fs.readFileSync(wasm), go.importObject);
	await go.run(instance);
	if (!page) throw new Error("No page rendered. Call web.Run or app.Run.");
	return page;
}

async function main() {
	const build = hook ? (await import(pathToFileURL(hook))).default : null;
	const page = hook ? await build({ render, outDir, giode }) : await render();
	if (!rendered || typeof page?.Body !== "string") {
		throw new Error("The prerender module must return the page from render()");
	}
	fs.writeFileSync(output, JSON.stringify(page), {flag: "wx"});
}

main().catch(error => { console.error(error); process.exitCode = 1; });
