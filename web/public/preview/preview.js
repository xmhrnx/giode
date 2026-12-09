// Gio listens for keys on its editor textarea. A clicked canvas can have
// window focus without an active editor (for example, while a dialog is open).
document.addEventListener("pointerdown", event => {
	if (event.target instanceof HTMLCanvasElement) {
		event.target.tabIndex = -1;
		event.target.focus({ preventScroll: true });
	}
}, true);
for (const type of ["keydown", "keyup"]) {
	window.addEventListener(type, event => {
		const editor = document.querySelector("#giowindow textarea");
		if (!editor || event.target === editor || event.key === "Tab") return;
		if (!editor.dispatchEvent(new KeyboardEvent(type, event))) event.preventDefault();
	});
}

async function start() {
	const status = document.querySelector("#status");
	try {
		const go = new Go();
		go.argv.push(new URLSearchParams(location.search).get("demo") || "dialog");
		const response = await fetch("./gallery.bin");
		if (!response.ok) throw new Error("Preview download failed");
		const wasm = new Response(response.body.pipeThrough(new DecompressionStream("gzip")), {
			headers: { "Content-Type": "application/wasm" },
		});
		const { instance } = await WebAssembly.instantiateStreaming(wasm, go.importObject);
		status.hidden = true;
		await go.run(instance);
		throw new Error("Preview closed");
	} catch (error) {
		console.error(error);
		status.hidden = false;
		status.textContent = "The preview could not start. Reload this page to try again in a browser with WebGL and WebAssembly.";
		document.querySelector("#giowindow").hidden = true;
	}
}
start();
