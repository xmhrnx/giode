import { escapeHtml } from "../markdown.js";
import { detectOS } from "../download.js";
import { observeReveal } from "./examples.js";
import { selectTab } from "../widgets.js";

// The first visit already has the prerendered Giode view.
const initial = document.getElementById("view").cloneNode(true);
export function renderHome(view) {
	document.title = "Giode - native UI for Go";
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
const SESSION = [
	["$ ", "giode new", "cmd"],
	["", "? Which platforms is the app for?", "q"],
	["", "  [x] Windows   [x] macOS   [ ] Linux", "opt"],
	["", "❯ [x] Android   [x] iOS     [ ] Web", "opt"],
	["", "? App name (Notes) ", "q"],
	["", "? App ID (com.example.notes) com.acme.notes", "q"],
	["", "? Version (0.1.0) ", "q"],
	["", "✔ Created notes", "ok"],
	["$ ", "cd notes && giode run android", "cmd"],
	["", "Installing on Pixel 8… launched com.acme.notes", "dim"],
];

function startTerminal(el) {
	if (!el) return;
	const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
	const full = SESSION.map(([p, t, c]) => `<span class="t-${c}">${escapeHtml(p + t)}</span>`).join("\n");
	if (reduce || !("IntersectionObserver" in window)) {
		el.innerHTML = full;
		return;
	}
	let started = false;
	const io = new IntersectionObserver((entries) => {
		if (!entries.some((e) => e.isIntersecting) || started) return;
		started = true;
		io.disconnect();
		let line = 0;
		let ch = 0;
		const done = [];
		const tick = () => {
			if (!el.isConnected) return;
			if (line >= SESSION.length) {
				el.innerHTML = done.join("\n") + '\n<span class="t-cmd">$ </span><span class="cursor"></span>';
				return;
			}
			const [p, t, c] = SESSION[line];
			const typing = c === "cmd";
			if (typing && ch < t.length) {
				ch++;
				el.innerHTML = done.concat(`<span class="t-${c}">${escapeHtml(p + t.slice(0, ch))}</span><span class="cursor"></span>`).join("\n");
				setTimeout(tick, 45 + Math.random() * 40);
				return;
			}
			done.push(`<span class="t-${c}">${escapeHtml(p + t)}</span>`);
			el.innerHTML = done.join("\n");
			line++;
			ch = 0;
			setTimeout(tick, typing ? 380 : 260);
		};
		tick();
	}, { threshold: 0.4 });
	io.observe(el);
}
