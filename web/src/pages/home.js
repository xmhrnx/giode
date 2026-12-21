import { detectOS } from "../download.js";
import { observeReveal } from "./examples.js";
import { selectTab } from "../widgets.js";

// The first visit already has the prerendered Giode view.
const title = document.title;
const initial = document.getElementById("view").cloneNode(true);
export function renderHome(view) {
	document.title = title;
	if (!view.querySelector(".hero")) view.replaceChildren(...initial.cloneNode(true).childNodes);
	const installTab = detectOS().os === "windows" ? 1 : 0;
	wirePreview(view);
	observeReveal(view);
	startTerminal(view.querySelector(".term-body"));
	selectTab("install", installTab, view.querySelector(".install"));
}

function wirePreview(view) {
	const preview = view.querySelector(".app-preview");
	const count = preview.querySelector(".preview-count");
	let n = 0;
	preview.querySelector(".preview-btn").addEventListener("click", () => {
		n++;
		count.textContent = String(n);
		count.classList.remove("bump");
		void count.offsetWidth;
		count.classList.add("bump");
		preview.querySelector(".preview-hint").textContent = n === 1 ? "That's a Giode button, in HTML" : `${n} clicks`;
	});
	preview.querySelector(".preview-mode").addEventListener("click", () => {
		preview.dataset.mode = preview.dataset.mode === "dark" ? "light" : "dark";
	});
}

// The terminal types out a giode new session when it scrolls into view.
function startTerminal(el) {
	if (!el || matchMedia("(prefers-reduced-motion: reduce)").matches || !("IntersectionObserver" in window)) return;
	const lines = [...el.querySelectorAll("span:not(.cursor)")];
	const cursor = el.querySelector(".cursor");
	el.replaceChildren(cursor);
	const io = new IntersectionObserver(([entry]) => {
		if (!entry.isIntersecting) return;
		io.disconnect();
		let line = 0;
		function advance() {
			if (!el.isConnected || line === lines.length) return;
			const span = lines[line++];
			const text = span.textContent;
			const typing = span.classList.contains("t-cmd");
			el.insertBefore(span, cursor);
			let ch = typing ? 2 : text.length;
			function tick() {
				if (!el.isConnected) return;
				span.textContent = text.slice(0, ch);
				if (ch++ < text.length) return setTimeout(tick, 45 + Math.random() * 40);
				if (line < lines.length) el.insertBefore(document.createTextNode("\n"), cursor);
				setTimeout(advance, typing ? 380 : 260);
			}
			tick();
		}
		advance();
	}, { threshold: 0.4 });
	io.observe(el);
}
