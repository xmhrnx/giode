import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { buildDocs } from "../doc-variants.mjs";
import { render } from "../src/markdown.js";

const fence = (info, code) => ["```" + info, code, "```"].join("\n");
const count = (html, token) => html.split(token).length - 1;

test("plain Go opens in GOX and preserves code, title and one copy button per panel", () => {
	const { html } = render(fence('go title="Count"', 'var n = 3'));
	assert.match(html, /aria-selected="true"[^>]*>GOX</);
	assert.match(html, /aria-selected="false"[^>]*>Go</);
	assert.equal(count(html, ">Count<"), 2);
	assert.equal(count(html, 'aria-label="Copy code"'), 2);
	assert.equal(count(html, "n = "), 2);
});

test("authored examples preserve the two sources, independently of adjacent examples and OS tabs", () => {
	const go = fence('go tab="Go"', 'giode.Text("first")');
	const gox = fence('gox tab="GOX"', '<text>first</text>');
	const os = [fence('sh tab="Linux"', 'make'), fence('ps1 tab="Windows"', 'go build')];
	const { html } = render([go, gox, ...os, gox, go].join("\n\n"));
	assert.equal(count(html, 'aria-label="Example syntax"'), 2);
	assert.equal(count(html, 'aria-label="Code example"'), 1);
	assert.equal(count(html, 'aria-selected="true"'), 3);
	assert.equal(count(html, ">GOX<"), 2);
	assert.match(html, /aria-selected="true"[^>]*>Linux</);
	assert.equal(count(html, 'class="lang-ps1"'), 1);
	assert.match(html, /&lt;text&gt;/);
});

test("a syntax-only GOX example never advertises tag syntax as ordinary Go", () => {
	const { html } = render(fence("gox", "<Card />"));
	assert.match(html, /class="lang-gox"/);
	assert.doesNotMatch(html, /class="lang-go"|role="tab"/);
});

test("all documentation Go examples have a corresponding GOX tab after building", (t) => {
	const docs = fileURLToPath(new URL("../../docs/", import.meta.url));
	let total = 0;
	let changed = 0;
	for (const [file, text] of buildDocs(docs)) {
		const source = fs.readFileSync(path.join(docs, file), "utf8");
		const goCount = (source.match(/^\s*```go\b/gm) || []).length;
		for (const [, code] of text.matchAll(/^```gox[^\n]*\n([\s\S]*?)^```/gm)) {
			assert.doesNotMatch(code, /(?:\/>|<\/[\w.]+>)\s*\.(?:\s*\/\/[^\n]*)?\s*(?:On[A-Z]\w*|Item|Add)\s*\(/,
				`${file} has a GOX example with a detached component property or child`);
		}
		const { html } = render(text);
		assert.equal(count(html, 'class="lang-go"'), goCount, file);
		if (file === "forms.md") {
			const example = text.match(/^```gox tab="GOX"\n([\s\S]*?)^```/m)?.[1];
			assert.ok(example, "Forms must open with an authored GOX example");
			assert.match(html, /aria-selected="true"[^>]*>GOX</);
			assert.equal(html.match(/class="lang-(go|gox)"/)?.[1], "gox");
			assert.match(example, /<form .*onSubmit=\{save\}/);
			assert.match(example, /<errorSummary \/>/);
			assert.match(example, /<input name="name"/);
			assert.match(example, /<input name="email"/);
			assert.match(example, /<select name="plan"/);
			assert.match(example, /<button submit>Save<\/button>/);
			assert.doesNotMatch(example, /form\.New|giode\.|f\.(?:Input|Row|Value|ErrorSummary)\(/);
		}
		assert.equal(count(html, 'aria-label="Example syntax"'), goCount, file);
		total += goCount;
		changed += (text.match(/^```gox tab="GOX"/gm) || []).length - (source.match(/^```gox tab="GOX"/gm) || []).length;
	}
	assert.ok(total > 0);
	assert.ok(changed > 0, "the build generated tagged GOX views");
	t.diagnostic(`${total} Go examples have syntax selectors, including ${changed} generated GOX alternatives`);
});
