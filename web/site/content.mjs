// Text and metadata shared by the GOX site components.
const INSTALL = [
	{ label: "macOS / Linux", cmd: "curl -fsSL https://raw.githubusercontent.com/xmhrnx/giode/main/cli/install.sh | sh" },
	{ label: "Windows", cmd: "irm https://raw.githubusercontent.com/xmhrnx/giode/main/cli/install.ps1 | iex" },
	{ label: "Go", cmd: "go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main" },
];

const FEATURES = [
	{ icon: "style", title: "Styled like CSS", text: "Padding, gaps, flexbox, borders, radii, shadows, gradients and hover states - 40+ properties on every element, with eight light and dark themes and matching native window colors.", wide: true, demo: "props" },
	{ icon: "gpu", title: "Native and fast", text: "Gio draws widgets directly on the GPU. Add a native WebView only where you need web content." },
	{ icon: "platforms", title: "Every screen", text: "Share views across Windows, macOS, Linux, Android and iOS. Publish HTML and CSS for the web with optional Go islands." },
	{ icon: "components", title: "Components included", text: "Buttons, inputs, menus, dialogs, sheets, tabs, toasts, tree views, virtual and lazy lists, title bars and more - all restylable." },
	{ icon: "state", title: "State that just works", text: "Plain Go variables, keyed per-item state, and observable State values any goroutine can write - the window redraws itself." },
	{ icon: "services", title: "Platform services", text: "Notifications, push, in-app purchases, tray icons, file pickers, sharing, secure storage, auto-update and crash reports." },
	{ icon: "cli", title: "A CLI that ships", text: "Develop with a live element picker, function profiler and frame timeline in giode dev. Build signed installers, mobile packages and PWAs with the same CLI.", wide: true, demo: "terminal" },
	{ icon: "ai", title: "Agent-ready", text: "A built-in MCP server lets AI agents see the UI tree, click, type and take screenshots - for testing and automation." },
	{ icon: "raw", title: "Raw Gio, anytime", text: "Every element is a Gio widget. Drop to paths, ops and gestures for custom drawing, draw video or 3D under the UI, or host Giode in your own window.", wide: true },
];

const SAMPLES = [
	{ key: "style", label: "Elements & styles", title: "Compose, then style", text: "Boxes, rows, stacks and text, arranged with flexbox and styled with properties you already know from CSS. Hover styles are one call away." },
	{ key: "state", label: "State", title: "State from anywhere", text: "A State value can be written from a goroutine - a network response, a timer - and the window redraws on its own. No channels, no locks, no invalidate calls." },
	{ key: "components", label: "Components", title: "Components with batteries", text: "Stateful components keep their own input, focus and animation. Create them once, lay them out every frame, chain their setters." },
	{ key: "responsive", label: "Responsive", title: "One view, every width", text: "Responsive switches layouts by the width a component is given, so the same code serves a phone and a 4K monitor." },
];

const demos = new Map([
	["dialog", {
		name: "Dialog",
		tryIt: "Open the dialog, then dismiss it with Close, Escape or a click outside the panel.",
		docs: "components/dialog",
	}],
	["autocomplete", {
		name: "Autocomplete",
		tryIt: "Type “ber” in the city field and choose a matching suggestion.",
		docs: "components/input#autocomplete",
	}],
	["datagrid", {
		name: "Data grid",
		tryIt: "Click a column heading to sort the stops. Use the checkboxes to select rows.",
		docs: "components/datagrid",
	}],
	["filters", {
		name: "Filters",
		tryIt: "Drag either end of the price range. Pick a star twice to clear the rating.",
		docs: "components/fields",
	}],
	["breakdown", {
		name: "Chart types",
		tryIt: "Switch between a waffle chart, a sunburst and a treemap for the same budget.",
		docs: "components/plots",
	}],
	["themes", {
		name: "Themes",
		tryIt: "Cycle through eight presets and switch between light and dark. Your checklist stays in place.",
		docs: "styles#themes",
	}],
]);

export { INSTALL, FEATURES, SAMPLES, demos };
