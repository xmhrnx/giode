package ui

import (
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2/ui/components/kit"

	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/elements/dnd"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"github.com/xmhrnx/giode/v2/ui/state"
)

// Frame lays out one frame of view into gtx the way App does, for a
// custom host (a GLFW window, an embedded view): it starts the frame,
// records the window size and metric, lays the view out, draws the
// portals (menus, tooltips, toasts), delivers the Back key and then the
// keys nothing took to OnKey handlers, runs the
// after-layout callbacks and ends the frame, sweeping keyed state and
// memos no longer used. gtx's constraints are the window's size.
//
// It reports whether another frame is needed right away (a layout
// changed after the fact); the host should then redraw. Animations ask
// for frames through gtx as usual (op.InvalidateCmd, the router's
// wakeup time), and State changes and toasts shown from other
// goroutines through the function given to SetInvalidator.
//
// The host fills the background, hands gtx.Ops to its GPU renderer and
// runs its input router, as in docs/low-level.md.
func Frame(gtx layout.Context, view Element) (needsAnotherFrame bool) {
	elements.BeginFrame()
	defer elements.EndFrame()
	elements.SetWindowSize(gtx.Constraints.Max)
	elements.SetMetric(gtx.Metric)
	if gtx.Locale == (system.Locale{}) {
		gtx.Locale = system.Locale{Language: i18n.Locale(), Direction: i18n.Direction()}
	}
	// Presses first: focus they give this frame shows no focus ring.
	drainPresses(gtx)
	if view != nil {
		view.Layout(gtx)
	}
	// The context menus elements opened (see Contextual), drawn through
	// portals.
	elements.DrainContextMenus(gtx)
	elements.DrainPortals(gtx)
	// The drag in progress: its preview goes over everything.
	dnd.Drain(gtx)
	keepReleases(gtx)
	elements.DispatchBack(gtx)
	// Last, so app shortcuts get only the keys nothing else took.
	elements.DispatchKeys(gtx)
	return elements.RunAfterLayout()
}

// SetInvalidator registers fn, which wakes the host's loop for a new
// frame. It's called from any goroutine: when a State changes, a toast
// is shown from a background goroutine, or anything else outside a
// frame needs a redraw. App sets its own; a custom host sets one that
// wakes its event loop (glfw.PostEmptyEvent, a channel).
func SetInvalidator(fn func()) {
	state.SetInvalidator(fn)
}

// releases is the tag of keepReleases' window-wide listener.
var releases int

// keepReleases gives every pointer release a handler: a whole-window,
// pass-through listener, after everything else. Gio keeps an event
// only when some handler receives it; a release nobody receives (on
// empty space) is folded into the router's state, and when a command
// runs during a frame (a caret blink) Gio replays the kept events - the
// press without its release - and believes the button is still held,
// so the next press reaches no widget. App has its own such listener.
func keepReleases(gtx layout.Context) {
	ps := pointer.PassOp{}.Push(gtx.Ops)
	cl := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	event.Op(gtx.Ops, &releases)
	cl.Pop()
	ps.Pop()
}

// drainPresses reads the window-wide listener's presses and releases
// (see keepReleases), noting presses for focus rings (kit.FocusVisible).
func drainPresses(gtx layout.Context) {
	for {
		ev, ok := gtx.Source.Event(pointer.Filter{Target: &releases, Kinds: pointer.Press | pointer.Release})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press {
			// Focus that follows comes from the pointer: no focus ring.
			kit.NotePress(e.Source == pointer.Touch)
		}
	}
}
