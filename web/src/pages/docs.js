import { detectOS } from "../download.js";
import { selectTab, missing, fragment } from "../widgets.js";

// The docs: Markdown from ../docs, with the navigation on the left, the
// page's sections on the right, and previous/next links.

const links = document.getElementById("docs-page").content.querySelectorAll(".side-link");
const pages = Array.from(links, link => ({
	path: link.hash.slice("#/docs/".length),
	label: link.textContent,
	section: link.closest(".side-section").querySelector(".side-title").textContent,
}));
const cache = new Map();

async function fetchDoc(path) {
	if (cache.has(path)) return cache.get(path);
	let text = null;
	for (const c of [`${path}.md`, `${path}/README.md`, `${path}/index.md`]) {
		try {
			const r = await fetch("docs/" + c);
			// Dev servers answer unknown paths with index.html.
			if (r.ok && !(r.headers.get("content-type") || "").includes("text/html")) {
				text = await r.text();
				break;
			}
		} catch (e) {
			// next candidate
		}
	}
	cache.set(path, text);
	return text;
}

export async function hasDoc(path) {
	return pages.some((p) => p.path === path) || (await fetchDoc(path)) !== null;
}

// resolve turns a link in a doc into a site link: other docs become
// #/docs/..., anchors stay on the page, the rest opens in a new tab.
function resolve(href, current) {
	if (!href) return null;
	if (href.startsWith("#/")) return { href };
	if (href.startsWith("#")) return { href: `#/docs/${current}${href}` };
	if (/^[a-z]+:/i.test(href)) return { href, external: true };
	let [path, frag] = href.split("#");
	path = path.replace(/\.md$/, "").replace(/\/README$/, "").replace(/\/$/, "");
	const dir = current.includes("/") ? current.slice(0, current.lastIndexOf("/")) : "";
	const parts = (dir ? dir.split("/") : []);
	for (const seg of path.split("/")) {
		if (seg === "..") parts.pop();
		else if (seg && seg !== ".") parts.push(seg);
	}
	let target = parts.join("/") || "index";
	if (path === "") target = current;
	return { href: `#/docs/${target}${frag ? "#" + frag : ""}` };
}

let searchIndex = null;

async function search(q) {
	if (!searchIndex) {
		searchIndex = Promise.all(pages.map(async (p) => ({ ...p, text: (await fetchDoc(p.path)) || "" })));
	}
	const docs = await searchIndex;
	const terms = q.toLowerCase().split(/\s+/).filter(Boolean);
	const hits = [];
	for (const d of docs) {
		const hay = d.text.toLowerCase();
		let score = 0;
		for (const t of terms) {
			if (d.label.toLowerCase().includes(t)) score += 5;
			else if (hay.includes(t)) score += 1 + Math.min(3, hay.split(t).length - 1) / 3;
			else {
				score = 0;
				break;
			}
		}
		if (score > 0) {
			const at = hay.indexOf(terms[0]);
			const snip = at >= 0 ? d.text.slice(Math.max(0, at - 40), at + 90).replace(/[#`*|>]/g, "").replace(/\s+/g, " ") : "";
			hits.push({ ...d, score, snip });
		}
	}
	return hits.sort((a, b) => b.score - a.score).slice(0, 8);
}

function wireSearch(root) {
	const input = root.querySelector(".doc-search input");
	const results = root.querySelector(".doc-search .results");
	let timer;
	input.addEventListener("input", () => {
		clearTimeout(timer);
		const q = input.value.trim();
		if (!q) {
			results.classList.remove("open");
			return;
		}
		timer = setTimeout(async () => {
			const hits = await search(q);
			if (!input.isConnected || q !== input.value.trim()) return;
			const rows = hits.map(hit => {
				const row = fragment("doc-hit");
				row.querySelector("a").href = "#/docs/" + hit.path;
				row.querySelector("b").textContent = hit.label;
				row.querySelector("small").textContent = hit.section;
				const text = row.querySelector("span");
				if (hit.snip) text.textContent = "…" + hit.snip + "…";
				else text.remove();
				return row;
			});
			if (!rows.length) {
				const empty = fragment("doc-empty");
				empty.querySelector("span").textContent = q;
				rows.push(empty);
			}
			results.replaceChildren(...rows);
			results.classList.add("open");
		}, 120);
	});
	input.addEventListener("keydown", (e) => {
		if (e.key === "Escape") {
			input.value = "";
			results.classList.remove("open");
			input.blur();
		} else if (e.key === "Enter") {
			const first = results.querySelector("a");
			if (first) location.hash = first.getAttribute("href");
		}
	});
	document.addEventListener("click", (e) => {
		if (!e.target.closest(".doc-search")) results.classList.remove("open");
	});
	document.onkeydown = (e) => {
		if (e.key === "/" && !["INPUT", "TEXTAREA"].includes(document.activeElement.tagName) && document.body.dataset.page === "docs") {
			e.preventDefault();
			input.focus();
		}
	};
}

// spy highlights the section being read in the page's table of contents.
let spy;

function wireToc(root) {
	if (spy) spy.disconnect();
	const links = new Map([...root.querySelectorAll(".toc a")].map((a) => [a.dataset.id, a]));
	if (!links.size) return;
	spy = new IntersectionObserver((entries) => {
		for (const e of entries) {
			if (e.isIntersecting) {
				links.forEach((a) => a.classList.remove("active"));
				const a = links.get(e.target.id);
				if (a) a.classList.add("active");
			}
		}
	}, { rootMargin: "-80px 0px -70% 0px" });
	root.querySelectorAll(".prose h2[id], .prose h3[id]").forEach((h) => spy.observe(h));
}

// preferOSTabs shows the tab for the visitor's system first: "Windows",
// "macOS / Linux".
function preferOSTabs(root) {
	const { os } = detectOS();
	const names = { windows: /windows/i, macos: /mac/i, linux: /linux|debian|ubuntu/i }[os];
	if (!names) return;
	root.querySelectorAll(".tabs").forEach((t) => {
		const btn = [...t.querySelectorAll(".tab")].find((b) => names.test(b.textContent));
		if (btn) selectTab(btn.dataset.group, btn.dataset.tab, t);
	});
}

let currentPath;
export async function renderDocs(view, path) {
	path = path.replace(/\/$/, "");
	currentPath = path;
	if (!view.querySelector(".docs-layout")) {
		view.replaceChildren(document.getElementById("docs-page").content.cloneNode(true));
		wireSearch(view);
	}
	view.querySelectorAll(".side-link").forEach(a => a.classList.toggle("active", a.getAttribute("href") === "#/docs/" + path));
	const main = view.querySelector(".docs-main");
	const tocEl = view.querySelector(".docs-toc");
	main.replaceChildren(fragment("doc-loading"));
	const article = document.createElement("template");
	for (const file of [path, path + "/README", path + "/index"]) {
		if (!/^[a-z0-9_-]+(?:\/[a-z0-9_-]+)*$/i.test(file)) break;
		const response = await fetch("docs/" + file + ".html");
		if (!response.ok) continue;
		article.innerHTML = await response.text();
		if (article.content.querySelector(".docs-main[data-title]")) break;
	}
	if (main !== view.querySelector(".docs-main") || currentPath !== path) return;
	const page = article.content.querySelector(".docs-main[data-title]");
	if (!page) {
		missing(main, "missing-doc", path);
		tocEl.replaceChildren();
		return;
	}
	main.replaceChildren(...page.childNodes);
	tocEl.replaceChildren(...article.content.querySelector(".docs-toc").childNodes);
	main.querySelectorAll(".prose a[href]").forEach((a) => {
		const r = resolve(a.getAttribute("href"), path);
		if (!r) return;
		a.setAttribute("href", r.href);
		if (r.external) {
			a.target = "_blank";
			a.rel = "noopener";
		}
	});
	preferOSTabs(main);
	wireToc(view);
	document.title = page.dataset.title;
}
