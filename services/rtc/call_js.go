package rtc

import (
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/draw"
	"strings"
	"syscall/js"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/media/video"
)

// ErrUnsupported indicates a missing browser capability.
var ErrUnsupported = giode.ErrNotSupported

// Call wraps the browser's peer connection. Browser codecs handle negotiation,
// encoding and decoding. The PCM boundary stays at 48 kHz mono.
type Call struct {
	peer         js.Value
	remote       *video.Surface
	event, frame js.Func
	since        time.Time
	channels     map[*DataChannel]struct{}
}

func New(ctx context.Context, app *giode.App, cfg Config) (*Call, error) {
	servers := make([]any, len(cfg.ICEServers))
	for i, s := range cfg.ICEServers {
		urls := make([]any, len(s.URLs))
		for j, u := range s.URLs {
			urls[j] = u
		}
		servers[i] = map[string]any{"urls": urls, "username": s.Username, "credential": s.Credential}
	}
	config := map[string]any{"iceServers": servers}
	if cfg.RelayOnly {
		config["iceTransportPolicy"] = "relay"
	}
	if cfg.VideoFPS <= 0 {
		cfg.VideoFPS = 30
	}
	audio := make([]any, len(cfg.AudioCodecs))
	for i, a := range cfg.AudioCodecs {
		audio[i] = strings.ToLower(a.MimeType())
	}
	videos := make([]any, len(cfg.VideoCodecs))
	for i, v := range cfg.VideoCodecs {
		videos[i] = strings.ToLower(v.MimeType())
	}
	opts := map[string]any{
		"config": config, "trickle": cfg.OnCandidate != nil, "microphone": cfg.Microphone, "device": cfg.MicrophoneDevice,
		"audio": cfg.SendAudio, "speaker": cfg.Speaker, "receiveAudio": cfg.OnRemoteAudio != nil, "audioTypes": audio,
		"video": cfg.SendVideo, "fps": cfg.VideoFPS, "videoTypes": videos,
	}
	c := &Call{remote: video.NewSurface(app), channels: make(map[*DataChannel]struct{})}
	c.frame = browser.FrameCallback(func(img *image.RGBA) { c.remote.Push(img) })
	c.event = js.FuncOf(func(_ js.Value, args []js.Value) any {
		v := args[1]
		switch args[0].String() {
		case "state":
			s := state(v.String())
			if s == StateConnected && c.since.IsZero() {
				c.since = time.Now()
			}
			if cfg.OnState != nil {
				go cfg.OnState(s)
			}
			if app != nil {
				app.Invalidate()
			}
		case "candidate":
			go cfg.OnCandidate(v.String())
		case "channel":
			if cfg.OnDataChannel != nil {
				go cfg.OnDataChannel(c.channel(v))
			} else {
				v.Call("close")
			}
		case "audio":
			b := browser.Copy(v)
			samples := make([]int16, len(b)/2)
			for i := range samples {
				samples[i] = int16(binary.LittleEndian.Uint16(b[2*i:]))
			}
			go cfg.OnRemoteAudio(samples, 48000)
		}
		return nil
	})
	var err error
	c.peer, err = browser.Await(ctx, "peer", opts, c.event, c.frame)
	if err != nil {
		c.frame.Release()
		c.event.Release()
		return nil, err
	}
	return c, nil
}

func (c *Call) description(ctx context.Context, offer any) (string, error) {
	v, err := browser.Await(ctx, "description", c.peer, offer)
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

func (c *Call) Offer(ctx context.Context) (string, error) { return c.description(ctx, nil) }
func (c *Call) Answer(ctx context.Context, offer string) (string, error) {
	return c.description(ctx, offer)
}

func (c *Call) Accept(answer string) error {
	_, err := browser.Await(context.Background(), "remote", c.peer, "answer", answer)
	return err
}

func (c *Call) AddCandidate(candidate string) error {
	_, err := browser.Await(context.Background(), "candidate", c.peer, candidate)
	return err
}

func state(s string) State {
	for i := StateNew; i <= StateClosed; i++ {
		if i.String() == s {
			return i
		}
	}
	return StateNew
}

func (c *Call) State() State { return state(c.peer.Get("pc").Get("connectionState").String()) }
func (c *Call) Stats() Stats {
	p := c.peer
	return Stats{AudioSent: p.Get("audioSent").Int(), AudioReceived: p.Get("audioReceived").Int(),
		VideoSent: p.Get("videoSent").Int(), VideoReceived: p.Get("videoReceived").Int(), RemoteLevel: p.Get("level").Float(), Since: c.since}
}

func (c *Call) SetMuted(m bool) {
	c.peer.Set("muted", m)
	if t := c.peer.Get("track"); t.Truthy() {
		t.Set("enabled", !m)
	}
}

func (c *Call) Muted() bool                 { return c.peer.Get("muted").Bool() }
func (c *Call) RemoteVideo() *video.Surface { return c.remote }
func (c *Call) AudioCodec() string          { return c.peer.Get("codec").String() }
func (c *Call) AudioSampleRate() int {
	if c.peer.Get("track").Truthy() {
		return 48000
	}
	return 0
}

func (c *Call) WriteAudio(pcm []int16) error {
	if c.channels == nil || !c.peer.Get("audio").Truthy() {
		return errors.New("rtc: the call doesn't accept audio")
	}
	if len(pcm) == 0 {
		return nil
	}
	b := make([]byte, 2*len(pcm))
	for i, v := range pcm {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(v))
	}
	_, err := browser.Call("rtcAudio", c.peer, browser.Bytes(b))
	return err
}

func (c *Call) SendVideo(img *image.RGBA) error {
	if c.channels == nil || !c.peer.Get("canvas").Truthy() {
		return errors.New("rtc: the call doesn't send video")
	}
	if img == nil || img.Rect.Empty() {
		return errors.New("rtc: empty frame")
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if img.Stride != 4*w {
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Rect, img, img.Rect.Min, draw.Src)
		img = dst
	}
	_, err := browser.Call("rtcVideo", c.peer, browser.Bytes(img.Pix[:4*w*h]), w, h)
	return err
}

func (c *Call) OpenDataChannel(label string, ordered bool) (*DataChannel, error) {
	v, err := browser.Call("openChannel", c.peer, label, ordered)
	if err != nil {
		return nil, err
	}
	return c.channel(v), nil
}

func (c *Call) Close() {
	if c.channels == nil {
		return
	}
	c.peer.Call("close")
	for d := range c.channels {
		d.detach()
	}
	c.channels = nil
	c.frame.Release()
	c.event.Release()
}

type DataChannel struct {
	call        *Call
	dc          js.Value
	event       js.Func
	open, close func()
	message     func([]byte, bool)
}

func (c *Call) channel(v js.Value) *DataChannel {
	d := &DataChannel{call: c, dc: v}
	c.channels[d] = struct{}{}
	v.Set("binaryType", "arraybuffer")
	d.event = js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		switch e.Get("type").String() {
		case "open":
			d.opened()
		case "close":
			d.detach()
		case "message":
			if d.message == nil {
				break
			}
			value := e.Get("data")
			if value.Type() == js.TypeString {
				go d.message([]byte(value.String()), true)
			} else {
				go d.message(browser.Copy(js.Global().Get("Uint8Array").New(value)), false)
			}
		}
		return nil
	})
	for _, name := range []string{"onopen", "onmessage", "onclose"} {
		v.Set(name, d.event)
	}
	return d
}

func (d *DataChannel) detach() {
	if _, ok := d.call.channels[d]; !ok {
		return
	}
	delete(d.call.channels, d)
	for _, name := range []string{"onopen", "onmessage", "onclose"} {
		d.dc.Set(name, nil)
	}
	d.event.Release()
	if d.close != nil {
		go d.close()
	}
}

func (d *DataChannel) Label() string { return d.dc.Get("label").String() }
func (d *DataChannel) Send(b []byte) error {
	_, err := browser.Call("send", d.dc, browser.Bytes(b))
	return err
}

func (d *DataChannel) SendText(s string) error { _, err := browser.Call("send", d.dc, s); return err }
func (d *DataChannel) opened() {
	if fn := d.open; fn != nil {
		d.open = nil
		go fn()
	}
}

func (d *DataChannel) OnOpen(fn func()) {
	d.open = fn
	if d.dc.Get("readyState").String() == "open" {
		d.opened()
	}
}

func (d *DataChannel) OnClose(fn func())               { d.close = fn }
func (d *DataChannel) OnMessage(fn func([]byte, bool)) { d.message = fn }
func (d *DataChannel) Close() error                    { d.dc.Call("close"); return nil }
