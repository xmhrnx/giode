(() => {
  const api = globalThis.giodeBrowser;
  function prefer(transceiver, kind, types) {
    if (!types.length || !transceiver.setCodecPreferences) return;
    const codecs = RTCRtpReceiver.getCapabilities(kind)?.codecs;
    if (!codecs) return;
    const rank = (c) => types.indexOf(c.mimeType.toLowerCase());
    const wanted = codecs.filter((c) => rank(c) >= 0).sort((a, b) => rank(a) - rank(b));
    if (wanted.length) transceiver.setCodecPreferences([...wanted, ...codecs.filter((c) => rank(c) < 0)]);
  }
  async function sample(h) {
    const reports = await h.pc.getStats();
    for (const r of reports.values()) {
      const receive = r.type === "inbound-rtp";
      if (!receive && r.type !== "outbound-rtp") continue;
      if (r.kind === "audio") {
        if (receive) {
          h.audioReceived = r.packetsReceived;
          h.level = r.audioLevel || 0;
        } else h.audioSent = r.packetsSent;
        h.codec = reports.get(r.codecId)?.mimeType || h.codec;
      } else if (receive) h.videoReceived = r.framesDecoded || 0;
      else h.videoSent = r.framesEncoded || 0;
    }
  }
  async function peer(signal, cfg, emit, frame) {
    const Peer = api.require(globalThis.RTCPeerConnection);
    const pc = new Peer(cfg.config);
    const lifetime = new AbortController();
    const clean = [];
    const h = {
      pc,
      trickle: cfg.trickle,
      pending: [],
      muted: false,
      codec: "",
      audioReceived: 0,
      audioSent: 0,
      videoReceived: 0,
      videoSent: 0,
      level: 0,
      close() {
        if (lifetime.signal.aborted) return;
        lifetime.abort();
        pc.ondatachannel = pc.onconnectionstatechange = pc.ontrack = pc.onicecandidate = null;
        for (const fn of clean) fn();
        pc.close();
      },
    };
    signal.addEventListener("abort", h.close, { once: true });
    pc.onconnectionstatechange = () => emit("state", pc.connectionState);
    if (cfg.trickle)
      pc.onicecandidate = (e) => {
        if (e.candidate) emit("candidate", JSON.stringify(e.candidate));
      };
    pc.ondatachannel = (e) => emit("channel", e.channel);
    pc.ontrack = ({ track }) => {
      const stream = new MediaStream([track]);
      if (track.kind === "video") {
        const v = api.attachVideo(stream);
        const stop = api.videoFrames(v, cfg.fps, 0, frame);
        v.play().catch(() => {});
        clean.push(() => {
          stop();
          v.pause();
          v.srcObject = null;
        });
      } else {
        if (cfg.speaker) {
          const a = new Audio();
          a.srcObject = stream;
          a.play().catch(() => {});
          clean.push(() => {
            a.pause();
            a.srcObject = null;
          });
        }
        if (cfg.receiveAudio) {
          api
            .audio(lifetime.signal, { stream, input: true, channels: 1, rate: 48000 }, (bytes) =>
              emit("audio", bytes),
            )
            .catch((e) => {
              if (!lifetime.signal.aborted) console.warn(e);
            });
        }
      }
    };
    try {
      if (cfg.microphone) {
        const stream = await api.acquire(signal, {
          audio: cfg.device ? { deviceId: { exact: cfg.device } } : true,
        });
        clean.push(() => api.stop(stream));
        h.track = stream.getAudioTracks()[0];
      } else if (cfg.audio) {
        const AC = api.require(globalThis.AudioContext || globalThis.webkitAudioContext);
        h.audio = new AC();
        clean.push(() => h.audio.close());
        h.dest = h.audio.createMediaStreamDestination();
        h.track = h.dest.stream.getAudioTracks()[0];
        clean.push(() => h.track.stop());
        await h.audio.resume();
        signal.throwIfAborted();
      }
      if (h.track || cfg.speaker || cfg.receiveAudio) {
        const t = pc.addTransceiver(h.track || "audio", { direction: h.track ? "sendrecv" : "recvonly" });
        prefer(t, "audio", cfg.audioTypes);
      }
      if (cfg.video) {
        h.canvas = document.createElement("canvas");
        api.require(h.canvas.captureStream);
        const stream = h.canvas.captureStream(cfg.fps);
        clean.push(() => api.stop(stream));
        prefer(pc.addTransceiver(stream.getVideoTracks()[0]), "video", cfg.videoTypes);
      } else if (cfg.videoTypes.length) {
        prefer(pc.addTransceiver("video", { direction: "recvonly" }), "video", cfg.videoTypes);
      }
      const timer = setInterval(() => {
        if (pc.connectionState === "connected") sample(h).catch(() => {});
      }, 1000);
      clean.push(() => clearInterval(timer));
      return h;
    } catch (e) {
      h.close();
      throw e;
    }
  }
  async function remote(signal, h, type, sdp) {
    await h.pc.setRemoteDescription({ type, sdp });
    for (const c of h.pending.splice(0)) await h.pc.addIceCandidate(c);
  }
  Object.assign(api, {
    peer,
    async description(signal, h, offer) {
      const pc = h.pc;
      if (offer !== null) await remote(signal, h, "offer", offer);
      await pc.setLocalDescription(offer === null ? await pc.createOffer() : await pc.createAnswer());
      if (!h.trickle && pc.iceGatheringState !== "complete") {
        signal.throwIfAborted();
        await new Promise((resolve, reject) => {
          function check() {
            if (signal.aborted || pc.signalingState === "closed")
              reject(new DOMException("Canceled", "AbortError"));
            else if (pc.iceGatheringState === "complete") resolve();
            else return;
            pc.removeEventListener("icegatheringstatechange", check);
            pc.removeEventListener("signalingstatechange", check);
            signal.removeEventListener("abort", check);
          }
          pc.addEventListener("icegatheringstatechange", check);
          pc.addEventListener("signalingstatechange", check);
          signal.addEventListener("abort", check);
          check();
        });
      }
      return pc.localDescription.sdp;
    },
    remote,
    candidate(_, h, s) {
      const c = s.trim().startsWith("{") ? JSON.parse(s) : { candidate: s, sdpMLineIndex: 0 };
      if (!h.pc.remoteDescription) {
        h.pending.push(c);
        return;
      }
      return h.pc.addIceCandidate(c);
    },
    rtcVideo(h, bytes, w, height) {
      const c = api.require(h.canvas);
      if (c.width !== w || c.height !== height) {
        c.width = w;
        c.height = height;
      }
      c.getContext("2d").putImageData(new ImageData(new Uint8ClampedArray(bytes.buffer), w, height), 0, 0);
    },
    rtcAudio(h, bytes) {
      const ctx = api.require(h.audio);
      const pcm = new Int16Array(bytes.buffer);
      const buf = ctx.createBuffer(1, pcm.length, 48000);
      const samples = buf.getChannelData(0);
      for (let i = 0; i < pcm.length; i++) samples[i] = pcm[i] / 32768;
      const at = Math.max(ctx.currentTime, h.next || 0);
      if (at > ctx.currentTime + 1) throw new Error("Audio queue is full");
      const source = ctx.createBufferSource();
      source.buffer = buf;
      source.connect(h.dest);
      source.start(at);
      h.next = at + buf.duration;
    },
    openChannel(h, label, ordered) {
      return h.pc.createDataChannel(label, { ordered });
    },
    send(dc, value) {
      dc.send(value);
    },
  });
})();
