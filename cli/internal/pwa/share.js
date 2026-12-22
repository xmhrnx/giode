// Hand a Web Share Target POST to the resulting app page once. Never put
// the file bytes or text in the cache, address bar, or a network request.
const incoming = new Map();
self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "POST" || req.url !== self.registration.scope + "?giode-share") return;
  event.respondWith(
    (async () => {
      const id = event.resultingClientId;
      if (!id || req.mode !== "navigate" || incoming.size >= 16) return new Response(null, { status: 400 });
      const form = await req.formData();
      const str = (key) => (typeof form.get(key) === "string" ? form.get(key) : "");
      incoming.set(id, {
        text: [str("text"), str("url")].filter(Boolean).join("\n"),
        subject: str("title"),
        files: form.getAll("files").filter((f) => f instanceof File),
      });
      setTimeout(() => incoming.delete(id), 60000);
      const cache = await caches.open(CACHE);
      return (await cache.match("./")) || fetch(self.registration.scope);
    })(),
  );
});
self.addEventListener("message", (event) => {
  if (event.data !== "giode-share" || !event.source) return;
  const id = event.source.id;
  if (!incoming.has(id)) return;
  event.source.postMessage({ giodeShare: incoming.get(id) });
  incoming.delete(id);
});
