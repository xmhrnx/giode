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
