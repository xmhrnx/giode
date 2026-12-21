// Package uitest lays out real Giode frames, drives pointer events and reads
// their accessibility trees. Use one harness at a time on the test goroutine.
package uitest

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

type Harness struct {
	View   func() ui.Element
	Size   image.Point
	Scale  float32
	Now    time.Time
	Nodes  []elements.SemanticNode
	router input.Router
	ops    op.Ops
}

func New(size image.Point, view func() ui.Element) *Harness {
	h := &Harness{Size: size, Scale: 1, View: view, Now: time.Unix(1, 0)}
	h.Frame()
	return h
}
func (h *Harness) Close() { elements.UnmountAll() }
func (h *Harness) Frame() {
	h.ops.Reset()
	h.Now = h.Now.Add(time.Second / 60)
	elements.BeginSemantics()
	gtx := layout.Context{Ops: &h.ops, Source: h.router.Source(), Now: h.Now, Constraints: layout.Exact(h.Size), Metric: unit.Metric{PxPerDp: h.Scale, PxPerSp: h.Scale}}
	ui.Frame(gtx, h.View())
	h.Nodes = elements.EndSemantics()
	h.router.Frame(&h.ops)
}
func (h *Harness) Resize(size image.Point) { h.Size = size; h.Frame() }
func (h *Harness) Find(kind elements.SemanticKind, label string) (elements.SemanticNode, error) {
	for _, n := range h.Nodes {
		if (kind == "" || n.Kind == kind) && label == n.Label {
			return n, nil
		}
	}
	return elements.SemanticNode{}, fmt.Errorf("uitest: no %s with label %q", kind, label)
}
func (h *Harness) Click(label string) error {
	n, err := h.Find("", label)
	if err != nil {
		return err
	}
	if n.Disabled {
		return errors.New("uitest: disabled")
	}
	r := n.Bounds.Intersect(image.Rectangle{Max: h.Size})
	if r.Empty() {
		return errors.New("uitest: offscreen")
	}
	h.Tap(r.Min.Add(r.Size().Div(2)))
	return nil
}
func (h *Harness) Tap(at image.Point) {
	for _, kind := range []pointer.Kind{pointer.Move, pointer.Press, pointer.Release} {
		ev := pointer.Event{Kind: kind, Position: f32.Pt(float32(at.X), float32(at.Y)), Source: pointer.Mouse}
		if kind == pointer.Press {
			ev.Buttons = pointer.ButtonPrimary
		}
		h.router.Queue(ev)
		h.Frame()
	}
	h.Frame()
}

// Compare reports differing pixels, ignoring channel changes within tolerance.
func Compare(got, want image.Image, tolerance uint8) error {
	if got.Bounds() != want.Bounds() {
		return fmt.Errorf("bounds %v, want %v", got.Bounds(), want.Bounds())
	}
	var mismatch int
	for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
		for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
			a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
			diff := func(a, b uint8) uint8 { return max(a, b) - min(a, b) }
			if max(diff(a.R, b.R), diff(a.G, b.G), diff(a.B, b.B), diff(a.A, b.A)) > tolerance {
				mismatch++
			}
		}
	}
	if mismatch > 0 {
		return fmt.Errorf("%d different pixels", mismatch)
	}
	return nil
}
