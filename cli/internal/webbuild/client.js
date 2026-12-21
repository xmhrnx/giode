(() => {
  const root = document.getElementById("giode-root");
  let dispatch, loading;
  const queue = [];

  // Patch text and attributes in place so an input keeps its selection,
  // native focus, composition state and browser-managed undo history.
  function patch(old, next) {
    if (old.nodeName !== next.nodeName) {
      old.replaceWith(next.cloneNode(true));
      return;
    }
    if (old.nodeType !== Node.ELEMENT_NODE) {
      if (old.nodeValue !== next.nodeValue) old.nodeValue = next.nodeValue;
      return;
    }
    for (const attr of [...old.attributes]) if (!next.hasAttribute(attr.name)) old.removeAttribute(attr.name);
    for (const attr of next.attributes) {
      if (old.getAttribute(attr.name) !== attr.value) old.setAttribute(attr.name, attr.value);
    }
    if (old.matches("input[value],textarea") && old.value !== next.value) old.value = next.value;
    if (old.matches('input[type="checkbox"]')) old.checked = next.checked;
    for (let i = 0; i < next.childNodes.length; i++) {
      if (i >= old.childNodes.length) old.append(next.childNodes[i].cloneNode(true));
      else patch(old.childNodes[i], next.childNodes[i]);
    }
    while (old.childNodes.length > next.childNodes.length) old.lastChild.remove();
    if (old.matches("select")) old.selectedIndex = next.selectedIndex;
  }

  function update(html, target) {
    if (html == null) return;
    const next = root.cloneNode(false);
    const template = document.createElement("template");
    template.innerHTML = html;
    next.append(template.content);
    const island = target?.closest("[data-island][id]");
    if (island) {
      const region = next.querySelector("#" + CSS.escape(island.id));
      if (region) return patch(island, region);
    }
    patch(root, next);
  }

  function send({element, args}) { update(dispatch(...args), element); }
  let pending = false;
  globalThis.giodeInvalidate = () => {
    if (!dispatch || pending) return;
    pending = true;
    requestAnimationFrame(() => {
      pending = false;
      update(dispatch());
    });
  };
  globalThis.giodeReady = (callback, html) => {
    dispatch = callback;
    if (!queue.length) update(html);
    for (const event of queue.splice(0)) send(event);
  };

  async function start() {
    const script = document.createElement("script");
    script.src = "./wasm_exec.js";
    const ready = new Promise((resolve, reject) => {
      script.onload = resolve;
      script.onerror = reject;
    });
    document.head.append(script);
    const [response] = await Promise.all([fetch("./giode.wasm.bin"), ready]);
    if (!response.ok) throw new Error("Could not load Giode WebAssembly");
    const go = new Go();
    const bytes = response.body.pipeThrough(new DecompressionStream("gzip"));
    const module = new Response(bytes, {headers: {"Content-Type":"application/wasm"}});
    const { instance } = await WebAssembly.instantiateStreaming(module, go.importObject);
    await go.run(instance);
  }
  function load() {
    loading ??= start().catch(error => {
      loading = undefined;
      queue.length = 0;
      console.error(error);
      root.dispatchEvent(new CustomEvent("giode-error", {detail: error}));
    });
  }
  for (const type of ["click", "input", "change", "submit", "blur", "focus", "keydown"]) {
    root.addEventListener(type, event => {
      const element = event.target.closest(`[data-giode-events~="${type}"]`);
      if (!element) return;
      if (type === "submit" || (type === "click" && element.matches("a"))) event.preventDefault();
      const args = [element.dataset.giodeAction, type, event.key ?? element.value ?? "", !!element.checked];
      if (dispatch) send({element, args});
      else {
        queue.push({element, args});
        load();
      }
    }, true);
  }
  if (!document.currentScript.hasAttribute("data-start") && "IntersectionObserver" in window) {
    const observer = new IntersectionObserver(entries => {
      if (entries.some(entry => entry.isIntersecting)) {
        observer.disconnect();
        load();
      }
    });
    root.querySelectorAll("[data-giode-action]").forEach(el => observer.observe(el));
  } else load();
})();
