import { render } from "../markdown.js";
import dialogGo from "../../gallery/dialog.go?raw";
import dialogGox from "../../gallery/_gox/dialog.gox?raw";
import autocompleteGo from "../../gallery/autocomplete.go?raw";
import autocompleteGox from "../../gallery/_gox/autocomplete.gox?raw";
import datagridGo from "../../gallery/datagrid.go?raw";
import datagridGox from "../../gallery/_gox/datagrid.gox?raw";
import themesGo from "../../gallery/themes.go?raw";
import themesGox from "../../gallery/_gox/themes.gox?raw";
import filtersGo from "../../gallery/filters.go?raw";
import filtersGox from "../../gallery/_gox/filters.gox?raw";
import breakdownGo from "../../gallery/breakdown.go?raw";
import breakdownGox from "../../gallery/_gox/breakdown.gox?raw";

const demos = new Map([
	["dialog", {
		name: "Dialog",
		tryIt: "Open the dialog, then dismiss it with Close, Escape or a click outside the panel.",
		docs: "components/dialog",
		go: dialogGo, gox: dialogGox,
	}],
	["autocomplete", {
		name: "Autocomplete",
		tryIt: "Type “ber” in the city field and choose a matching suggestion.",
		docs: "components/input#autocomplete",
		go: autocompleteGo, gox: autocompleteGox,
	}],
	["datagrid", {
		name: "Data grid",
		tryIt: "Click a column heading to sort the stops. Use the checkboxes to select rows.",
		docs: "components/datagrid",
		go: datagridGo, gox: datagridGox,
	}],
	["filters", {
		name: "Filters",
		tryIt: "Drag either end of the price range. Pick a star twice to clear the rating.",
		docs: "components/fields",
		go: filtersGo, gox: filtersGox,
	}],
	["breakdown", {
		name: "Chart types",
		tryIt: "Switch between a waffle chart, a sunburst and a treemap for the same budget.",
		docs: "components/plots",
		go: breakdownGo, gox: breakdownGox,
	}],
	["themes", {
		name: "Themes",
		tryIt: "Cycle through eight presets and switch between light and dark. Your checklist stays in place.",
		docs: "styles#themes",
		go: themesGo, gox: themesGox,
	}],
]);

export function renderGallery(view, slug = "dialog") {
	const demo = demos.get(slug);
	if (!demo) {
		location.replace("#/gallery/dialog");
		return;
	}
	document.title = `${demo.name} · Component gallery - Giode`;
	const links = Array.from(demos, ([id, item]) =>
		`<a href="#/gallery/${id}" ${id === slug ? 'aria-current="page"' : ""}>${item.name}</a>`).join("");
	const source = render([
		'```gox tab="GOX"', demo.gox.trimEnd(), '```',
		'```go tab="Go"', demo.go.trimEnd(), '```',
	].join("\n")).html;
	view.innerHTML = `<section class="container gallery">
		<h1>Component gallery</h1>
		<nav class="gallery-nav" aria-label="Components">${links}</nav>
		<div class="gallery-details"><h2>${demo.name}</h2>
			<a href="#/docs/${demo.docs}">API reference</a></div>
		<p>${demo.tryIt}</p>
		<iframe class="gallery-preview" src="./preview/index.html?demo=${slug}" title="Interactive ${demo.name} preview"></iframe>
		<h2>Source</h2>
		<p>Add the file to your main package and pass <code>${slug}View()</code> to <code>app.Run</code>.</p>
		${source}
	</section>`;
}
