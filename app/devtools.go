package app

import (
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/xmhrnx/giode/v2/internal/inspect"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

// All fields except the recording's own lock belong to the shared window
// layout lock. Only the main window feeds the scene and frame timings.
type devTools struct {
	frameNumber                              int
	app                                      *App
	window                                   *PortalWindow
	theme                                    *material.Theme
	scene                                    *inspect.Scene
	selected, hover                          string
	picking, profiler, recording             bool
	elementsTab, profilerTab, picker, record widget.Clickable
	tree, history, details                   widget.List
	folded                                   map[string]bool
	reveal                                   bool
	rows                                     map[string]*toolRow
	capture                                  frameRecorder
}

func (a *App) openDevTools() *devTools {
	d := &devTools{app: a, theme: material.NewTheme(), scene: new(inspect.Scene), folded: make(map[string]bool), rows: make(map[string]*toolRow)}
	d.theme.Face = "system-ui, sans-serif"
	d.theme.Fg = toolMuted
	d.tree.Axis = layout.Vertical
	d.history.Axis = layout.Vertical
	d.details.Axis = layout.Vertical
	d.window = a.OpenPortal(PortalOptions{Title: "Giode DevTools — " + a.cfg.Title, Frame: PortalFrameOS, Size: image.Pt(880, 600), MinSize: image.Pt(380, 380), Background: "#ffffff", OnClose: a.window.Invalidate}, func() elements.Element { return elements.Raw(d.layout) })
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
					d.details.ScrollTo(0)
					d.reveal = true
					for ancestor := n.Path; strings.Contains(ancestor, "/"); {
						ancestor = ancestor[:strings.LastIndexByte(ancestor, '/')]
						delete(d.folded, ancestor)
					}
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
			d.frameNumber = 0
			d.history.ScrollTo(0)
		}
		d.refresh()
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(d.toolbar), layout.Rigid(toolDivider),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if d.profiler {
				return d.profile(gtx)
			}
			return d.inspectView(gtx)
		}))
}

func (d *devTools) frame(start, built, end time.Time) {
	if d.recording {
		d.frameNumber++
		d.capture.add(start, built, end)
	}
	d.window.Invalidate()
}
