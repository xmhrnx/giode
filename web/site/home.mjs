import { escapeHtml } from "../markdown.mjs";
import { icon, platformIcon } from "./icons.mjs";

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

function miniTerminal() {
	return `<div class="mini-term"><span class="t-dim">$</span> giode build -release android aab windows-installer dmg<br>
		<span class="t-ok">✔</span> dist/android/Notes.apk<br><span class="t-ok">✔</span> dist/android/Notes.aab<br>
		<span class="t-ok">✔</span> dist/windows/Notes-1.0.0-setup.exe<br><span class="t-ok">✔</span> dist/macos/Notes-1.0.0.dmg</div>`;
}

export function home({ Install, Features, Samples, Projects, Platforms }, code) {
	const terminal = SESSION.map(([prompt, text, style]) =>
		`<span class="t-${style}">${escapeHtml(prompt + text)}\n</span>`).join("");
	return `
	<section class="hero">
		<div class="aurora" aria-hidden="true"><i></i><i></i><i></i></div>
		<div class="grid-bg" aria-hidden="true"></div>
		<div class="container hero-inner">
			<div class="hero-copy">
				<a class="alpha-pill" href="#/docs/faq#is-it-ready-for-production">
					<b>Alpha</b> Giode is in alpha - expect breaking changes <span aria-hidden="true">→</span>
				</a>
				<h1>Native apps<br>in <span class="grad">pure Go</span>,<br>for every screen.</h1>
				<p class="lead">Giode brings the ease of retained-mode UI to <a href="https://gioui.org" target="_blank" rel="noopener">Gio</a>'s immediate-mode speed. Compose elements, style them like CSS, and ship one codebase to desktop, mobile and the web.</p>
				<div class="cta">
					<a class="btn btn-primary btn-lg" href="#/docs/getting-started">Get started ${icon("arrow", 18)}</a>
					<a class="btn btn-ghost btn-lg" href="#/examples">See what's built with it</a>
				</div>
				<div class="install" role="group" aria-label="Install the giode CLI">
					<div class="tab-head">${Install.map((t, i) => `<button class="tab${i === 0 ? " active" : ""}" data-group="install" data-tab="${i}">${t.Label}</button>`).join("")}</div>
					${Install.map((t, i) => `<div class="tab-panel install-line${i === 0 ? " active" : ""}" data-group="install" data-tab="${i}">
						<span class="prompt">$</span><code>${escapeHtml(t.Cmd)}</code>
						<button class="copy-btn" data-copy="${escapeHtml(t.Cmd)}" aria-label="Copy the command">${icon("copy", 16)}<span class="copy-label">Copy</span></button>
					</div>`).join("")}
				</div>
			</div>
			<div class="hero-demo">
				<div class="code-window">
					${code.hero}
				</div>
				<div class="app-preview" data-mode="dark">
					<div class="window-bar"><i></i><i></i><i></i><span>Counter</span>
						<button class="preview-mode" aria-label="Switch the preview's theme">${icon("spark", 14)}</button></div>
					<div class="preview-body">
						<div class="preview-count" aria-live="polite">0</div>
						<button class="preview-btn">Add one</button>
						<div class="preview-hint">It's live - try it</div>
					</div>
				</div>
			</div>
		</div>
	</section>

	<section class="platforms reveal">
		<div class="container">
			<p class="platforms-title">One codebase. Six platforms.</p>
			<div class="platform-row">${Platforms.map(({ ID, Name }) => `<div class="platform">${platformIcon(ID, 28)}<span>${Name}</span></div>`).join("")}</div>
		</div>
	</section>

	<section class="container section">
		<div class="section-head reveal">
			<span class="eyebrow">Why Giode</span>
			<h2>Everything an app needs,<br><span class="grad">nothing it doesn't.</span></h2>
			<p class="lead">Gio gives you a fast, portable canvas. Giode turns it into an app framework without taking the canvas away.</p>
		</div>
		<div class="bento">
			${Features.map((f, i) => `<div class="feature reveal${f.Wide ? " wide" : ""}" style="--i:${i % 3}">
				<div class="feature-icon">${icon(f.Icon)}</div>
				<h3>${f.Title}</h3>
				<p>${f.Text}</p>
				${f.Demo === "props" ? code.props : ""}
				${f.Demo === "terminal" ? miniTerminal() : ""}
			</div>`).join("")}
		</div>
	</section>

	<section class="container section samples">
		<div class="section-head reveal">
			<span class="eyebrow">Write it like you think</span>
			<h2>Plain Go, top to bottom.</h2>
			<p class="lead">Write views in GOX or Go. Both use the same elements, styles and state. <a href="#/docs/recipes">See the recipes →</a></p>
		</div>
		<div class="sample-tabs reveal">
			<div class="sample-nav" role="tablist">${Samples.map((s, i) => `<button class="tab sample-tab${i === 0 ? " active" : ""}" data-group="samples" data-tab="${i}" role="tab">${s.Label}</button>`).join("")}</div>
			${Samples.map((s, i) => `<div class="tab-panel sample${i === 0 ? " active" : ""}" data-group="samples" data-tab="${i}">
				<div class="sample-text"><h3>${s.Title}</h3><p>${s.Text}</p></div>
				<div class="code-window">${code[s.Key]}</div>
			</div>`).join("")}
		</div>
	</section>

	<section class="section cli-section">
		<div class="container cli-inner">
			<div class="reveal">
				<span class="eyebrow">The giode CLI</span>
				<h2>From <code>giode new</code> to the stores.</h2>
				<p class="lead">Pick your platforms from a checklist, answer a few questions, and get a project set up for exactly those. Then run it on your phone with one command, and build signed installers and store bundles with another.</p>
				<ul class="checks">
					<li>Runs on your desktop, a phone, a simulator or the browser</li>
					<li>Installers, MSIX, DMG, deb, rpm, AppImage, Flatpak, APK, AAB, IPA</li>
					<li>Signing, notarization, native libraries and a CI workflow</li>
				</ul>
				<a class="btn btn-ghost" href="#/docs/cli/index">Read about the CLI ${icon("arrow", 16)}</a>
			</div>
			<div class="terminal reveal" aria-label="A giode new session">
				<div class="window-bar"><i></i><i></i><i></i><span>Terminal</span></div>
				<pre class="term-body">${terminal}<span class="cursor"></span></pre>
			</div>
		</div>
	</section>

	<section class="container section">
		<div class="section-head reveal">
			<span class="eyebrow">Showcase</span>
			<h2>Built with Giode.</h2>
			<p class="lead">Open-source apps you can download today - and read the code of.</p>
		</div>
		<div class="showcase">
			${Projects.map((p, i) => `<a class="show-card" href="${escapeHtml(p.URL)}" target="_blank" rel="noopener" style="--accent:${p.Accent}; --i:${i}">
				<img src="examples/${p.Slug}/icon.png" alt="" width="56" height="56" loading="lazy">
				<div><b>${escapeHtml(p.Name)}</b><span>${escapeHtml(p.Tagline)}</span></div>
				<div class="show-plats">${p.Platforms.map((pl) => platformIcon(pl, 14)).join("")}</div>
			</a>`).join("")}
		</div>
		<div class="center"><a class="btn btn-ghost" href="#/examples">All examples ${icon("arrow", 16)}</a></div>
	</section>

	<section class="container section">
		<div class="final-cta reveal">
			<div class="aurora small" aria-hidden="true"><i></i><i></i></div>
			<h2>Build your first Giode app<br>in five minutes.</h2>
			<p>Install the CLI, run <code>giode new</code>, pick your platforms, and you're running.</p>
			<div class="cta">
				<a class="btn btn-primary btn-lg" href="#/docs/getting-started">Get started ${icon("arrow", 18)}</a>
				<a class="btn btn-ghost btn-lg" href="https://github.com/xmhrnx/giode" target="_blank" rel="noopener">Star on GitHub</a>
			</div>
			<p class="alpha-note">Giode is in alpha. Expect breaking changes.</p>
		</div>
	</section>`;
}
