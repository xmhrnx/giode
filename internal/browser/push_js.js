(() => {
  const api = globalThis.giodeBrowser;
  let receive;
  const pending = [];
  api.workers?.addEventListener("message", ({ data }) => {
    if (!data?.giodePush) return;
    if (receive) receive(JSON.stringify(data.giodePush), !!data.opened);
    else if (pending.length < 32) pending.push(data);
  });
  Object.assign(api, {
    pushListen(fn) {
      api.require(api.workers && globalThis.PushManager);
      receive = fn;
      for (const data of pending.splice(0)) fn(JSON.stringify(data.giodePush), !!data.opened);
    },
    async pushSubscription(signal, remove) {
      api.require(api.workers && globalThis.PushManager);
      const key = document.querySelector('meta[name="giode-vapid-public-key"]')?.content;
      let reg = await api.workers.getRegistration();
      if (!reg && key) reg = await api.workers.register("sw.js");
      api.require(reg?.pushManager);
      if (!reg.active) reg = await api.workers.ready;
      const current = await reg.pushManager.getSubscription();
      signal.throwIfAborted();
      if (remove) {
        await current?.unsubscribe();
        return;
      }
      if (current) return current.toJSON();
      if (!key) throw new Error("Set web.vapid_public_key in giode.toml to register for Web Push");
      const applicationServerKey = Uint8Array.from(atob(key.replace(/-/g, "+").replace(/_/g, "/")), (c) =>
        c.charCodeAt(0),
      );
      const sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey });
      return sub.toJSON();
    },
  });
})();
