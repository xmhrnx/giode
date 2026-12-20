import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

// Walk complete fences, including other languages, so sample text in a shell
// block cannot accidentally become a Go example. Only unpaired Go is generated.
function visitGoFences(markdown, visit) {
	return markdown.replace(/^([ \t]*)```([^\r\n]*)\r?\n([\s\S]*?)^\1```[ \t]*\r?(?=\n|$)/gm,
		(fence, indent, info, body) => {
			if (!/^go(?:\s|$)/.test(info) || /\btab="/.test(info)) return fence;
			const code = body.replace(/\r?\n$/, "").replace(/\r\n/g, "\n");
			return visit(code, info.slice(2), indent, fence);
		});
}

export function buildDocs(docsDir) {
	const files = new Map();
	const inputs = new Set();
	function readDir(relative) {
		for (const entry of fs.readdirSync(path.join(docsDir, relative), { withFileTypes: true })) {
			const file = path.posix.join(relative, entry.name);
			if (entry.isDirectory()) readDir(file);
			else if (entry.name.endsWith(".md")) {
				const source = fs.readFileSync(path.join(docsDir, file), "utf8");
				files.set(file, source);
				visitGoFences(source, (code, _info, _indent, fence) => {
					inputs.add(code);
					return fence;
				});
			}
		}
	}
	readDir("");
	const variants = JSON.parse(execFileSync("go", ["run", "./cli/internal/cmd/docvariants"], {
		cwd: path.resolve(import.meta.dirname, ".."),
		input: JSON.stringify([...inputs]),
		encoding: "utf8",
		maxBuffer: 16 * 1024 * 1024,
	}));
	for (const [file, source] of files) {
		files.set(file, visitGoFences(source, (code, meta, indent, fence) => {
			if (!Object.hasOwn(variants, code)) return fence; // Ordinary Go also works in a .gox file.
			const marker = indent + "```";
			return [marker + 'gox tab="GOX"' + meta, variants[code], marker,
				marker + 'go tab="Go"' + meta, code, marker].join("\n");
		}));
	}
	return files;
}
