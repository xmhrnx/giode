//go:build js && wasm

package webdom

import (
	"fmt"
	"image"
	stdcolor "image/color"
	"reflect"
	"syscall/js"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Share a single lazily allocated WebGL context. Browsers limit how many
// contexts a page can have. Each widget keeps its own pointer router and
// copies its finished frame to a normal 2D canvas without a readback to Go.
type drawings struct {
	canvas       js.Value
	renderer     gpu.GPU
	slots        []*drawing
	wake         *time.Timer
	inputPending bool
}

type drawing struct {
	node   js.Value
	router input.Router
	ops    op.Ops
}

func (d *drawings) close() {
	if d.wake != nil {
		d.wake.Stop()
	}
	if d.renderer != nil {
		d.renderer.Release()
	}
	*d = drawings{}
}

func (d *drawings) init() error {
	d.canvas = js.Global().Get("document").Call("createElement", "canvas")
	ctx := d.canvas.Call("getContext", "webgl2")
	if ctx.IsNull() {
		ctx = d.canvas.Call("getContext", "webgl")
	}
	if ctx.IsNull() {
		return fmt.Errorf("custom Gio drawing requires WebGL")
	}
	// Gio's public API uses an internal named type with the underlying
	// type js.Value for the browser context. Convert once at initialization.
	api := gpu.OpenGL{}
	field := reflect.ValueOf(&api.Context).Elem()
	field.Set(reflect.ValueOf(ctx).Convert(field.Type()))
	var err error
	d.renderer, err = gpu.New(api)
	return err
}

func (d *drawings) paint(views []Native) error {
	if len(views) == 0 {
		if d.renderer != nil {
			d.close()
		}
		return nil
	}
	if d.renderer == nil {
		if err := d.init(); err != nil {
			return err
		}
	}
	if d.wake != nil {
		d.wake.Stop()
	}
	if len(d.slots) > len(views) {
		clear(d.slots[len(views):])
		d.slots = d.slots[:len(views)]
	}
	window := js.Global()
	doc := window.Get("document")
	scale := window.Get("devicePixelRatio").Float()
	metric := unit.Metric{PxPerDp: float32(scale), PxPerSp: float32(scale)}
	now := time.Now()
	var wake time.Time
	scheduled := false
	for i, view := range views {
		node := doc.Call("querySelector", fmt.Sprintf(`#giode-root canvas[data-g-raw="%d"]`, i))
		if i == len(d.slots) {
			d.slots = append(d.slots, nil)
		}
		if node.IsNull() {
			d.slots[i] = nil
			continue
		}
		slot := d.slots[i]
		if slot == nil || !slot.node.Equal(node) {
			slot = &drawing{node: node}
			d.slots[i] = slot
		}
		parent := node.Get("parentElement")
		width := parent.Get("clientWidth").Float()
		height := parent.Get("clientHeight").Float()
		if width <= 0 {
			width = window.Get("innerWidth").Float()
		}
		if height <= 0 {
			height = window.Get("innerHeight").Float()
		}
		cs := layout.Constraints{Max: image.Pt(int(width*scale), int(height*scale))}
		if parent.Get("id").String() == "giode-root" {
			cs.Min = cs.Max
		}
		slot.ops.Reset()
		gtx := layout.Context{Ops: &slot.ops, Source: slot.router.Source(), Constraints: cs, Metric: metric, Now: now}
		size := cs.Constrain(view.Layout(gtx).Size)
		slot.router.Frame(&slot.ops)
		if at, ok := slot.router.WakeupTime(); ok && (!scheduled || at.Before(wake)) {
			wake, scheduled = at, true
		}
		if node.Get("width").Int() != size.X || node.Get("height").Int() != size.Y {
			node.Set("width", size.X)
			node.Set("height", size.Y)
		}
		style := node.Get("style")
		style.Set("width", fmt.Sprintf("%gpx", float64(size.X)/scale))
		style.Set("height", fmt.Sprintf("%gpx", float64(size.Y)/scale))
		if size.X <= 0 || size.Y <= 0 {
			continue
		}
		if d.canvas.Get("width").Int() != size.X {
			d.canvas.Set("width", size.X)
		}
		if d.canvas.Get("height").Int() != size.Y {
			d.canvas.Set("height", size.Y)
		}
		d.renderer.Clear(stdcolor.NRGBA{})
		if err := d.renderer.Frame(&slot.ops, gpu.OpenGLRenderTarget{}, size); err != nil {
			return err
		}
		ctx := node.Call("getContext", "2d")
		ctx.Call("clearRect", 0, 0, size.X, size.Y)
		ctx.Call("drawImage", d.canvas, 0, 0)
	}
	// Layout processes pointer events after the enclosing view was built.
	// Give DOM siblings a chance to read any changed widget state.
	if d.inputPending {
		d.inputPending = false
		Invalidate()
	}
	if scheduled {
		if wake.After(now) {
			d.wake = time.AfterFunc(time.Until(wake), Invalidate)
		} else {
			Invalidate()
		}
	}
	return nil
}

func (d *drawings) event(e js.Value) {
	node := e.Get("target")
	var slot *drawing
	for _, s := range d.slots {
		if s != nil && s.node.Equal(node) {
			slot = s
			break
		}
	}
	if slot == nil {
		return
	}
	ev := pointer.Event{Source: pointer.Mouse, PointerID: pointer.ID(e.Get("pointerId").Int()), Buttons: pointer.Buttons(e.Get("buttons").Int()), Time: time.Duration(e.Get("timeStamp").Float() * float64(time.Millisecond))}
	if e.Get("pointerType").String() == "touch" {
		ev.Source = pointer.Touch
	}
	scale := float32(js.Global().Get("devicePixelRatio").Float())
	ev.Position = f32.Pt(float32(e.Get("offsetX").Float())*scale, float32(e.Get("offsetY").Float())*scale)
	switch e.Get("type").String() {
	case "pointerdown":
		ev.Kind = pointer.Press
	case "pointerup":
		ev.Kind = pointer.Release
	case "pointermove":
		ev.Kind = pointer.Move
	case "pointerleave":
		ev.Kind = pointer.Move
		ev.Position = f32.Pt(-1, -1)
	default:
		ev.Kind = pointer.Cancel
	}
	slot.router.Queue(ev)
	d.inputPending = true
	Invalidate()
}
