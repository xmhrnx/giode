(() => {
  const root = document.getElementById("giode-root");
  let dispatch, loading;
  const queue = [];
  const bindings = new Map();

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
    if (old.isContentEditable && old === document.activeElement) return;
    for (const attr of [...old.attributes]) if (!next.hasAttribute(attr.name)) old.removeAttribute(attr.name);
    for (const attr of next.attributes) {
      if (old.getAttribute(attr.name) !== attr.value) old.setAttribute(attr.name, attr.value);
    }
    if (old.matches("input[value],textarea") && old.value !== next.value) old.value = next.value;
    if (old.matches('input[type="checkbox"],input[type="radio"]') && old.hasAttribute("data-giode-action")) old.checked = next.checked;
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
    if (!queue.length && !bindings.size) update(html);
    for (const event of bindings.values()) dispatch(...event.args);
    bindings.clear();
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
  const resize = new ResizeObserver(entries => {
    for (const { target } of entries) {
      const parent = target.parentElement;
      if (!parent) continue;
      const vertical = parent.classList.contains("g-vertical");
      const size = vertical ? target.offsetHeight : target.offsetWidth;
      const total = vertical ? parent.clientHeight : parent.clientWidth;
      if (target.lastSize !== undefined && target.lastSize !== size && total) {
        target.dispatchEvent(new CustomEvent("resize", {detail: (size / total) + " " + size}));
      }
      target.lastSize = size;
    }
  });
  const resizeSelector = '[data-giode-events~="resize"]';
  function watch(node, add) {
    if (node.nodeType !== 1) return;
    const handle = el => add ? resize.observe(el) : resize.unobserve(el);
    if (node.matches(resizeSelector)) handle(node);
    node.querySelectorAll(resizeSelector).forEach(handle);
  }
  watch(root, true);
  new MutationObserver(changes => {
    for (const change of changes) {
      for (const node of change.removedNodes) watch(node, false);
      for (const node of change.addedNodes) watch(node, true);
    }
  }).observe(root, {childList:true, subtree:true});

  root.addEventListener("dragover", event => {
    if (event.target.closest('[data-giode-events~="drop"]')) event.preventDefault();
  });
  root.addEventListener("keydown", event => {
    if ((event.key === "Enter" || event.key === " ") && event.target.matches('[role="button"]:not(button)')) {
      event.preventDefault();
      event.target.dispatchEvent(new MouseEvent("click", {bubbles:true}));
    }
  });
  const events = ["click", "input", "change", "submit", "blur", "focus", "keydown", "keyup",
    "dblclick", "contextmenu", "scroll", "toggle", "load", "error", "dragstart", "drop",
    "dragend", "resize", "pointerdown", "pointerup", "pointermove", "animationend"];
  for (const type of events) {
    root.addEventListener(type, event => {
      const element = event.target.closest?.(`[data-giode-events~="${type}"]`);
      if (!element || (!event.bubbles && element !== event.target)) return;
      if (type === "submit" || type === "drop" || type === "contextmenu" ||
          (type === "click" && element.matches("a"))) event.preventDefault();
      if (type === "dragstart") event.dataTransfer?.setData("text/plain", element.innerText);
      let value = event.key ?? element.value ?? "";
      if (type === "input" && element.isContentEditable) value = element.innerHTML;
      if (type === "scroll") value = [element.scrollTop, element.scrollLeft,
        element.scrollHeight - element.clientHeight, element.scrollWidth - element.clientWidth].join(" ");
      if (type === "resize") value = event.detail;
      if (type === "drop") value = event.target.closest("[data-drop-index]")?.dataset.dropIndex ?? "-1";
      if (type.startsWith("pointer")) value = event.offsetX + " " + event.offsetY;
      if (type === "click" && element.hasAttribute("data-g-pages")) {
        const button = event.target.closest("[data-g-page]");
        if (!button) return;
        value = button.dataset.gPage;
      }
      const checked = type === "toggle" ? element.open : element.hasAttribute("data-g-toggle")
        ? element.getAttribute("aria-pressed") !== "true" : !!element.checked;
      const args = [element.dataset.giodeAction, type, String(value), checked];
      const item = {element, args};
      if (!element.dataset.giodeLive?.split(" ").includes(type)) {
        // The browser owns this edit. Sync Go state without repainting the control.
        args.push(true);
        if (dispatch) dispatch(...args);
        else if (loading) queue.push(item);
        else bindings.set(args[0] + type, item);
      } else if (dispatch) send(item);
      else {
        queue.push(item);
        load();
      }
    }, true);
  }
  if (document.currentScript.hasAttribute("data-start")) load();
})();
