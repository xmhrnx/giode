async function waitFor(check, label) {
  for (let i = 0; i < 600; i++) {
    if (check()) return;
    await new Promise(resolve => requestAnimationFrame(resolve));
  }
  throw new Error("Timed out waiting for " + label + ": " + document.body.innerText);
}

async function checkApp() {
  const lists = () => [...document.querySelectorAll("[data-g-window]")];
  await waitFor(() => lists().length === 4, "mount");
  const [list,grid,lazy,table] = lists();
  const row = el => el.querySelector('[role="listitem"]');
  await waitFor(() => row(grid).offsetWidth >= 100 && row(grid).offsetWidth <= 130, "grid sizing");
  for (const el of [list,grid,lazy]) {
    if (el.querySelectorAll('[role="listitem"]').length > 100) throw Error("unbounded list");
    el.scrollTop = 30000;
    await waitFor(() => Number(row(el).getAttribute("aria-posinset")) > 200, "scroll");
  }
  await waitFor(() => list.textContent.includes("row 1000"), "visible range");
  table.scrollTop = 32000;
  await waitFor(() => table.textContent.includes("record 1000"), "data grid");
  if (table.querySelectorAll("tr").length > 30) throw Error("unbounded table");
  const input = document.querySelector("input");
  input.focus();
  input.dispatchEvent(new CompositionEvent("compositionstart", {bubbles:true}));
  input.value = "draft";
  input.dispatchEvent(new InputEvent("input", {bubbles:true, isComposing:true}));
  await new Promise(resolve => requestAnimationFrame(resolve));
  if (document.body.innerText.includes("committed draft")) throw Error("premature IME commit");
  input.value = "🌍日本語";
  input.dispatchEvent(new CompositionEvent("compositionend", {bubbles:true, data:input.value}));
  await waitFor(() => document.body.innerText.includes("committed 🌍日本語"), "IME commit");
  input.setSelectionRange(2,4);
  document.dispatchEvent(new Event("selectionchange"));
  document.querySelector("button").click();
  await waitFor(() => document.querySelector("[data-g-key]").dataset.gKey === "b", "reorder");
  if (input !== document.activeElement || input.selectionStart !== 2) throw Error("lost focus");
  await waitFor(() => document.body.innerText.includes("selection 1-3"), "rune selection");
  const composer = document.querySelector("textarea");
  composer.focus();
  composer.value = "reply";
  composer.dispatchEvent(new Event("input", {bubbles:true}));
  const enter = shiftKey => composer.dispatchEvent(new KeyboardEvent("keydown", {
    key:"Enter", bubbles:true, cancelable:true, shiftKey
  }));
  if (!enter(true)) throw Error("Shift+Enter suppressed a newline");
  if (!matchMedia("(pointer: coarse)").matches) {
    if (enter(false)) throw Error("Enter did not submit");
    await waitFor(() => document.body.innerText.includes("sent reply"), "submit");
  }
  document.querySelector("a").click();
  await waitFor(() => location.hash === "#/team/test" && document.body.innerText.includes("Team test"), "link");
  history.back();
  await waitFor(() => document.body.innerText.includes("Home"), "history");
}
const status = await checkApp().then(() => "ok", error => error.message);
await fetch("/result?status=" + encodeURIComponent(status), {method:"POST"});
