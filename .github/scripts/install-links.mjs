// The release site may be built from a tag predating the monorepo. Keep its
// framework examples intact while redirecting installation to the current CLI.
import { readFile, readdir, writeFile } from "node:fs/promises";
import { join } from "node:path";

const root = process.argv[2];
for (const dir of ["docs", "web/src"]) {
	for (const file of await readdir(join(root, dir), { recursive: true })) {
		if (!/\.(md|js)$/.test(file)) continue;
		const path = join(root, dir, file);
		const src = await readFile(path, "utf8");
		const updated = src
			.replaceAll("xmhrnx/giode-cli/main/install.", "xmhrnx/giode/main/cli/install.")
			.replaceAll(/xmhrnx\/giode-cli\/cmd\/giode@(?:latest|main)/g, "xmhrnx/giode/v2/cli/cmd/giode@main")
			.replaceAll("github.com/xmhrnx/giode-cli/issues", "github.com/xmhrnx/giode/issues")
			.replaceAll("github.com/xmhrnx/giode-cli", "github.com/xmhrnx/giode/tree/main/cli");
		if (updated !== src) await writeFile(path, updated);
	}
}
