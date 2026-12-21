package media

import (
	"context"
	"errors"
	"image"
	"syscall/js"
	"time"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

type webPlayer struct {
	player, video js.Value
	frame, event  js.Func
}

func newEngine(ctx context.Context, p *Player, src string) (engine, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	w := &webPlayer{}
	w.frame = browser.FrameCallback(func(img *image.RGBA) { p.surface.Push(img) })
	w.event = js.FuncOf(func(_ js.Value, args []js.Value) any {
		switch args[0].String() {
		case "ready":
			p.ready(time.Duration(args[1].Float()*1e9), image.Pt(args[2].Int(), args[3].Int()))
		case "duration":
			p.setDuration(time.Duration(args[1].Float() * 1e9))
		case "ended":
			go p.ended()
		case "error":
			go p.failed(errors.New(args[1].String()))
		}
		return nil
	})
	v, err := browser.Call("player", src, w.event, w.frame)
	if err != nil {
		w.event.Release()
		w.frame.Release()
		return nil, err
	}
	w.player, w.video = v, v.Get("v")
	return w, nil
}

func (w *webPlayer) play()                { w.player.Call("play") }
func (w *webPlayer) pause()               { w.video.Call("pause") }
func (w *webPlayer) seek(d time.Duration) { w.video.Set("currentTime", d.Seconds()) }
func (w *webPlayer) setRate(r float64)    { w.video.Set("playbackRate", max(.0625, min(16, r))) }
func (w *webPlayer) setVolume(v float64) {
	w.video.Set("volume", max(0, min(1, v)))
	w.video.Set("muted", v == 0)
}

func (w *webPlayer) position() time.Duration {
	return time.Duration(w.video.Get("currentTime").Float() * 1e9)
}

func (w *webPlayer) close() { w.player.Call("close"); w.event.Release(); w.frame.Release() }
