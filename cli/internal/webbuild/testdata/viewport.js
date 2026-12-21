async function waitFor(check, label) {
  for (let i = 0; i < 600; i++) {
    if (check()) return;
    await new Promise(resolve => requestAnimationFrame(resolve));
  }
  throw new Error("Timed out waiting for " + label + ": " + document.body.innerText);
}

async function checkApp() {
  const lists = () => [...document.querySelectorAll("[data-g-window]")];
  await waitFor(() => lists().length === 3, "mount");
  const [list,grid,lazy] = lists();
  const row = el => el.querySelector('[role="listitem"]');
  await waitFor(() => row(grid).offsetWidth >= 100 && row(grid).offsetWidth <= 130, "grid sizing");
  for (const el of lists()) {
    if (el.querySelectorAll('[role="listitem"]').length > 100) throw Error("unbounded list");
    el.scrollTop = 30000;
    await waitFor(() => Number(row(el).getAttribute("aria-posinset")) > 200, "scroll");
  }
  await waitFor(() => list.textContent.includes("row 1000"), "visible range");
  const input = document.querySelector("input");
  input.focus();
  input.value = "selection";
  input.dispatchEvent(new Event("input",{bubbles:true}));
  input.setSelectionRange(1,3);
  document.querySelector("button").click();
  await waitFor(() => document.querySelector("[data-g-key]").dataset.gKey === "b", "reorder");
  if (input !== document.activeElement || input.selectionStart !== 1) throw Error("lost focus");
  document.querySelector("a").click();
  await waitFor(() => location.hash === "#/team/test" && document.body.innerText.includes("Team test"), "link");
  history.back();
  await waitFor(() => document.body.innerText.includes("Home"), "history");
}
const status = await checkApp().then(() => "ok", error => error.message);
await fetch("/result?status=" + encodeURIComponent(status), {method:"POST"});
