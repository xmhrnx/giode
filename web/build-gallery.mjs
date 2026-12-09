import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { gzipSync } from "node:zlib";
import path from "node:path";

const cwd = import.meta.dirname;
const out = path.join(cwd, "public/preview");
const env = { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" };
const goroot = execFileSync("go", ["env", "GOROOT"], { cwd, env, encoding: "utf8" }).trim();

mkdirSync(out, { recursive: true });
// Compress the module to fit the host's per-file limit. A neutral extension
// keeps static servers from treating this as HTTP transport compression.
const temp = mkdtempSync(path.join(tmpdir(), "giode-gallery-"));
try {
	const wasm = path.join(temp, "gallery.wasm");
	execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", wasm, "./gallery"], {
		cwd, env, stdio: "inherit",
	});
	writeFileSync(path.join(out, "gallery.bin"), gzipSync(readFileSync(wasm)));
} finally {
	rmSync(temp, { recursive: true, force: true });
}
copyFileSync(path.join(goroot, "lib", "wasm", "wasm_exec.js"), path.join(out, "wasm_exec.js"));
