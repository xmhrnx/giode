(() => {
  const root = document.getElementById("giode-root");
  let dispatch, dragging = false;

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
    const rich = old.hasAttribute("data-g-rich") && old === document.activeElement;
    const editing = composing.has(old) || rich && (old.userEdit || old.renderedHTML === next.innerHTML);
    if (rich) {
      old.renderedHTML = next.innerHTML;
      old.userEdit = false;
    }
    const previousTop = old.dataset.gTop;
    const previousLeft = old.dataset.gLeft;
    // Gio owns the backing store and size of a custom drawing surface.
    if (old.matches("canvas[data-g-raw]") && next.matches("canvas[data-g-raw]")) {
      old.dataset.gRaw = next.dataset.gRaw;
      return;
    }
    const responsive = old.parentElement?.hasAttribute("data-g-responsive");
    for (const attr of [...old.attributes]) {
      if (responsive && attr.name === "hidden") continue;
      if (!next.hasAttribute(attr.name)) old.removeAttribute(attr.name);
    }
    for (const attr of next.attributes) {
      if (responsive && attr.name === "hidden") continue;
      if (old.getAttribute(attr.name) !== attr.value) old.setAttribute(attr.name, attr.value);
    }
    if (next.hasAttribute("data-g-host") || editing) return;
    if (old.matches("input[value],textarea") && old.value !== next.value) old.value = next.value;
    if (old.matches('input[type="checkbox"],input[type="radio"]') && old.hasAttribute("data-giode-action")) old.checked = next.checked;
    const keyed = new Map();
    for (const child of old.children) {
      if (child.dataset.gKey != null) keyed.set(child.dataset.gKey, child);
    }
    let cursor = old.firstChild;
    for (const child of next.childNodes) {
      const key = child.dataset?.gKey;
      const match = key == null ? (cursor?.dataset?.gKey == null && cursor) : keyed.get(key);
      if (!match) {
        old.insertBefore(child.cloneNode(true), cursor);
        continue;
      }
      if (match !== cursor) {
        if (old.moveBefore) old.moveBefore(match, cursor);
        else {
          const focused = document.activeElement;
          const restore = match.contains(focused);
          old.insertBefore(match, cursor);
          if (restore) focused.focus({preventScroll:true});
        }
      }
      keyed.delete(key);
      cursor = match.nextSibling;
      patch(match, child);
    }
    while (cursor) {
      const after = cursor.nextSibling;
      cursor.remove();
      cursor = after;
    }
    if (next.dataset.gTop !== previousTop || next.hasAttribute("data-g-bottom")) position(old);
    if (next.dataset.gLeft !== previousLeft) old.scrollLeft = Number(next.dataset.gLeft || 0);
    if (rich) restoreSelection(old);
    if (old.matches("select")) old.selectedIndex = next.selectedIndex;
  }

  function readSelection(el) {
    const selection = document.getSelection();
    function position(node, index) {
      if (!node || !el.contains(node)) return {block:0,offset:0};
      let block = node;
      while (block !== el && block.parentNode !== el) block = block.parentNode;
      const range = document.createRange();
      range.selectNodeContents(block);
      range.setEnd(node,index);
      return {block:Math.max(0,Array.prototype.indexOf.call(el.childNodes,block)), offset:Array.from(range.toString()).length};
    }
    return {anchor:position(selection.anchorNode,selection.anchorOffset),head:position(selection.focusNode,selection.focusOffset)};
  }
  function restoreSelection(el) {
    const [ab,ao,hb,ho] = el.dataset.gRich.split(" ").map(Number);
    function position(block,offset) {
      const container = el.childNodes[block] || el;
      const walker = document.createTreeWalker(container,NodeFilter.SHOW_TEXT);
      while (walker.nextNode()) {
        const chars = Array.from(walker.currentNode.data);
        if (offset <= chars.length) return [walker.currentNode,chars.slice(0,offset).join("").length];
        offset -= chars.length;
      }
      return [container,container.childNodes.length];
    }
    document.getSelection().setBaseAndExtent(...position(ab,ao),...position(hb,ho));
  }
  document.addEventListener("selectionchange", () => {
    const el = document.activeElement;
    if (!dispatch || !el || composing.has(el) || !el.matches('[data-giode-events~="select"]')) return;
    if (el.hasAttribute("data-g-rich")) {
      dispatch(el.dataset.giodeAction,"select",JSON.stringify(readSelection(el)),false,true);
    } else if (el.selectionStart != null) {
      // DOM positions count UTF-16 code units. Giode counts runes.
      const start = Array.from(el.value.slice(0, el.selectionStart)).length;
      const end = start + Array.from(el.value.slice(el.selectionStart, el.selectionEnd)).length;
      const range = el.selectionDirection === "backward" ? [end, start] : [start, end];
      dispatch(el.dataset.giodeAction, "select", JSON.stringify(range), false, true);
    }
  });
  const composing = new WeakSet();
  root.addEventListener("compositionstart", e => composing.add(e.target), true);
  root.addEventListener("compositionend", e => {
    composing.delete(e.target);
    if (e.target.hasAttribute("data-g-keyboard")) e.target.dispatchEvent(new CustomEvent("input", {detail:e.data, bubbles:true}));
    else e.target.dispatchEvent(new Event("input", {bubbles:true}));
  }, true);

  function position(el) {
    el.scrollTop = el.hasAttribute("data-g-bottom") ? el.scrollHeight : Number(el.dataset.gTop || 0);
  }
  const measuring = new Set();
  function schedule(el) {
    if (!el || measuring.has(el)) return;
    measuring.add(el);
    requestAnimationFrame(() => {
      measuring.delete(el);
      if (!dispatch || !el.isConnected || !el.clientHeight) return;
      const metrics = [Math.round(el.scrollTop), el.clientWidth, el.clientHeight, el.scrollHeight - el.clientHeight];
      for (const row of el.querySelectorAll(":scope > [data-g-measure]")) metrics.push(row.dataset.gMeasure, row.offsetHeight);
      const value = metrics.join(" ");
      if (value === el.lastMetrics) return;
      el.lastMetrics = value;
      dispatch(el.dataset.giodeAction, "scroll", value, false, false);
    });
  }
  const windowSize = new ResizeObserver(entries => {
    for (const {target} of entries) schedule(target.closest("[data-g-window]"));
  });

  function update(html) {
    if (html == null) return;
    const next = root.cloneNode(false);
    const template = document.createElement("template");
    template.innerHTML = html;
    next.append(template.content);
    const before = new Map();
    if (!matchMedia("(prefers-reduced-motion: reduce)").matches) {
      for (const el of root.querySelectorAll("[data-g-shared]")) {
        before.set(el.dataset.gShared, el.getBoundingClientRect());
      }
    }
    patch(root, next);
    if (before.size) for (const el of root.querySelectorAll("[data-g-shared]")) {
      const rect = before.get(el.dataset.gShared);
      if (!rect) continue;
      const now = el.getBoundingClientRect();
      if (!now.width || !now.height || (rect.x === now.x && rect.y === now.y && rect.width === now.width && rect.height === now.height)) continue;
      el.giodeMotion?.cancel();
      el.giodeMotion = el.animate([
        {transformOrigin:"0 0",transform:"translate("+(rect.x-now.x)+"px,"+(rect.y-now.y)+"px) scale("+(rect.width/now.width)+","+(rect.height/now.height)+")"},
        {transformOrigin:"0 0",transform:"none"}
      ], {duration:Number(el.dataset.gDuration)||240,easing:"ease-in-out"});
    }
    for (const el of root.querySelectorAll("[data-g-window]")) schedule(el);
  }

  // A long press yields to a scroll or pinch. The innermost zoomable
  // owns a pinch, while one-finger scrolling stays native.
  const touches = new Map();
  let hold, suppress;
  function cancelHold() { clearTimeout(hold); }
  function pair(el) {
    const points = [...touches.values()].filter(p => p.zoom === el);
    if (points.length !== 2) return;
    const dx = points[1].x-points[0].x, dy = points[1].y-points[0].y;
    return {angle:Math.atan2(dy,dx), distance:Math.hypot(dx,dy)};
  }
  root.addEventListener("pointerdown", e => {
    cancelHold();
    suppress = null;
    const zoom = e.target.closest("[data-g-pinch]");
    const held = e.target.closest("[data-g-hold]");
    if (!zoom && !held) return;
    touches.set(e.pointerId,{x:e.clientX,y:e.clientY,startX:e.clientX,startY:e.clientY,zoom});
    if (held && touches.size === 1 && e.button === 0) hold = setTimeout(() => {
      if (held.isConnected && dispatch) {
        suppress = held;
        dispatch(held.dataset.giodeAction,"longpress","",false,false);
      }
    },500);
  },true);
  root.addEventListener("pointermove", e => {
    const p = touches.get(e.pointerId);
    if (!p) return;
    if (Math.hypot(e.clientX-p.startX,e.clientY-p.startY)>8) cancelHold();
    const before = p.zoom && pair(p.zoom);
    p.x=e.clientX; p.y=e.clientY;
    if (!before || !before.distance || !dispatch) return;
    const after = pair(p.zoom);
    const delta = after.angle-before.angle;
    const value = (after.distance/before.distance)+" "+Math.atan2(Math.sin(delta),Math.cos(delta));
    dispatch(p.zoom.dataset.giodeAction,"pinch",value,false,false);
  },true);
  for (const type of ["pointerup","pointercancel"]) window.addEventListener(type,e=>{
    touches.delete(e.pointerId);
    cancelHold();
  },true);
  root.addEventListener("click",e=>{
    if (suppress?.contains(e.target)) {e.preventDefault();e.stopImmediatePropagation();suppress=null;}
  },true);

  let pending = false;
  globalThis.giodeInvalidate = () => {
    if (!dispatch || pending) return;
    pending = true;
    requestAnimationFrame(() => {
      pending = false;
      if (dispatch) update(dispatch());
    });
  };
  globalThis.giodeReady = (callback, html, head, raw) => {
    if (head) document.head.insertAdjacentHTML("beforeend", head);
    dispatch = callback;
    if (raw) {
      for (const type of ["pointerdown", "pointerup", "pointermove", "pointercancel", "pointerleave"]) {
        root.addEventListener(type, event => {
          const canvas = event.target;
          if (!dispatch || !canvas.matches("canvas[data-g-raw]")) return;
          if (type === "pointerdown") canvas.setPointerCapture(event.pointerId);
          raw(event);
        }, true);
      }
    }
    update(html);
    requestAnimationFrame(() => performance.mark("giode:first-frame"));
    // Fragment navigation ran before the app mounted. Revisit an actual
    // target so deep links scroll into view and CSS :target takes effect.
    if (location.hash && document.getElementById(location.hash.slice(1))) location.replace(location.href);
    return update;
  };

  async function start() {
    const response = await fetch("./giode.wasm.bin");
    if (!response.ok) throw new Error("Could not load Giode WebAssembly");
    const go = new Go();
    const bytes = response.body.pipeThrough(new DecompressionStream("gzip"));
    const module = new Response(bytes, {headers: {"Content-Type":"application/wasm"}});
    const { instance } = await WebAssembly.instantiateStreaming(module, go.importObject);
    go.exit = code => {
      if (code) failure(new Error("Giode exited with status " + code));
    };
    performance.mark("giode:instantiated");
    await go.run(instance);
  }

  function failure(error) {
    dispatch = undefined;
    console.error(error);
    root.textContent = "Could not run this app. Check the browser console for details.";
    root.dispatchEvent(new CustomEvent("giode-error", {detail: error}));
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
    const selector = "[data-g-window],[data-g-measure],[data-g-top]";
    function observe(el) {
      if (!add) { windowSize.unobserve(el); return; }
      if (el.hasAttribute("data-g-top")) {
        position(el);
        el.scrollLeft = Number(el.dataset.gLeft || 0);
      }
      if (el.matches("[data-g-window],[data-g-measure]")) windowSize.observe(el);
    }
    if (node.matches(selector)) observe(node);
    node.querySelectorAll(selector).forEach(observe);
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
    if (event.isComposing || composing.has(event.target)) return;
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
      if (!dispatch || !element || (!event.bubbles && element !== event.target)) return;
      if (type === "scroll" && element.hasAttribute("data-g-window")) return schedule(element);
      if (event.isComposing || composing.has(element)) return;
      if (type === "click" && element.matches("a") && (event.metaKey || event.ctrlKey || event.shiftKey)) return;
      if (type === "submit" || type === "drop" || type === "contextmenu" ||
          (type === "click" && element.matches("a"))) event.preventDefault();
      if (type === "dragstart") {
        dragging = true;
        event.dataTransfer?.setData("text/plain", element.innerText);
      }
      if (type === "drop" && dragging) event.giodeInternal = true;
      if (type === "dragend") dragging = false;
      let value = event.key ?? element.value ?? "";
      if (type === "input" && element.isContentEditable) {
        value = element.innerHTML;
        if (element.hasAttribute("data-g-rich")) {
          element.userEdit = true;
          value = JSON.stringify({html:value,selection:readSelection(element)});
        }
      }
      if (element.hasAttribute("data-g-keyboard")) {
        if (type === "input") value = event.detail || "";
        if (type === "keydown") value = JSON.stringify([event.key,event.ctrlKey,event.shiftKey,event.altKey,event.metaKey]);
      }
      if (type === "keydown" && element.hasAttribute("data-g-submit-input")) {
        if (event.key !== "Enter") return;
        if (element.dataset.gSubmitInput === "2" && (event.shiftKey || matchMedia("(pointer: coarse)").matches)) return;
        event.preventDefault();
      }
      if (type === "keydown" && element.hasAttribute("data-g-rich")) {
        if (event.key !== "Enter" || event.shiftKey || element.dataset.gSubmit === "2" && !event.ctrlKey && !event.metaKey) return;
        event.preventDefault();
      }
      if (type === "scroll") value = [element.scrollTop, element.scrollLeft,
        element.scrollHeight - element.clientHeight, element.scrollWidth - element.clientWidth].join(" ");
      if (type === "resize") value = event.detail;
      if (type === "dragend") value = event.dataTransfer?.dropEffect || "none";
      if (type === "drop") value = event.target.closest("[data-drop-index]")?.dataset.dropIndex ?? "-1";
      if (type.startsWith("pointer")) value = event.offsetX + " " + event.offsetY;
      if (type === "click" && element.hasAttribute("data-g-pages")) {
        const button = event.target.closest("[data-g-page]");
        if (!button) return;
        value = button.dataset.gPage;
      }
      const checked = type === "toggle" ? element.open : element.hasAttribute("data-g-toggle")
        ? element.getAttribute("aria-pressed") !== "true" : !!element.checked;
      // Passive edits still synchronize the Go value, without redrawing
      // the whole view for each keystroke in a browser-managed input.
      const passive = !element.dataset.giodeLive?.split(" ").includes(type);
      update(dispatch(element.dataset.giodeAction, type, String(value), checked, passive, event.dataTransfer));
    }, true);
  }
  window.addEventListener("resize", globalThis.giodeInvalidate);
  window.addEventListener("hashchange", globalThis.giodeInvalidate);
  window.addEventListener("popstate", globalThis.giodeInvalidate);
  start().catch(failure);
})();
