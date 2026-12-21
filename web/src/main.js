import { renderHome } from "./pages/home.js";
import { renderDocs, hasDoc } from "./pages/docs.js";
import { renderExamples, openProject } from "./pages/examples.js";
import { renderGallery } from "./pages/gallery.js";
import { selectTab, missing } from "./widgets.js";

// The site is one page routed by the URL hash, so it works from any
// static host (GitHub Pages) and every page has a shareable link:
//
//	#/                      home
//	#/docs/<page>[#section] a docs page (Markdown under ../docs)
//	#/gallery/<component>   live component and source
//	#/examples              apps built with Giode
//	#/examples/<slug>       redirects to that app's own website

try {
	const theme = localStorage.getItem("theme");
	if (theme) document.documentElement.dataset.theme = theme;
} catch {}
document.documentElement.classList.add("js");
const view = document.getElementById("view");
document.querySelector(".skip").addEventListener("click", (event) => {
	event.preventDefault();
	view.focus();
	view.scrollIntoView();
});

// parseHash splits "#/docs/window#drawing" into the route and the
// section to scroll to.
function parseHash() {
	const raw = decodeURIComponent(location.hash.replace(/^#\/?/, ""));
	const [path, section] = raw.split("#");
	return { parts: path.replace(/^\/+|\/+$/g, "").split("/").filter(Boolean), section: section || "" };
}

let lastPath = null;

async function route() {
	const { parts, section } = parseHash();
	const path = parts.join("/");
	const samePage = path === lastPath;
	lastPath = path;
	setActiveNav(parts[0] === "docs" ? (parts[1] === "recipes" ? "recipes" : parts[1] === "cli" ? "cli" : "docs") : parts[0] || "");
	closeNav();

	if (samePage && section) {
		scrollToSection(section);
		return;
	}
	document.body.dataset.page = parts[0] || "home";
	if (parts.length === 0) {
		renderHome(view);
	} else if (parts[0] === "docs") {
		await renderDocs(view, parts.slice(1).join("/") || "index");
	} else if (parts[0] === "gallery") {
		renderGallery(view, parts[1]);
	} else if (parts[0] === "examples") {
		if (parts[1]) {
			openProject(view, parts[1]);
			return;
		}
		else renderExamples(view);
	} else if (await hasDoc(path)) {
		// Links from before the redesign: #/styles, #/components/menu.
		location.replace("#/docs/" + path + (section ? "#" + section : ""));
		return;
	} else {
		missing(view, "missing-route", path);
	}
	if (section) {
		requestAnimationFrame(() => scrollToSection(section));
	} else {
		window.scrollTo(0, 0);
	}
	view.focus({ preventScroll: true });
}

function scrollToSection(id) {
	const el = document.getElementById(id);
	if (el) el.scrollIntoView({ behavior: "smooth", block: "start" });
}

function setActiveNav(name) {
	document.querySelectorAll(".topnav a").forEach((a) => {
		a.classList.toggle("active", a.dataset.nav === name);
	});
}

// --- Theme -------------------------------------------------------------------

const themeBtn = document.getElementById("theme-btn");
function currentTheme() {
	return document.documentElement.dataset.theme ||
		(matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark");
}

function paintThemeButton() {
	themeBtn.querySelector(".theme-sun").hidden = currentTheme() !== "dark";
	themeBtn.querySelector(".theme-moon").hidden = currentTheme() === "dark";
}

themeBtn.addEventListener("click", () => {
	const next = currentTheme() === "dark" ? "light" : "dark";
	document.documentElement.dataset.theme = next;
	try {
		localStorage.setItem("theme", next);
	} catch (e) {
		// not remembered
	}
	paintThemeButton();
});
paintThemeButton();

// --- Mobile navigation ---------------------------------------------------------

const navBtn = document.getElementById("nav-btn");

function closeNav() {
	document.body.classList.remove("nav-open");
	navBtn.setAttribute("aria-expanded", "false");
}

navBtn.addEventListener("click", () => {
	const open = document.body.classList.toggle("nav-open");
	navBtn.setAttribute("aria-expanded", String(open));
});

// --- Shared widgets (event delegation) ---------------------------------------

document.addEventListener("click", (e) => {
	const copy = e.target.closest("[data-copy], .copy");
	if (copy) {
		const text = copy.dataset.copy ?? copy.closest(".codeblock").querySelector("pre code").textContent;
		navigator.clipboard.writeText(text).then(() => {
			copy.classList.add("copied");
			const label = copy.querySelector(".copy-label") || copy;
			const old = label.textContent;
			label.textContent = "Copied";
			setTimeout(() => {
				label.textContent = old;
				copy.classList.remove("copied");
			}, 1400);
		});
		return;
	}
	const tab = e.target.closest(".tab[data-group]");
	if (tab) {
		selectTab(tab.dataset.group, tab.dataset.tab, tab.closest(".tabs, .install"));
	}
});

document.addEventListener("keydown", (event) => {
	const tab = event.target.closest('[role="tab"]');
	if (!tab) return;
	const list = [...tab.closest('[role="tablist"]').querySelectorAll('[role="tab"]')];
	const i = list.indexOf(tab);
	const indices = { Home: 0, End: list.length - 1, ArrowLeft: (i + list.length - 1) % list.length, ArrowRight: (i + 1) % list.length };
	if (!Object.hasOwn(indices, event.key)) return;
	event.preventDefault();
	const next = list[indices[event.key]];
	selectTab(next.dataset.group, next.dataset.tab, next.closest(".tabs"));
	next.focus();
});

window.addEventListener("hashchange", route);
route();
