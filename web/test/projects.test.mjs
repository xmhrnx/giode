import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { test } from "node:test";

test("showcase order, platform badges and project icons", () => {
	const { Projects, Platforms } = JSON.parse(execFileSync("go", ["run", "./web/site/cmd/apps", "-json"], {
		cwd: new URL("../../", import.meta.url), encoding: "utf8",
	}));
	assert.deepEqual(Projects.slice(0, 10).map(p => p.Slug), [
		"goplay", "gocode", "orchard", "serverus", "anyfile",
		"pocket-agent", "silicondb", "gedanken", "designtool", "gopdf",
	]);
	const platforms = new Set(Platforms.map(p => p.ID));
	for (const { Slug, Platforms, Website } of Projects) {
		for (const platform of Platforms) assert.ok(platforms.has(platform), platform);
		const icon = readFileSync(new URL(`../public/examples/${Slug}/icon.png`, import.meta.url));
		assert.equal(icon.toString("hex", 0, 8), "89504e470d0a1a0a", Slug);
		const width = icon.readUInt32BE(16);
		assert.equal(icon.readUInt32BE(20), width, Slug);
		assert.ok(width >= 256, Slug);
		if (Website) assert.equal(width, 256, Slug);
	}
});
