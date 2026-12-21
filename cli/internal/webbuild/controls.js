// Small browser-only enhancements. Loaded only when a control asks for one.
(() => {
  const root = document.getElementById("giode-root");
  function select(button, attr) {
    for (const child of button.parentElement.children) {
      if (child.hasAttribute(attr)) child.setAttribute("aria-pressed", child === button);
    }
  }
  function page(button) {
    const nav = button.parentElement;
    const total = Number(nav.dataset.gPages);
    const current = Number(button.dataset.gPage);
    if (current < 1 || current > total) return;
    const content = [];
    function add(i, label) {
      const b = document.createElement("button");
      b.type = "button";
      b.textContent = label;
      b.dataset.gPage = i;
      b.disabled = i < 1 || i > total;
      if (i === current) b.setAttribute("aria-current", "page");
      content.push(b);
    }
    add(current - 1, "Previous");
    const start = total <= 7 ? 2 : Math.max(2, Math.min(total - 3, current - 1));
    const end = total <= 7 ? total - 1 : start + 2;
    add(1, "1");
    if (start > 2) content.push("…");
    for (let i = start; i <= end; i++) add(i, i);
    if (end < total - 1) content.push("…");
    if (total > 1) add(total, total);
    add(current + 1, "Next");
    nav.replaceChildren(...content);
    nav.querySelector("[aria-current]")?.focus();
  }
  root.addEventListener("click", async event => {
    const b = event.target.closest("button");
    if (!b) return;
    const data = b.dataset;
    if ("gTab" in data) {
      select(b, "data-g-tab");
      for (const panel of b.parentElement.nextElementSibling.children) {
        panel.hidden = panel.id !== b.getAttribute("aria-controls");
      }
    }
    if ("gSelect" in data) select(b, "data-g-select");
    if ("gToggle" in data && !b.hasAttribute("data-giode-live")) {
      b.setAttribute("aria-pressed", b.getAttribute("aria-pressed") !== "true");
    }
    if ("gPage" in data && !b.closest("[data-g-pages]")?.hasAttribute("data-giode-live")) page(b);
    if ("gClose" in data) {
      const toast = b.closest("[data-g-toast]");
      if (toast) toast.hidden = true;
      else b.closest("dialog")?.close();
    }
    if ("gSpoiler" in data) {
      const expanded = b.getAttribute("aria-expanded") === "true";
      b.previousElementSibling.style.maxHeight = expanded ? data.gSpoiler + "px" : "none";
      b.setAttribute("aria-expanded", !expanded);
      b.textContent = expanded ? "Show more" : "Show less";
    }
    if ("gCopy" in data) {
      const label = b.textContent;
      try {
        await navigator.clipboard.writeText(data.gCopy);
        b.textContent = data.gCopied || "Copied";
      } catch {
        b.textContent = "Copy failed";
      }
      setTimeout(() => { b.textContent = label; }, 1500);
    }
  });
  root.addEventListener("input", event => {
    const el = event.target;
    const container = el.closest("[data-g-filter]");
    if (container && el.type === "search") {
      const query = el.value.trim().toLocaleLowerCase();
      for (const option of container.querySelectorAll("[data-option]")) {
        option.hidden = !option.dataset.option.toLocaleLowerCase().includes(query);
      }
    }
    if (el.hasAttribute("data-g-zoom")) el.nextElementSibling.style.transform = "scale(" + el.value + ")";
    if (el.hasAttribute("data-g-compare")) el.previousElementSibling.style.clipPath = "inset(0 " + (100 - 100 * el.value) + "% 0 0)";
  });
  root.addEventListener("keydown", event => {
    const panel = event.target.closest('[data-g-trap="true"],dialog[open]');
    if (event.key === "Escape") {
      if (panel) panel.querySelector("[data-g-close]")?.click();
      const popover = event.target.closest(".g-popover");
      if (popover) popover.open = false;
    }
    if (!panel || event.key !== "Tab") return;
    const items = [...panel.querySelectorAll('a[href],button,input,select,textarea,[tabindex="0"]')]
      .filter(el => !el.disabled && el.getClientRects().length);
    if (!items.length) return;
    if (event.shiftKey ? event.target === items[0] : event.target === items.at(-1)) {
      event.preventDefault();
      (event.shiftKey ? items.at(-1) : items[0]).focus();
    }
  });
  root.addEventListener("pointerdown", event => {
    const handle = event.target.closest("[data-g-move]");
    if (!handle) return;
    const panel = handle.parentElement;
    const dx = event.clientX - panel.offsetLeft, dy = event.clientY - panel.offsetTop;
    handle.setPointerCapture(event.pointerId);
    handle.onpointermove = e => {
      panel.style.left = (e.clientX - dx) + "px";
      panel.style.top = (e.clientY - dy) + "px";
    };
    handle.onlostpointercapture = () => { handle.onpointermove = null; };
  });
  const resize = new ResizeObserver(entries => {
    for (const { target, contentRect } of entries) {
      const children = [...target.children];
      const active = children.find(c => !Number(c.dataset.width) || contentRect.width <= Number(c.dataset.width));
      for (const c of children) c.hidden = c !== active;
    }
  });
  const initialized = new WeakSet();
  function init(el) {
    if (initialized.has(el)) return;
    initialized.add(el);
    if (el.hasAttribute("data-g-responsive")) resize.observe(el);
    if (Number(el.dataset.gToast) > 0) setTimeout(() => el.querySelector("[data-g-close]")?.click(), Number(el.dataset.gToast));
  }
  const selector = "[data-g-responsive],[data-g-toast]";
  root.querySelectorAll(selector).forEach(init);
  new MutationObserver(records => {
    for (const record of records) {
      for (const node of record.addedNodes) {
        if (node.matches?.(selector)) init(node);
        node.querySelectorAll?.(selector).forEach(init);
      }
      for (const node of record.removedNodes) {
        if (node.nodeType !== 1) continue;
        resize.unobserve(node);
        node.querySelectorAll("[data-g-responsive]").forEach(el => resize.unobserve(el));
      }
    }
  }).observe(root, {subtree:true, childList:true});
})();
