// Resolve relative links from the Markdown file, even when a directory's
// README is served at a shorter route such as #/docs/components.
export function docLink(href, file) {
	if (!href) return null;
	if (href.startsWith("#/")) return { href };
	if (/^[a-z]+:/i.test(href)) return { href, external: true };

	const docs = "/xmhrnx/giode/blob/main/docs/";
	const target = new URL(href, "https://github.com" + docs + file + ".md");
	if (!target.pathname.startsWith(docs)) {
		if (!/\.[^/]+$/.test(target.pathname)) {
			target.pathname = target.pathname.replace("/blob/", "/tree/");
		}
		return { href: target.href, external: true };
	}
	const path = target.pathname.slice(docs.length).replace(/\.md$/, "").replace(/\/README$/, "").replace(/\/$/, "");
	return { href: "#/docs/" + (path || "index") + target.hash };
}
