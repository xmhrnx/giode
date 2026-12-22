(() => {
  const api = globalThis.giodeBrowser;
  let keep = false,
    sentinel;
  async function wake(_, on) {
    api.require(navigator.wakeLock?.request);
    keep = on;
    if (!on) {
      const old = sentinel;
      sentinel = null;
      await old?.release();
    } else if (!sentinel && !document.hidden) {
      const lock = await navigator.wakeLock.request("screen");
      if (!keep || sentinel) return lock.release();
      sentinel = lock;
      lock.addEventListener(
        "release",
        () => {
          if (sentinel === lock) sentinel = null;
        },
        { once: true },
      );
    }
  }
  document.addEventListener("visibilitychange", () => {
    if (keep && !document.hidden) wake(null, true).catch(() => {});
  });

  const notifications = new Map();
  let response;
  const pending = [];
  api.workers?.addEventListener("message", (event) => {
    if (!event.data?.giodeAction) return;
    if (response) response(event.data.giodeAction, event.data.action || "");
    else if (pending.length < 32) pending.push(event.data);
  });
  Object.assign(api, {
    wake,
    viewport(edge, orientation) {
      // Measure CSS environment values on resize, independent of app padding.
      const probe = document.createElement("div");
      const padding = ["top", "right", "bottom", "left"]
        .map((side) => "env(safe-area-inset-" + side + ", 0px)")
        .join(" ");
      probe.style.cssText = "position:fixed;visibility:hidden;pointer-events:none;padding:" + padding;
      document.body.append(probe);
      if (!edge) document.getElementById("giode-root").style.padding = padding;
      let area;
      const measure = () => {
        const style = getComputedStyle(probe);
        area = ["Top", "Right", "Bottom", "Left"].map((side) =>
          Math.ceil(parseFloat(style["padding" + side]) || 0),
        );
      };
      measure();
      addEventListener("resize", measure);
      if (orientation && screen.orientation?.lock) {
        const lock = () => screen.orientation.lock(orientation).catch(() => {});
        lock();
        document.addEventListener("fullscreenchange", () => {
          if (document.fullscreenElement) lock();
        });
      }
      return () => area;
    },
    clipboardRead() {
      api.require(navigator.clipboard?.readText);
      return navigator.clipboard.readText();
    },
    clipboardWrite(_, text) {
      api.require(navigator.clipboard?.writeText);
      return navigator.clipboard.writeText(text);
    },
    async clipboardImage(_, limit) {
      api.require(navigator.clipboard?.read);
      for (const item of await navigator.clipboard.read()) {
        const type = item.types.find((t) => t.startsWith("image/"));
        if (!type) continue;
        const blob = await item.getType(type);
        if (blob.size > limit) throw new Error("Clipboard image too large");
        return new Uint8Array(await blob.arrayBuffer());
      }
      return null;
    },
    fullscreen(_, on) {
      if (on === !!document.fullscreenElement) return;
      if (on) return document.documentElement.requestFullscreen?.();
      return document.exitFullscreen?.();
    },
    vibrate(kind) {
      navigator.vibrate?.([10, 25, 50, [15, 40, 15], [40, 60, 40]][kind] || 15);
    },
    async notificationPermission() {
      api.require(globalThis.Notification);
      if (Notification.permission !== "default") return Notification.permission === "granted";
      return (await Notification.requestPermission()) === "granted";
    },
    responses(fn) {
      response = fn;
      for (const data of pending.splice(0)) fn(data.giodeAction, data.action || "");
    },
    async notify(_, title, options) {
      api.require(globalThis.Notification);
      if (Notification.permission !== "granted") return false;
      const reg = await api.workers?.getRegistration();
      if (reg?.active && reg.showNotification) await reg.showNotification(title, options);
      else {
        delete options.actions;
        const n = new Notification(title, options);
        const tag = options.tag || n;
        notifications.get(tag)?.close();
        notifications.set(tag, n);
        n.onclick = () => {
          window.focus();
          if (options.data) response?.(options.data, "");
          n.close();
        };
        n.onclose = () => {
          if (notifications.get(tag) === n) notifications.delete(tag);
        };
      }
      return true;
    },
    async remove(_, id) {
      api.require(globalThis.Notification);
      for (const [key, n] of notifications)
        if (!id || id === key) {
          n.close();
          notifications.delete(key);
        }
      const reg = await api.workers?.getRegistration();
      if (reg?.getNotifications) for (const n of await reg.getNotifications(id ? { tag: id } : {})) n.close();
    },
    badge(_, n) {
      api.require(navigator.setAppBadge && navigator.clearAppBadge);
      return n > 0 ? navigator.setAppBadge(n) : navigator.clearAppBadge();
    },
    async passkey(signal, op, options) {
      const PK = api.require(globalThis.PublicKeyCredential);
      const parse = op === "create" ? PK.parseCreationOptionsFromJSON : PK.parseRequestOptionsFromJSON;
      const pk = JSON.parse(options);
      const decode = (s) =>
        Uint8Array.from(atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));
      if (!parse) {
        pk.challenge = decode(pk.challenge);
        if (pk.user) pk.user.id = decode(pk.user.id);
        for (const c of pk.excludeCredentials || pk.allowCredentials || []) c.id = decode(c.id);
      }
      const cred = await navigator.credentials[op]({ publicKey: parse ? parse.call(PK, pk) : pk, signal });
      if (cred.toJSON) return JSON.stringify(cred.toJSON());
      const enc = (b) =>
        b &&
        btoa(Array.from(new Uint8Array(b), (c) => String.fromCharCode(c)).join(""))
          .replace(/\+/g, "-")
          .replace(/\//g, "_")
          .replace(/=+$/, "");
      const r = cred.response;
      return JSON.stringify({
        id: cred.id,
        type: cred.type,
        rawId: enc(cred.rawId),
        authenticatorAttachment: cred.authenticatorAttachment,
        clientExtensionResults: cred.getClientExtensionResults(),
        response: {
          clientDataJSON: enc(r.clientDataJSON),
          attestationObject: enc(r.attestationObject),
          transports: r.getTransports?.(),
          authenticatorData: enc(r.authenticatorData),
          signature: enc(r.signature),
          userHandle: enc(r.userHandle),
        },
      });
    },
    async ocr(signal, bytes) {
      const Detector = api.require(globalThis.TextDetector);
      const bitmap = await createImageBitmap(new Blob([bytes]), { imageOrientation: "none" });
      try {
        const lines = (await new Detector().detect(bitmap)).map(({ rawValue, boundingBox: b }) => ({
          text: rawValue,
          box: [b.x, b.y, b.x + b.width, b.y + b.height],
        }));
        return JSON.stringify({ text: lines.map((l) => l.text).join("\n"), lines });
      } finally {
        bitmap.close();
      }
    },
    dictate(lang, send) {
      const Recognition = api.require(globalThis.SpeechRecognition || globalThis.webkitSpeechRecognition);
      const recognizer = new Recognition();
      if (lang) recognizer.lang = lang;
      recognizer.interimResults = true;
      recognizer.continuous = false;
      recognizer.onresult = (e) => {
        for (let i = e.resultIndex; i < e.results.length; i++)
          send(e.results[i][0].transcript, e.results[i].isFinal, "");
      };
      recognizer.onerror = (e) => send("", false, e.error);
      recognizer.onend = () => send("", false, "end");
      recognizer.start();
      return () => {
        recognizer.onresult = recognizer.onerror = recognizer.onend = null;
        recognizer.abort();
      };
    },
  });
})();
