(() => {
  const api = globalThis.giodeBrowser;
  // Audio runs on the browser's audio thread. Move complete PCM blocks across
  // the message port, with a bounded number of outstanding blocks.
  const worklet = `class GiodePCM extends AudioWorkletProcessor {
    constructor({processorOptions:{input,channels}}) {
      super();
      this.input=input;this.channels=channels;this.pos=0;this.pending=0;this.queue=[];
      this.block=new Int16Array(512*channels);
      this.port.onmessage=e=>{this.pending--;if(e.data) this.queue.push(e.data);};
    }
    process(inputs,outputs) {
      const ch=this.channels;
      if(this.input) {
        const src=inputs[0];
        if(!src.length) return true;
        for(let i=0;i<src[0].length;i++) {
          for(let j=0;j<ch;j++) this.block[this.pos++]=Math.max(-32768,Math.min(32767,(src[j]||src[0])[i]*32768));
          if(this.pos===this.block.length) {
            if(this.pending<4){this.port.postMessage(this.block);this.pending++;}
            this.pos=0;
          }
        }
      } else {
        for(let i=0;i<outputs[0][0].length && this.queue.length;i++) {
          const block=this.queue[0];
          for(let j=0;j<ch;j++) outputs[0][j][i]=block[this.pos++]/32768;
          if(this.pos===block.length){this.queue.shift();this.pos=0;}
        }
        while(this.pending+this.queue.length<3){this.pending++;this.port.postMessage(null);}
      }
      return true;
    }
  }
  registerProcessor("giode-pcm",GiodePCM);`;
  api.audio = async (signal, opts, transfer) => {
    const { input, channels, rate, device, voice } = opts;
    const AC = api.require(globalThis.AudioContext || globalThis.webkitAudioContext);
    const ctx = new AC({ sampleRate: rate });
    let stream,
      node,
      source,
      closed = false;
    const close = () => {
      if (closed) return;
      closed = true;
      if (node) {
        node.port.onmessage = null;
        node.port.close();
        node.disconnect();
      }
      source?.disconnect();
      api.stop(stream);
      ctx.close().catch(() => {});
    };
    signal.addEventListener("abort", close, { once: true });
    try {
      api.require(ctx.audioWorklet);
      const url = URL.createObjectURL(new Blob([worklet], { type: "text/javascript" }));
      try {
        await ctx.audioWorklet.addModule(url);
      } finally {
        URL.revokeObjectURL(url);
      }
      signal.throwIfAborted();
      if (input) {
        const audio = {
          channelCount: channels,
          sampleRate: rate,
          echoCancellation: voice,
          noiseSuppression: voice,
          autoGainControl: voice,
        };
        if (device) audio.deviceId = { exact: device };
        stream = opts.stream || (await api.acquire(signal, { audio }));
        source = ctx.createMediaStreamSource(stream);
      } else if (device && device !== "default") {
        api.require(ctx.setSinkId);
        await ctx.setSinkId(device);
      }
      signal.throwIfAborted();
      node = new AudioWorkletNode(ctx, "giode-pcm", {
        numberOfInputs: input ? 1 : 0,
        outputChannelCount: [channels],
        processorOptions: { input, channels },
      });
      node.port.onmessage = (e) => {
        if (closed) return;
        if (input) {
          transfer(new Uint8Array(e.data.buffer));
          node.port.postMessage(null);
        } else {
          const block = new Int16Array(512 * channels);
          transfer(new Uint8Array(block.buffer));
          node.port.postMessage(block, [block.buffer]);
        }
      };
      source?.connect(node);
      node.connect(ctx.destination);
      await ctx.resume();
      return { close };
    } catch (e) {
      close();
      throw e;
    }
  };
})();
