// Go's js/wasm runtime uses a Node-style fs callback interface. Keep a
// page-local tree so path-based APIs can share the user's File objects and
// os.CreateTemp results. Only read the requested slice into Wasm memory.
(() => {
  const api = globalThis.giodeBrowser;
  const fs = globalThis.fs;
  if (!fs || fs.constants.O_CREAT !== -1) return;
  const flags = {
    O_WRONLY: 1,
    O_RDWR: 2,
    O_CREAT: 64,
    O_EXCL: 128,
    O_TRUNC: 512,
    O_APPEND: 1024,
    O_DIRECTORY: 65536,
  };
  Object.assign(fs.constants, flags);
  const entries = new Map(),
    handles = new Map();
  let next = 3,
    cwd = "/";
  function fail(code) {
    throw Object.assign(new Error(code), { code });
  }
  function path(name) {
    const parts = [];
    for (const part of (name.startsWith("/") ? name : cwd + "/" + name).split("/")) {
      if (part === "..") parts.pop();
      else if (part && part !== ".") parts.push(part);
    }
    return "/" + parts.join("/");
  }
  const parent = (p) => p.slice(0, p.lastIndexOf("/")) || "/";
  const find = (p) => entries.get(path(p)) || fail("ENOENT");
  const handle = (fd) => handles.get(fd) || fail("EBADF");
  function add(p, blob = null) {
    if (entries.has(p)) fail("EEXIST");
    if (p !== "/" && find(parent(p)).blob) fail("ENOTDIR");
    const entry = { blob, ino: next++, time: blob?.lastModified || Date.now() };
    entries.set(p, entry);
    return entry;
  }
  add("/");
  add("/tmp");
  function stat({ blob, ino, time }) {
    const size = blob?.size || 0;
    return {
      dev: 1,
      ino,
      mode: blob ? 0o100600 : 0o040700,
      nlink: 1,
      uid: 0,
      gid: 0,
      rdev: 0,
      size,
      blksize: 4096,
      blocks: Math.ceil(size / 512),
      atimeMs: time,
      mtimeMs: time,
      ctimeMs: time,
      isDirectory: () => !blob,
    };
  }
  function names(p) {
    if (find(p).blob) fail("ENOTDIR");
    return [...entries.keys()]
      .filter((k) => k !== "/" && parent(k) === p)
      .map((k) => k.slice(k.lastIndexOf("/") + 1));
  }
  function resize(entry, n) {
    if (n > 128 * 1024 * 1024) fail("EFBIG");
    if (!entry.blob) fail("EISDIR");
    entry.blob =
      n <= entry.blob.size
        ? entry.blob.slice(0, n)
        : new Blob([entry.blob, new Uint8Array(n - entry.blob.size)]);
    entry.time = Date.now();
  }
  const op =
    (fn) =>
    (...args) => {
      const cb = args.pop();
      let result;
      try {
        result = fn(...args);
      } catch (e) {
        cb(e);
        return;
      }
      if (result instanceof Promise)
        result.then(
          (v) => cb(null, v),
          () => cb(Object.assign(new Error(), { code: "EIO" })),
        );
      else cb(null, result);
    };
  const stdout = fs.write.bind(fs);
  Object.assign(fs, {
    fsync: op((fd) => {
      handle(fd);
    }),
    chmod: op((p) => {
      find(p);
    }),
    fchmod: op((fd) => {
      handle(fd);
    }),
    stat: op((p) => stat(find(p))),
    lstat: op((p) => stat(find(p))),
    fstat: op((fd) => stat(handle(fd).entry)),
    mkdir: op((p) => {
      add(path(p));
    }),
    readdir: op((p) => names(path(p))),
    unlink: op((p) => {
      if (!find(p).blob) fail("EISDIR");
      entries.delete(path(p));
    }),
    rmdir: op((p) => {
      p = path(p);
      if (p === "/" || names(p).length) fail("ENOTEMPTY");
      entries.delete(p);
    }),
    rename: op((p, q) => {
      p = path(p);
      q = path(q);
      const e = find(p);
      if (!e.blob || find(parent(q)).blob || entries.get(q)?.blob === null) fail("EISDIR");
      entries.delete(p);
      entries.set(q, e);
    }),
    open: op((name, mode) => {
      const p = path(name);
      let entry = entries.get(p);
      if (entry && mode & flags.O_EXCL && mode & flags.O_CREAT) fail("EEXIST");
      if (!entry && mode & flags.O_CREAT) entry = add(p, new Blob());
      if (!entry) fail("ENOENT");
      if (entry.blob && mode & flags.O_DIRECTORY) fail("ENOTDIR");
      if (mode & flags.O_TRUNC) resize(entry, 0);
      const fd = next++;
      handles.set(fd, { entry, pos: 0, mode });
      return fd;
    }),
    close: op((fd) => {
      if (!handles.delete(fd)) fail("EBADF");
    }),
    truncate: op((p, n) => resize(find(p), n)),
    ftruncate: op((fd, n) => resize(handle(fd).entry, n)),
    read: op(async (fd, buf, off, len, pos) => {
      const h = handle(fd),
        start = pos ?? h.pos;
      const bytes = new Uint8Array(await h.entry.blob.slice(start, start + len).arrayBuffer());
      buf.set(bytes, off);
      if (pos == null) h.pos += bytes.length;
      return bytes.length;
    }),
    write(fd, ...args) {
      if (fd < 3) return stdout(fd, ...args);
      op((buf, off, len, pos) => {
        const h = handle(fd),
          e = h.entry;
        if (!(h.mode & 3)) fail("EBADF");
        if (!e.blob) fail("EISDIR");
        const start = h.mode & flags.O_APPEND ? e.blob.size : (pos ?? h.pos);
        if (start > e.blob.size) resize(e, start);
        e.blob = new Blob([e.blob.slice(0, start), buf.subarray(off, off + len), e.blob.slice(start + len)]);
        e.time = Date.now();
        if (pos == null) h.pos = start + len;
        return len;
      })(...args);
    },
  });
  globalThis.process.cwd = () => cwd;
  globalThis.process.chdir = (p) => {
    if (find(p).blob) fail("ENOTDIR");
    cwd = path(p);
  };

  const safe = (name) => name.replace(/[\\/]/g, "_").replace(/^\.{1,2}$/, "_") || "file";
  function mount(files, folder = false) {
    const root = "/tmp/selection-" + next++;
    add(root);
    const paths = [];
    for (const file of files) {
      const parts = folder ? file.webkitRelativePath.split("/").slice(1, -1) : [];
      let dir = root;
      for (const part of parts) {
        dir += "/" + safe(part);
        if (!entries.has(dir)) add(dir);
      }
      let p = dir + "/" + safe(file.name);
      if (entries.has(p)) {
        dir += "/" + next++;
        add(dir);
        p = dir + "/" + safe(file.name);
      }
      add(p, file);
      paths.push(p);
    }
    return folder ? root : paths;
  }
  function pick(signal, accept, multiple, capture, folder) {
    return new Promise((resolve, reject) => {
      const input = document.createElement("input");
      if (folder) api.require("webkitdirectory" in input);
      input.type = "file";
      input.multiple = multiple;
      input.accept = accept;
      if (capture) input.setAttribute("capture", "environment");
      if (folder) input.webkitdirectory = true;
      input.hidden = true;
      document.body.append(input);
      const finish = () => {
        const files = Array.from(input.files);
        input.onchange = input.oncancel = null;
        signal.removeEventListener("abort", finish);
        input.remove();
        if (!files.length || signal.aborted) reject(new DOMException("Canceled", "AbortError"));
        else resolve(files);
      };
      signal.addEventListener("abort", finish, { once: true });
      input.onchange = input.oncancel = finish;
      try {
        if (input.showPicker) input.showPicker();
        else input.click();
      } catch (e) {
        input.remove();
        reject(e);
      }
    });
  }
  function download(blob, name) {
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = safe(name);
    try {
      a.click();
    } finally {
      setTimeout(() => URL.revokeObjectURL(a.href), 30000);
    }
  }
  // Never navigate to an active document (HTML, SVG) in the app's origin.
  const printable = (type) =>
    type === "application/pdf" || /^image\/(jpeg|png|gif|webp|bmp|avif)$/.test(type);
  function file(p, type) {
    const blob = find(p).blob;
    return new File([blob], path(p).split("/").pop(), { type: type || blob.type });
  }
  Object.assign(api, {
    mount,
    file,
    exportDrag(data, text, paths) {
      data.clearData();
      if (text) data.setData("text/plain", text);
      for (const path of paths) data.items.add(file(path));
    },
    async pick(signal, accept, multiple, folder) {
      return mount(await pick(signal, accept, multiple, false, folder), folder);
    },
    async photos(signal, max, limit, capture) {
      const files = await pick(signal, "image/*", limit !== 1, capture, false);
      const result = [];
      for (const file of files.slice(0, limit > 0 ? limit : files.length)) {
        signal.throwIfAborted();
        const bitmap = await createImageBitmap(file);
        const canvas = document.createElement("canvas");
        const ratio = max > 0 ? Math.min(1, max / Math.max(bitmap.width, bitmap.height)) : 1;
        canvas.width = Math.max(1, Math.round(bitmap.width * ratio));
        canvas.height = Math.max(1, Math.round(bitmap.height * ratio));
        const ctx = canvas.getContext("2d");
        ctx.fillStyle = "white";
        ctx.fillRect(0, 0, canvas.width, canvas.height);
        ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
        bitmap.close();
        const jpeg = await new Promise((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.92));
        result.push({ name: file.name, bytes: new Uint8Array(await jpeg.arrayBuffer()) });
      }
      return result;
    },
    async save(signal, name) {
      if (globalThis.showSaveFilePicker) {
        const handle = await showSaveFilePicker({ suggestedName: safe(name) });
        signal.throwIfAborted();
        const stream = await handle.createWritable();
        return { write: (b) => stream.write(b), finish: () => stream.close(), close: () => stream.abort() };
      }
      const chunks = [];
      return { write: (b) => chunks.push(b), finish: () => download(new Blob(chunks), name) };
    },
    write: (_, writer, data) => writer.write(data),
    finish: (_, writer) => writer.finish(),
    download(p, type) {
      const f = file(p, type);
      download(f, f.name);
      return f.name;
    },
    openFile(p, type) {
      api.require(printable(type) || /^(audio|video)\//.test(type) || type === "text/plain");
      const url = URL.createObjectURL(file(p, type));
      window.open(url, "_blank", "noopener");
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    },
    async share(_, data) {
      api.require(navigator.share && (!navigator.canShare || navigator.canShare(data)));
      await navigator.share(data);
    },
    print(signal, p, type, title) {
      api.require(printable(type));
      return new Promise((resolve, reject) => {
        const frame = document.createElement("iframe");
        const url = URL.createObjectURL(file(p, type));
        frame.style.cssText = "position:fixed;width:1px;height:1px;left:-2px;border:0";
        frame.title = title;
        const clean = () => {
          frame.remove();
          URL.revokeObjectURL(url);
        };
        frame.onload = () => {
          try {
            const w = frame.contentWindow;
            w.addEventListener("afterprint", clean, { once: true });
            w.focus();
            w.print();
            resolve();
            setTimeout(clean, 60000);
          } catch (e) {
            clean();
            reject(e);
          }
        };
        signal.addEventListener("abort", clean, { once: true });
        frame.onerror = () => {
          clean();
          reject(new Error("Print preview failed"));
        };
        frame.src = url;
        document.body.append(frame);
      });
    },
  });
})();
(() => {
  const api = globalThis.giodeBrowser;
  api.shares = (send) => {
    if (!api.workers || location.search !== "?giode-share") return;
    const receive = (event) => {
      if (!event.data?.giodeShare) return;
      api.workers.removeEventListener("message", receive);
      const { text, subject, files } = event.data.giodeShare;
      history.replaceState(null, "", location.pathname);
      send(text, subject, globalThis.giodeBrowser.mount(files), files);
    };
    api.workers.addEventListener("message", receive);
    api.workers.controller?.postMessage("giode-share");
  };
})();
