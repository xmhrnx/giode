import { missing } from "../widgets.js";

export function renderExamples(view) {
	const page = document.getElementById("examples-page");
	document.title = page.dataset.title;
	view.replaceChildren(page.content.cloneNode(true));
}

// openProject sends links to the old per-app pages (#/examples/<slug>,
// or a slug the app had before it was renamed) to the current project URL.
export function openProject(view, slug) {
	slug = slug.toLowerCase();
	const cards = document.getElementById("examples-page").content.querySelectorAll("[data-slug]");
	const p = [...cards].find(card => card.dataset.slug === slug || card.dataset.aliases.split(" ").includes(slug));
	if (p) {
		location.replace(p.querySelector(".card-link").href);
		return;
	}
	missing(view, "missing-project", slug);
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
