// Cloudflare Pages replaces the whole deployment. Assemble both checkouts in a
// fresh directory, including the version switcher for older release builds.
import { existsSync } from "node:fs";
import { cp, mkdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";

const [releaseBuild, nextBuild, tag, output] = process.argv.slice(2);
if (!output || !/^v\d+\.\d+\.\d+(?:[-+][\w.+-]+)?$/.test(tag)) {
	throw new Error("Usage: stage-site.mjs RELEASE_DIST NEXT_DIST VERSION_TAG NEW_OUTPUT_DIR");
}

// The app catalog is independent of the framework version. Fail before
// upload if the release checkout rendered stale cards or lacks an icon.
function projects(html) {
	return html.match(/<a class="(?:show-card|card-link)" href="[^"]+"|src="examples\/[^"]+\/icon.png"/g) || [];
}

// Use the current GOX switcher even for releases predating it.
const nextHTML = await readFile(join(nextBuild, "index.html"), "utf8");
const switcher = /<template id="version-nav">([\s\S]*?)<\/template>/;
const template = nextHTML.match(switcher)?.[1];
if (!template) throw new Error("Missing Giode version switcher");
for (const [build, destination, channel, other, href] of [
	[releaseBuild, output, `Release ${tag}`, "Next (main)", "./next/"],
	[nextBuild, join(output, "next"), "Next (main)", `Release ${tag}`, "../"],
]) {
	await mkdir(destination);
	await cp(build, destination, { recursive: true });
	const index = join(destination, "index.html");
	let html = await readFile(index, "utf8");
	// The notice describes the deployed site, even when the framework tag
	// predates the notice or still requests fonts from Google.
	if (destination === output) {
		if (html.includes('id="examples-page"')) {
			if (projects(html).join("\n") !== projects(nextHTML).join("\n")) {
				throw new Error("Release and Next must use the same app catalog");
			}
			for (const [, icon] of html.matchAll(/src="(examples\/[^"]+\/icon.png)"/g)) {
				if (!existsSync(join(destination, icon))) throw new Error("Missing app icon " + icon);
			}
		}
		await cp(join(nextBuild, "docs/privacy.md"), join(destination, "docs/privacy.md"));
		// GOX releases load prerendered articles. Legacy sites render Markdown.
		const notice = join(destination, "docs/privacy.html");
		if (existsSync(notice)) await cp(join(nextBuild, "docs/privacy.html"), notice);
		if (html.includes("fonts.googleapis.com")) {
			await cp(join(nextBuild, "fonts"), join(destination, "fonts"), { recursive: true });
			html = html.replace(/<link\b[^>]*https:\/\/fonts\.(?:googleapis|gstatic)\.com[^>]*>\s*/g, "")
				.replace("</head>", '<link rel="stylesheet" href="./fonts/fonts.css">\n</head>');
		}
		if (!html.includes('href="#/docs/privacy"')) {
			html = html.replace('<footer class="footer">', '<footer class="footer" style="display:block">')
				.replace('Contributing</a>', 'Contributing</a><a href="#/docs/privacy">Privacy</a>');
		}
	}
	if (!html.includes('href="#/docs/privacy"') || /fonts\.(?:googleapis|gstatic)\.com/.test(html)) {
		throw new Error(`Missing Privacy link or external Google Fonts in ${index}`);
	}
	if (!html.includes("</header>")) throw new Error(`Missing site header in ${index}`);
	const nav = template.replace("{{channel}}", channel).replace("{{other}}", other).replace("{{href}}", href);
	await writeFile(index, html.replace(switcher, "").replace("</header>", () => "</header>\n" + nav +
		'<script defer src="./version-link.js"></script>'));
	await cp(new URL("./version-link.js", import.meta.url), join(destination, "version-link.js"));
}
