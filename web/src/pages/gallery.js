export function renderGallery(view, slug = "dialog") {
	const page = document.getElementById("gallery-" + slug);
	if (!(page instanceof HTMLTemplateElement)) {
		location.replace("#/gallery/dialog");
		return;
	}
	document.title = page.dataset.title;
	view.replaceChildren(page.content.cloneNode(true));
}
