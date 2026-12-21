// One cancellation boundary for browser promises. Drop the callback immediately
// on cancellation and close a late media stream if a prompt outlives its caller.
(() => {
  const api = (globalThis.giodeBrowser = {
    // A sandboxed iframe can throw even when reading this property.
    get workers() {
      try {
        return navigator.serviceWorker;
      } catch {
        return undefined;
      }
    },
    require(value) {
      if (!value) throw new DOMException("Browser feature unavailable", "NotSupportedError");
      return value;
    },
    request(method, args, done) {
      const controller = new AbortController();
      const finish = (...values) => {
        const callback = done;
        done = null;
        if (callback) callback(...values);
      };
      const fail = (e) => finish(null, e?.name || "Error", e?.message || String(e));
      try {
        const result = api.require(api[method])(controller.signal, ...(args || []));
        Promise.resolve(result).then((value) => {
          if (done) finish(value);
          else value?.close?.();
        }, fail);
      } catch (e) {
        fail(e);
      }
      return () => {
        if (!done) return false;
        done = null;
        controller.abort();
        return true;
      };
    },
  });
})();
