import { execFileSync } from "node:child_process";
import path from "node:path";

// One HTML build serves all previews. The iframe fragment selects an island.
const cwd = path.resolve(import.meta.dirname, "..");
const out = path.resolve(import.meta.dirname, "public/preview");
execFileSync("go", ["run", "./cli/cmd/giode", "build", "web", "-C", "web/gallery", "-o", out],
	{ cwd, stdio: "inherit" });
