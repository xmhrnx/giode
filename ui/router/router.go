package router

import (
	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/xmhrnx/giode/v2/ui/elements"
)

// Router is a stateful navigator. Create it once with New and lay it
// out every frame; it renders the active route's view.
type Router struct {
	waitingHash string
	routes      []Route
	guard       func(from, to string) bool
	syncPath    func(string)
	browser     bool
	local       bool
	path        string
	history     []string
	notFound    View

	linkClicks map[string]*widget.Clickable
}

// New returns a Router with the given routes. The first route is
// shown initially.
func New(routes ...Route) *Router {
	r := &Router{
		routes:     flatten("", routes),
		linkClicks: make(map[string]*widget.Clickable),
	}
	if len(r.routes) > 0 {
		r.path = r.routes[0].Path
	}
	return r
}

// NotFound sets the view rendered for unknown paths. It returns r for
// chaining.
func (r *Router) NotFound(v View) *Router {
	r.notFound = v
	return r
}

// Current returns the active path.
func (r *Router) Current() string {
	return r.path
}

// Navigate switches to path, replacing the current entry in the
// history.
func (r *Router) Navigate(path string) {
	if !r.allowed(path) {
		return
	}
	r.path = path
	r.write("replace")
}

// Push navigates to path, pushing the current path onto the history
// stack so Back returns to it.
func (r *Router) Push(path string) {
	if !r.allowed(path) {
		return
	}
	r.history = append(r.history, r.path)
	r.path = path
	r.write("push")
}

// Back pops the history stack. It reports whether there was anywhere
// to go back to.
func (r *Router) Back() bool {
	if len(r.history) == 0 || !r.allowed(r.history[len(r.history)-1]) {
		return false
	}
	r.path = r.history[len(r.history)-1]
	r.history = r.history[:len(r.history)-1]
	r.write("back")
	return true
}

// view returns the view for a path.
func (r *Router) view(path string) View {
	if v, _, ok := r.match(path); ok {
		return v
	}
	return r.notFound
}

// Layout renders the active route's view. While there is history to
// go back to, the system Back button (Android) pops it - see
// elements.HandleBack.
func (r *Router) Layout(gtx layout.Context) layout.Dimensions {
	if len(r.history) > 0 {
		elements.HandleBack(func() { r.Back() })
	}
	v := r.view(r.path)
	if v == nil {
		return layout.Dimensions{}
	}
	return v().Layout(gtx)
}

// History returns a copy of the back stack, oldest first.
func (r *Router) History() []string { return append([]string(nil), r.history...) }

// Restore reinstates saved history and location before first render.
func (r *Router) Restore(path string, history []string) {
	if path != r.path && !r.allowed(path) {
		return
	}
	r.path = path
	r.history = append([]string(nil), history...)
	r.write("replace")
}
