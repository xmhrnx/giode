// Mock permission-gated browser interfaces. The DOM, Wasm fs and peer
// connections run unmodified.
let clipboard, shared, saved, badge, notice, released, subscribed;
window.open = () => {
  const popup = {
    closed: false,
    close() {
      this.closed = true;
    },
  };
  popup.location = {
    replace(href) {
      const query = new URL(href).searchParams;
      if (!query.has("code_challenge")) throw new Error("missing challenge");
      this.href = query.get("redirect_uri") + "?code=approved&state=" + query.get("state");
    },
  };
  return popup;
};
Object.defineProperty(Notification, "permission", { value: "granted" });
ServiceWorkerRegistration.prototype.showNotification = async (title, opts) => {
  notice = title + ":" + opts.body;
};
PushManager.prototype.getSubscription = async () => subscribed;
PushManager.prototype.subscribe = async ({ applicationServerKey: key, userVisibleOnly }) => {
  if (!userVisibleOnly || key.join(",") !== "1,2,3") throw new Error("incorrect push options");
  subscribed = {
    toJSON: () => ({ endpoint: "https://example.test/subscription", keys: { p256dh: "key", auth: "auth" } }),
    async unsubscribe() {
      subscribed = null;
      return true;
    },
  };
  return subscribed;
};
Object.defineProperties(navigator, {
  getBattery: {value: async () => ({level:0.65,charging:true})},
  geolocation: {value: {
    watchPosition(success) {
      return setTimeout(() => success({coords:{latitude:51,longitude:2,accuracy:5},timestamp:Date.now()}),5);
    },
    clearWatch(id) { clearTimeout(id); }
  }},
  contacts: {value: {select:async () => [{name:["Demo"],email:["demo@example.org"],tel:[]}] }},
  wakeLock: {
    value: {
      async request() {
        return {
          addEventListener() {},
          async release() {
            released = true;
          },
        };
      },
    },
  },
  credentials: {
    value: {
      async get({ publicKey }) {
        if (new Uint8Array(publicKey.challenge).join(",") !== "1,2,3") throw new Error("incorrect challenge");
        return { toJSON: () => ({ id: "confirmed" }) };
      },
    },
  },
  clipboard: {
    value: {
      async writeText(s) {
        clipboard = s;
      },
      async readText() {
        return clipboard;
      },
    },
  },
  share: {
    value: async ({ files }) => {
      shared = await files[0].text();
    },
  },
  canShare: { value: () => true },
  setAppBadge: {
    value: async (n) => {
      badge = n;
    },
  },
  clearAppBadge: {
    value: async () => {
      badge = 0;
    },
  },
});
let pick = 0;
HTMLInputElement.prototype.showPicker = function () {
  if (this.webkitdirectory) {
    const folder = new DataTransfer();
    const file = new File(["nested"], "file.txt");
    Object.defineProperty(file, "webkitRelativePath", { value: "dir/sub/file.txt" });
    folder.items.add(file);
    this.files = folder.files;
    this.dispatchEvent(new Event("change"));
    return;
  }
  if (++pick === 1) {
    const files = new DataTransfer();
    files.items.add(new File(["selected"], "test.txt"));
    this.files = files.files;
    this.dispatchEvent(new Event("change"));
  } else if (pick === 2) this.dispatchEvent(new Event("cancel"));
  // A third, unanswered prompt tests context cancellation.
};
window.showSaveFilePicker = async ({ suggestedName }) => ({
  async createWritable() {
    const chunks = [];
    return {
      write(b) {
        chunks.push(b);
      },
      async close() {
        saved = suggestedName + ":" + (await new Blob(chunks).text());
      },
    };
  },
});
async function wait(text) {
  for (let i = 0; i < 650; i++) {
    if (document.body.innerText.includes(text)) return;
    if (document.body.innerText.includes("failed")) break;
    await new Promise((r) => setTimeout(r, 20));
  }
  throw new Error("waiting for " + text + " in " + document.body.innerText);
}
async function run() {
  if (sessionStorage.incoming) {
    await wait("received subject text contents");
    return;
  }
  await wait("waiting");
  await navigator.serviceWorker.ready;
  const input = document.querySelector("input");
  input.value = "Ada";
  input.dispatchEvent(new Event("input", { bubbles: true }));
  await wait("typed Ada");
  const label = document.querySelector("label");
  if (label.textContent !== "Remember") throw new Error("Missing native label");
  label.click();
  await wait("checked true");
  const dt = new DataTransfer();
  dt.items.add(new File(["from disk"], "test.txt"));
  document.dispatchEvent(new DragEvent("drop", { dataTransfer: dt }));
  await wait("drop from disk");
  const transfer = new DataTransfer(),
    source = document.querySelector('[draggable="true"]');
  source.dispatchEvent(new DragEvent("dragstart", { bubbles: true, dataTransfer: transfer }));
  if (transfer.getData("text/plain") !== "exported" || (await transfer.files[0].text()) !== "from disk")
    throw new Error("drag export");
  source.dispatchEvent(new DragEvent("dragend", { bubbles: true, dataTransfer: transfer }));
  document
    .querySelector('[data-giode-events~="drop"]')
    .dispatchEvent(new DragEvent("drop", { bubbles: true, dataTransfer: dt }));
  await wait("target from disk");
  document.querySelector("button").click();
  await wait("clipboard copied");
  if (document.querySelector("input[type=file]")) throw new Error("picker was not removed");
  if (!released || subscribed !== null || notice !== "test:notice")
    throw new Error([released, subscribed, notice].join(","));
  if (shared !== "hello" || saved !== "save.txt:saved" || badge !== 4)
    throw new Error([shared, saved, badge].join(","));
  sessionStorage.incoming = "1";
  const form = document.createElement("form");
  form.method = "POST";
  form.action = "./?giode-share";
  form.enctype = "multipart/form-data";
  form.innerHTML =
    '<input name="title" value="subject"><input name="text" value="text"><input type="file" name="files">';
  const upload = new DataTransfer();
  upload.items.add(new File(["contents"], "incoming.txt"));
  form.querySelector("[type=file]").files = upload.files;
  document.body.appendChild(form);
  form.submit();
  await new Promise(() => {});
}
const status = await run().then(
  () => "ok",
  (e) => e.message,
);
await fetch("/result?status=" + encodeURIComponent(status), { method: "POST" });
