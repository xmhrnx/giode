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
(() => {
  const api = globalThis.giodeBrowser;
  api.locate = signal => new Promise((resolve,reject) => {
    const gps = api.require(navigator.geolocation);
    const id = gps.watchPosition(({coords, timestamp}) => {
      gps.clearWatch(id);
      resolve([coords.latitude,coords.longitude,coords.accuracy,timestamp]);
    }, e => {
      gps.clearWatch(id);
      reject(new DOMException(e.message,e.code === 1 ? "NotAllowedError":"PositionUnavailable"));
    }, {enableHighAccuracy:true,timeout:15000});
    signal.addEventListener("abort", () => gps.clearWatch(id), {once:true});
  });
  api.contactPicker = async () => {
    const result = await navigator.contacts.select(["name","tel","email"],{multiple:true});
    return JSON.stringify(result.map(c => ({name:c.name?.[0] || "",phone:c.tel,email:c.email})));
  };
})();
(() => {
  const api = globalThis.giodeBrowser;
  api.batteryState = () => api.require(navigator.getBattery).call(navigator);
  api.sensorSample = async (signal,kind) => {
    const motion = kind === "acceleration" || kind === "rotation";
    const cls = api.require(motion ? window.DeviceMotionEvent : window.DeviceOrientationEvent);
    if (cls.requestPermission && await cls.requestPermission() !== "granted") throw new DOMException("Permission denied","NotAllowedError");
    if (signal.aborted) return;
    return new Promise((resolve,reject) => {
      const type = motion ? "devicemotion" : "deviceorientation";
      function cleanup() {
        clearTimeout(timer);
        window.removeEventListener(type, receive);
      }
      function receive(e) {
        let data;
        if (kind === "rotation") data = [e.rotationRate?.beta,e.rotationRate?.gamma,e.rotationRate?.alpha];
        if (kind === "acceleration") {
          const a = e.accelerationIncludingGravity;
          data = [a?.x,a?.y,a?.z];
        }
        if (kind === "orientation") data = [e.alpha,e.beta,e.gamma];
        if (kind === "compass") data = [e.webkitCompassHeading ?? (e.absolute && e.alpha != null ? (360-e.alpha)%360 : null),0,0];
        cleanup();
        if (data?.every(Number.isFinite)) resolve(data);
        else reject(new DOMException("Missing sensor","NotSupportedError"));
      }
      const timer = setTimeout(() => { cleanup(); reject(new DOMException("Missing sensor","NotSupportedError")); }, 5000);
      signal.addEventListener("abort",cleanup,{once:true});
      window.addEventListener(type,receive);
    });
  };
})();
(() => {
  const api = globalThis.giodeBrowser;
  api.voices = () => api.require(window.speechSynthesis).getVoices();
  api.speak = (signal,text,voice) => new Promise((resolve,reject) => {
    const synth = api.require(window.speechSynthesis);
    const speech = new SpeechSynthesisUtterance(text);
    if (voice) speech.voice = api.require(synth.getVoices().find(v => v.name === voice));
    speech.onend = () => resolve(true);
    speech.onerror = e => reject(new Error(e.error));
    signal.addEventListener("abort", () => synth.cancel(),{once:true});
    synth.speak(speech);
  });
  const actions = ["play","pause","nexttrack","previoustrack","stop"];
  let owner;
  api.nowPlaying = (title,artist,album,artwork,playing,callback) => {
    const session = api.require(navigator.mediaSession);
    session.metadata = new MediaMetadata({title,artist,album,artwork:artwork ? [{src:artwork}] : []});
    session.playbackState = playing ? "playing" : "paused";
    owner = callback;
    for (const name of actions) {
      try { session.setActionHandler(name, () => owner?.(name)); } catch {}
    }
  };
  api.nowPlayingClose = callback => {
    if (owner !== callback) return;
    owner = undefined;
    for (const name of actions) {
      try { navigator.mediaSession.setActionHandler(name,null); } catch {}
    }
    navigator.mediaSession.metadata = null;
    navigator.mediaSession.playbackState = "none";
  };
})();
