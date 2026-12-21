import { PROJECTS } from "../projects.js";
import { escapeHtml } from "../markdown.js";

export function renderExamples(view) {
	document.title = "Examples - Giode";
	view.replaceChildren(document.getElementById("examples-page").content.cloneNode(true));
	observeReveal(view);
}

// openProject sends links to the old per-app pages (#/examples/<slug>,
// or a slug the app had before it was renamed) to the app's website.
export function openProject(view, slug) {
	const p = PROJECTS.find((x) => x.slug === slug || (x.aliases || []).includes(slug));
	if (p) {
		location.replace(p.website);
		return;
	}
	view.innerHTML = `<section class="notfound"><h1>Not found</h1><p>No example called <code>${escapeHtml(slug)}</code>.</p><a class="btn btn-primary" href="#/examples">All examples</a></section>`;
}

// observeReveal fades elements in as they scroll into view.
export function observeReveal(root) {
	const els = root.querySelectorAll(".reveal");
	if (!("IntersectionObserver" in window)) {
		els.forEach((e) => e.classList.add("in"));
		return;
	}
	const io = new IntersectionObserver((entries) => {
		for (const e of entries) {
			if (e.isIntersecting) {
				e.target.classList.add("in");
				io.unobserve(e.target);
			}
		}
	}, { rootMargin: "0px 0px -8% 0px" });
	els.forEach((e) => io.observe(e));
}
