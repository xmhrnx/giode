(() => {
  const api = globalThis.giodeBrowser;
  api.permissionStatus = async (_, name) => (await api.require(navigator.permissions).query({name})).state;
  api.permissionExtra = (_, name) => {
    if (name !== "geolocation") api.require(false);
    return new Promise((resolve,reject) => api.require(navigator.geolocation).getCurrentPosition(
      () => resolve(true), e => reject(new DOMException(e.message, e.code === 1 ? "NotAllowedError" : "PositionUnavailable"))));
  };
})();
(() => {
  const api = globalThis.giodeBrowser;
  api.storeOpen = (signal, name) => new Promise((resolve,reject) => {
    const req = api.require(globalThis.indexedDB).open("giode:"+name, 1);
    req.onupgradeneeded = () => req.result.createObjectStore("entries");
    req.onsuccess = () => {
      if (signal.aborted) req.result.close();
      else resolve(req.result);
    };
    req.onerror = () => reject(req.error);
  });
  api.storeTx = (signal, db, key, items) => new Promise((resolve,reject) => {
    const tx = db.transaction("entries", items ? "readwrite" : "readonly");
    const store = tx.objectStore("entries");
    let get;
    tx.oncomplete = () => resolve(get?.result);
    tx.onabort = () => reject(tx.error || new DOMException("Canceled","AbortError"));
    signal.addEventListener("abort", () => tx.abort(), {once:true});
    if (!items) get = store.get(key);
    else for (const [k,v,del] of items) del ? store.delete(k) : store.put(v,k);
  });
})();
