// Cloudflare Pages replaces the whole deployment. Assemble both checkouts in a
// fresh directory, including the version switcher for older release builds.
import { cp, mkdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";

const [releaseBuild, nextBuild, tag, output] = process.argv.slice(2);
if (!output || !/^v\d+\.\d+\.\d+(?:[-+][\w.+-]+)?$/.test(tag)) {
	throw new Error("Usage: stage-site.mjs RELEASE_DIST NEXT_DIST VERSION_TAG NEW_OUTPUT_DIR");
}

const template = await readFile(new URL("../../web/version-nav.html", import.meta.url), "utf8");
for (const [build, destination, channel, other, href] of [
	[releaseBuild, output, `Release ${tag}`, "Next (main)", "./next/"],
	[nextBuild, join(output, "next"), "Next (main)", `Release ${tag}`, "../"],
]) {
	await mkdir(destination);
	await cp(build, destination, { recursive: true });
	const index = join(destination, "index.html");
	const html = await readFile(index, "utf8");
	if (!html.includes("</header>")) throw new Error(`Missing site header in ${index}`);
	const nav = template.replace("{{channel}}", channel).replace("{{other}}", other).replace("{{href}}", href);
	await writeFile(index, html.replace("</header>", () => "</header>\n" + nav));
}
