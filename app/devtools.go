package app

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/xmhrnx/giode/v2/internal/inspect"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

// All fields except the recording's own lock belong to the shared window
// layout lock. Only the main window feeds the scene and frame timings.
type devTools struct {
	app                                      *App
	window                                   *PortalWindow
	theme                                    *material.Theme
	scene                                    *inspect.Scene
	selected, hover                          string
	picking, profiler, recording             bool
	elementsTab, profilerTab, picker, record widget.Clickable
	tree, history                            widget.List
	rows                                     map[string]*widget.Clickable
	capture                                  frameRecorder
}

func (a *App) openDevTools() *devTools {
	d := &devTools{app: a, theme: material.NewTheme(), scene: new(inspect.Scene), rows: make(map[string]*widget.Clickable)}
	d.tree.Axis = layout.Vertical
	d.history.Axis = layout.Vertical
	d.window = a.OpenPortal(PortalOptions{Title: "Giode DevTools — " + a.cfg.Title, Frame: PortalFrameOS, Size: image.Pt(560, 620), MinSize: image.Pt(380, 320), Background: "#f7f8fa", OnClose: a.window.Invalidate}, func() elements.Element { return elements.Raw(d.layout) })
	a.window.Invalidate()
	return d
}

func (d *devTools) refresh() { d.window.Invalidate(); d.app.window.Invalidate() }

func (d *devTools) node(path string) *inspect.Node {
	for _, n := range d.scene.Nodes {
		if n.Path == path {
			return n
		}
	}
	return nil
}

func (d *devTools) overlay(gtx layout.Context) {
	if d.picking {
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: d, Kinds: pointer.Enter | pointer.Move | pointer.Drag | pointer.Press | pointer.Release | pointer.Leave | pointer.Cancel})
			if !ok {
				break
			}
			p := ev.(pointer.Event)
			d.hover = ""
			if n := d.scene.Hit(p.Position.Round()); n != nil && p.Kind != pointer.Leave && p.Kind != pointer.Cancel {
				d.hover = n.Path
				if p.Kind == pointer.Release {
					d.selected = n.Path
					d.picking = false
					d.hover = ""
					d.refresh()
				}
			}
		}
	}
	path := d.selected
	if d.picking {
		path = d.hover
	}
	if n := d.node(path); n != nil {
		r := n.VisibleBounds()
		paint.FillShape(gtx.Ops, color.NRGBA{R: 37, G: 135, B: 230, A: 46}, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, color.NRGBA{R: 27, G: 104, B: 207, A: 255}, clip.Stroke{Path: clip.Rect(r).Path(), Width: 2}.Op())
	}
	if d.picking {
		c := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
		pointer.CursorCrosshair.Add(gtx.Ops)
		event.Op(gtx.Ops, d)
		c.Pop()
	}
}

func (d *devTools) layout(gtx layout.Context) layout.Dimensions {
	if d.elementsTab.Clicked(gtx) && d.profiler {
		d.profiler = false
		d.recording = false
		d.refresh()
	}
	if d.profilerTab.Clicked(gtx) && !d.profiler {
		d.profiler = true
		d.picking = false
		d.hover = ""
		d.refresh()
	}
	if d.picker.Clicked(gtx) {
		d.picking = !d.picking
		d.hover = ""
		d.refresh()
	}
	if d.record.Clicked(gtx) {
		d.recording = !d.recording
		if d.recording {
			d.capture.reset()
		}
		d.refresh()
	}
	return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Spacing: layout.SpaceEnd}.Layout(gtx,
					layout.Rigid(d.action(&d.elementsTab, "Elements", !d.profiler)),
					layout.Rigid(d.action(&d.profilerTab, "Profiler", d.profiler)))
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if d.profiler {
					return d.profile(gtx)
				}
				return d.inspectView(gtx)
			}))
	})
}

func (d *devTools) action(w *widget.Clickable, label string, active bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		b := material.Button(d.theme, w, label)
		b.TextSize = 14
		if !active {
			b.Background = color.NRGBA{R: 226, G: 231, B: 238, A: 255}
			b.Color = color.NRGBA{R: 32, G: 45, B: 60, A: 255}
		}
		return layout.Inset{Right: 6, Bottom: 6}.Layout(gtx, b.Layout)
	}
}

func (d *devTools) label(size unit.Sp, text string) layout.Widget {
	return material.Label(d.theme, size, text).Layout
}

func (d *devTools) inspectView(gtx layout.Context) layout.Dimensions {
	pick := "Pick element"
	if d.picking {
		pick = "Cancel picker"
	}
	details := "Select a row or pick an element in the app window."
	if n := d.node(d.selected); n != nil {
		r := n.Bounds()
		details = fmt.Sprintf("%s  %s\n%d × %d px at (%d, %d)\n%s", n.Kind, n.Label, r.Dx(), r.Dy(), r.Min.X, r.Min.Y, n.Details)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(d.action(&d.picker, pick, d.picking)),
		layout.Rigid(d.label(14, details)),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return material.List(d.theme, &d.tree).Layout(gtx, len(d.scene.Nodes), func(gtx layout.Context, i int) layout.Dimensions {
				n := d.scene.Nodes[i]
				click := d.rows[n.Path]
				if click == nil {
					click = new(widget.Clickable)
					d.rows[n.Path] = click
				}
				if click.Clicked(gtx) {
					d.selected = n.Path
					d.picking = false
					d.refresh()
				}
				return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if n.Path == d.selected {
						paint.FillShape(gtx.Ops, color.NRGBA{R: 212, G: 230, B: 251, A: 255}, clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(28))}.Op())
					}
					return layout.Inset{Top: 4, Bottom: 4, Left: unit.Dp(8 + min(n.Depth, 16)*14)}.Layout(gtx, d.label(14, n.Kind+"  "+n.Label))
				})
			})
		}))
}

func (d *devTools) profile(gtx layout.Context) layout.Dimensions {
	st := d.capture.stats()
	action := "Record"
	if d.recording {
		action = "Stop recording"
	}
	d.capture.mu.Lock()
	samples := make([]frameSample, d.capture.n)
	for i := range samples {
		samples[i] = d.capture.buf[(d.capture.next-1-i+len(d.capture.buf))%len(d.capture.buf)]
	}
	d.capture.mu.Unlock()
	info := "Record an interaction in the app to measure its frames."
	if st.Frames > 0 {
		info = fmt.Sprintf("%d frames   •   %.1f fps\nBuild    %s\nRender    %s", st.Frames, st.FPS, st.Build, st.Render)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(d.action(&d.record, action, d.recording)), layout.Rigid(d.label(14, info)),
		layout.Rigid(layout.Spacer{Height: 12}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return profileChart(gtx, samples) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return material.List(d.theme, &d.history).Layout(gtx, len(samples), func(gtx layout.Context, i int) layout.Dimensions {
				s := samples[i]
				return layout.Inset{Bottom: 5}.Layout(gtx, d.label(13, fmt.Sprintf("Frame %d     Build %s     Render %s", len(samples)-i, ms(s.build), ms(s.render))))
			})
		}))
}

func (d *devTools) frame(start, built, end time.Time) {
	if d.recording {
		d.capture.add(start, built, end)
	}
	d.window.Invalidate()
}

// profileChart draws the most recent frames, oldest to newest. Bars stack
// build time below render time and use a shared scale for this recording.
func profileChart(gtx layout.Context, samples []frameSample) layout.Dimensions {
	if len(samples) == 0 {
		return layout.Dimensions{}
	}
	dims := image.Pt(gtx.Constraints.Max.X, min(gtx.Dp(76), gtx.Constraints.Max.Y))
	chartHeight := max(0, dims.Y-gtx.Dp(12))
	maxTime := 16 * time.Millisecond
	for _, s := range samples {
		maxTime = max(maxTime, s.build+s.render)
	}
	samples = samples[:min(len(samples), dims.X)]
	for i, s := range samples {
		x0 := (len(samples) - 1 - i) * dims.X / len(samples)
		x1 := (len(samples) - i) * dims.X / len(samples)
		yBuild := chartHeight - int(float64(chartHeight)*float64(s.build)/float64(maxTime))
		yTotal := chartHeight - int(float64(chartHeight)*float64(s.build+s.render)/float64(maxTime))
		paint.FillShape(gtx.Ops, color.NRGBA{R: 37, G: 125, B: 213, A: 255}, clip.Rect(image.Rect(x0, yBuild, x1, chartHeight)).Op())
		paint.FillShape(gtx.Ops, color.NRGBA{R: 33, G: 149, B: 121, A: 255}, clip.Rect(image.Rect(x0, yTotal, x1, yBuild)).Op())
	}
	return layout.Dimensions{Size: dims}
}
