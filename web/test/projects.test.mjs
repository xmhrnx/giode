import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { PLATFORM_NAMES, PROJECTS } from "../src/projects.js";

test("each example has a distinct route, website and 256px app icon", () => {
	const routes = new Set();
	const websites = new Set();
	for (const project of PROJECTS) {
		const { slug, aliases = [], website, repo, platforms } = project;
		for (const route of [slug, ...aliases]) {
			assert.ok(!routes.has(route), `Duplicate route: ${route}`);
			routes.add(route);
		}
		assert.ok(!websites.has(website), `Duplicate website: ${website}`);
		websites.add(website);
		if (repo?.startsWith("xmhrnx/")) {
			assert.equal(website, `https://${slug}.giode.dev/`);
		}
		for (const platform of platforms) assert.ok(PLATFORM_NAMES[platform], platform);
		const icon = readFileSync(new URL(`../public/examples/${slug}/icon.png`, import.meta.url));
		assert.equal(icon.toString("hex", 0, 8), "89504e470d0a1a0a", slug);
		assert.equal(icon.readUInt32BE(16), 256, slug);
		assert.equal(icon.readUInt32BE(20), 256, slug);
	}
});
