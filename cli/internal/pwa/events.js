// Only deliver notifications to pages in this app's scope. Payloads never
// choose a navigation target.
async function appWindows() {
  const all = await self.clients.matchAll({ type: "window" });
  return all.filter((client) => client.url.startsWith(self.registration.scope));
}
self.addEventListener("push", (event) => {
  event.waitUntil(
    (async () => {
      let msg;
      try {
        msg = event.data.json();
      } catch {}
      if (!msg || typeof msg !== "object") msg = { body: event.data?.text() || "" };
      await self.registration.showNotification(String(msg.title || self.location.host), {
        body: String(msg.body || ""),
        tag: String(msg.id || ""),
        data: { giodePush: msg },
      });
      for (const client of await appWindows()) client.postMessage({ giodePush: msg, opened: false });
    })(),
  );
});
self.addEventListener("notificationclick", (event) => {
  const { data } = event.notification;
  event.notification.close();
  event.waitUntil(
    (async () => {
      const [existing] = await appWindows();
      const client = existing
        ? await existing.focus()
        : await self.clients.openWindow(self.registration.scope);
      if (!client?.url.startsWith(self.registration.scope)) return;
      const message = data?.giodePush
        ? { giodePush: data.giodePush, opened: true }
        : { giodeAction: data, action: event.action };
      client.postMessage(message);
    })(),
  );
});
