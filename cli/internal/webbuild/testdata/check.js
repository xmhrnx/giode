async function waitFor(check, label) {
  for (let i = 0; i < 600; i++) {
    if (check()) return;
    await new Promise(resolve => requestAnimationFrame(resolve));
  }
  throw new Error("Timed out waiting for " + label + ": " + document.body.innerText);
}

async function checkApp() {
  const has = text => document.body.innerText.includes(text);
  await waitFor(() => has("started 1, sent 0, pending"), "startup and Post");
  if (document.title !== "Inbox" || document.querySelector("canvas")) throw new Error("Unexpected window");
  const input = document.querySelector("input");
  input.focus();
  input.value = "Giode";
  input.dispatchEvent(new Event("input", { bubbles: true }));
  await waitFor(() => has("echo Giode"), "text change");
  input.setSelectionRange(1, 3);
  for (const n of [1, 2]) {
    document.querySelector("button").click();
    await waitFor(() => has("started 1, sent " + n + ", delivered"), "RunOnUI and State.Set");
    if (input !== document.activeElement || input.selectionStart !== 1 || input.selectionEnd !== 3) {
      throw new Error("Lost text selection");
    }
  }
}

const status = await checkApp().then(() => "ok", error => error.message);
await fetch("/result?status=" + encodeURIComponent(status), { method: "POST" });
