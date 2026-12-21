(() => {
  const api = globalThis.giodeBrowser;
  const stop = (stream) => stream?.getTracks().forEach((track) => track.stop());
  async function acquire(signal, constraints, display = false) {
    const devices = api.require(navigator.mediaDevices);
    const method = display ? "getDisplayMedia" : "getUserMedia";
    api.require(devices[method]);
    const stream = await devices[method](constraints);
    if (signal.aborted) {
      stop(stream);
      signal.throwIfAborted();
    }
    return stream;
  }
  function videoFrames(video, fps, max, send) {
    const canvas = document.createElement("canvas");
    const ctx = canvas.getContext("2d", { willReadFrequently: true });
    let last = -Infinity,
      running = true,
      id;
    const native = !!video.requestVideoFrameCallback;
    const schedule = () => (native ? video.requestVideoFrameCallback(frame) : requestAnimationFrame(frame));
    function frame(t) {
      if (!running) return;
      if (video.videoWidth && video.readyState >= 2 && t - last >= 1000 / fps - 1) {
        last = t;
        const ratio = max > 0 ? Math.min(1, max / Math.max(video.videoWidth, video.videoHeight)) : 1;
        const w = Math.max(1, Math.round(video.videoWidth * ratio)),
          h = Math.max(1, Math.round(video.videoHeight * ratio));
        if (canvas.width !== w || canvas.height !== h) {
          canvas.width = w;
          canvas.height = h;
        }
        ctx.drawImage(video, 0, 0, w, h);
        send(ctx.getImageData(0, 0, w, h).data, w, h);
      }
      if (running) id = schedule();
    }
    id = schedule();
    return () => {
      running = false;
      if (native) video.cancelVideoFrameCallback(id);
      else cancelAnimationFrame(id);
    };
  }
  function attachVideo(stream) {
    const video = document.createElement("video");
    video.playsInline = true;
    video.muted = true;
    video.srcObject = stream;
    return video;
  }
  Object.assign(api, {
    acquire,
    stop,
    videoFrames,
    attachVideo,
    async devices(_, kind) {
      api.require(navigator.mediaDevices?.enumerateDevices);
      return (await navigator.mediaDevices.enumerateDevices()).filter((d) => d.kind === kind);
    },
    async permission(signal, kind) {
      stop(await acquire(signal, { [kind]: true }));
    },
    async preview(signal, video) {
      const stream = await acquire(signal, { video: true });
      video.playsInline = true;
      video.muted = true;
      video.srcObject = stream;
      try {
        await video.play();
        signal.throwIfAborted();
      } catch (e) {
        stop(stream);
        throw e;
      }
    },
    async capture(signal, display, videoOptions, fps, max, send, ended) {
      const stream = await acquire(signal, { video: videoOptions }, display);
      const video = attachVideo(stream);
      const track = stream.getVideoTracks()[0];
      const close = () => {
        stop(stream);
        video.pause();
        video.srcObject = null;
      };
      signal.addEventListener("abort", close, { once: true });
      try {
        await video.play();
        signal.throwIfAborted();
      } catch (e) {
        close();
        throw e;
      }
      const cancel = videoFrames(video, fps, max, send);
      track.onended = ended;
      return {
        video,
        track,
        torch: !!track.getCapabilities?.().torch,
        close() {
          track.onended = null;
          cancel();
          close();
        },
      };
    },
    async photo(_, capture) {
      const video = capture.video;
      if (!video.videoWidth) throw new Error("Camera has no frame yet");
      const c = document.createElement("canvas");
      c.width = video.videoWidth;
      c.height = video.videoHeight;
      c.getContext("2d").drawImage(video, 0, 0);
      const blob = await new Promise((resolve) => c.toBlob(resolve, "image/jpeg", 0.94));
      return new Uint8Array(await blob.arrayBuffer());
    },
    constraints(_, capture, options) {
      const track = capture.track;
      const available = track.getCapabilities?.() || {};
      for (const key of Object.keys(options)) api.require(key in available);
      return track.applyConstraints({ advanced: [options] });
    },
    player(src, send, frame) {
      const v = document.createElement("video");
      let url;
      if (src.startsWith("/tmp/")) {
        url = URL.createObjectURL(api.file(src));
        src = url;
      } else if (!["http:", "https:", "blob:", "data:"].includes(new URL(src, document.baseURI).protocol))
        throw new Error("Unsupported media source");
      v.playsInline = true;
      v.crossOrigin = "anonymous";
      const cancel = videoFrames(v, 60, 0, frame);
      let closed = false;
      v.onloadedmetadata = () =>
        send("ready", Number.isFinite(v.duration) ? v.duration : 0, v.videoWidth, v.videoHeight);
      v.ondurationchange = () => {
        if (Number.isFinite(v.duration)) send("duration", v.duration);
      };
      v.onended = () => send("ended");
      v.onerror = () => send("error", v.error?.message || "Media load failed");
      v.src = src;
      return {
        v,
        play() {
          v.play().catch((e) => {
            if (!closed && e.name !== "AbortError") send("error", e.message);
          });
        },
        close() {
          closed = true;
          cancel();
          v.onloadedmetadata = v.ondurationchange = v.onended = v.onerror = null;
          v.pause();
          v.removeAttribute("src");
          v.load();
          if (url) URL.revokeObjectURL(url);
        },
      };
    },
  });
})();
