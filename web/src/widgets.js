// selectTab shows tab index of a tab group inside root.
export function selectTab(group, index, root) {
	(root || document).querySelectorAll(`[data-group="${group}"]`).forEach((el) => {
		const active = el.dataset.tab === String(index);
		el.classList.toggle("active", active);
		if (el.getAttribute("role") === "tab") {
			el.setAttribute("aria-selected", String(active));
			el.tabIndex = active ? 0 : -1;
		}
	});
}

// Clone an HTML template without parsing user input as markup.
export function fragment(id) {
	return document.getElementById(id).content.cloneNode(true);
}

export function missing(view, id, path) {
	document.title = document.getElementById(id).dataset.title;
	const content = fragment(id);
	content.querySelector("code").textContent = path;
	view.replaceChildren(content);
}
