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

	"github.com/xmhrnx/giode/v2/devtools/profile"
	"github.com/xmhrnx/giode/v2/internal/inspect"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

// DevTools is the desktop inspector model shared with the CLI's GOX view.
// Both windows access it under the app frame lock.
type DevTools struct {
	app                                  *App
	window                               *PortalWindow
	scene                                *inspect.Scene
	hover                                string
	Selected                             string
	Picking, Reveal, Profiler, Recording bool
	Folded                               map[string]bool
	Calls                                *profile.Recording
	FrameNumber                          int
	capture                              frameRecorder
	stopRefresh                          chan struct{}
}

// RegisterDevTools connects the GOX view compiled alongside the main package
// by giode dev. Ordinary builds do not include that view.
func RegisterDevTools(view func(*DevTools) func() elements.Element) { devView = view }

var devView func(*DevTools) func() elements.Element

func (a *App) openDevTools() *DevTools {
	d := &DevTools{app: a, scene: new(inspect.Scene), Folded: make(map[string]bool)}
	d.window = a.OpenPortal(PortalOptions{
		Title: "Giode DevTools — " + a.cfg.Title, Frame: PortalFrameOS,
		Size: image.Pt(940, 640), MinSize: image.Pt(410, 490), Background: "#ffffff",
		OnClose: func() { d.stop(); a.window.Invalidate() },
	}, devView(d))
	a.window.Invalidate()
	return d
}

// Refresh invalidates the app highlight and the tools window.
func (d *DevTools) Refresh() { d.window.Invalidate(); d.app.window.Invalidate() }

// DevNode is a component in the captured view hierarchy.
type DevNode = inspect.Node

// DevProperty is a named detail of an inspected component.
type DevProperty = inspect.Property

// Nodes returns the captured tree in layout order.
func (d *DevTools) Nodes() []*DevNode { return d.scene.Nodes }

// Node finds a component by its tree path.
func (d *DevTools) Node(path string) *DevNode {
	for _, n := range d.scene.Nodes {
		if n.Path == path {
			return n
		}
	}
	return nil
}

// Select highlights a component and opens its ancestors.
func (d *DevTools) Select(path string) {
	d.Selected = path
	for ancestor := path; strings.Contains(ancestor, "/"); {
		ancestor = ancestor[:strings.LastIndexByte(ancestor, '/')]
		delete(d.Folded, ancestor)
	}
	d.Picking = false
	d.hover = ""
	d.Refresh()
}

// TogglePicker starts or cancels pointer selection in the app window.
func (d *DevTools) TogglePicker() {
	d.Picking = !d.Picking
	d.hover = ""
	d.Refresh()
}

// ShowProfiler switches between the profiler and the inspector.
func (d *DevTools) ShowProfiler(show bool) {
	d.Profiler = show
	if !show {
		d.stop()
	}
	d.Picking = false
	d.hover = ""
	d.Refresh()
}

// ToggleRecording starts a fresh session or freezes the current capture.
func (d *DevTools) ToggleRecording() {
	if d.Recording {
		d.stop()
	} else {
		d.capture.reset()
		d.FrameNumber = 0
		d.Calls = profile.Start()
		d.Recording = true
		// Background work may run without producing any app frames.
		d.stopRefresh = make(chan struct{})
		go func(stop <-chan struct{}) {
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					if d.window.Closed() {
						return
					}
					d.window.Invalidate()
				}
			}
		}(d.stopRefresh)
	}
	d.Refresh()
}

func (d *DevTools) stop() {
	if d.Recording {
		d.Calls.Stop()
		close(d.stopRefresh)
		d.Recording = false
	}
}

func (d *DevTools) frame(start, built, end time.Time) {
	if d.Recording {
		d.FrameNumber++
		d.capture.add(start, built, end)
	}
	d.window.Invalidate()
}

// DevFrame holds both phases of one recorded frame.
type DevFrame struct{ Build, Render time.Duration }

// Frames returns frame statistics and the newest samples first.
func (d *DevTools) Frames() (FrameStats, []DevFrame) {
	st := d.capture.stats()
	r := &d.capture
	r.mu.Lock()
	defer r.mu.Unlock()
	frames := make([]DevFrame, r.n)
	for i := range frames {
		sample := r.buf[(r.next-1-i+len(r.buf))%len(r.buf)]
		frames[i] = DevFrame{sample.build, sample.render}
	}
	return st, frames
}

func (d *DevTools) overlay(gtx layout.Context) {
	if d.Picking {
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
					d.Select(n.Path)
					d.Reveal = true
				}
			}
		}
	}
	path := d.Selected
	if d.Picking {
		path = d.hover
	}
	if n := d.Node(path); n != nil {
		r := n.VisibleBounds()
		paint.FillShape(gtx.Ops, color.NRGBA{R: 37, G: 135, B: 230, A: 46}, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, color.NRGBA{R: 27, G: 104, B: 207, A: 255}, clip.Stroke{Path: clip.Rect(r).Path(), Width: 2}.Op())
	}
	if d.Picking {
		c := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
		pointer.CursorCrosshair.Add(gtx.Ops)
		event.Op(gtx.Ops, d)
		c.Pop()
	}
}
