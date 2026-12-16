// Package webview embeds the platform browser in a Giode app window.
// Import it only in apps that need a browser. In GOX use <webview url="..."/>.
// Native browser surfaces sit above the GPU canvas.
package webview

import (
	"errors"
	"net/url"
	"strings"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/elements/box"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// View reserves a rectangle for one native browser. It can be rebuilt each frame.
type View struct {
	*box.BoxElement
	key                string
	source             document
	controller         *Controller
	onLoad, onNavigate func(string)
	onError            func(error)
}

type document struct {
	html  bool
	value string
}

// New creates an empty view. Give it a URL or HTML before laying it out.
func New(style ...styles.Styles) *View {
	var st styles.Styles
	if len(style) > 0 {
		st = style[0]
	}
	v := &View{}
	v.BoxElement = box.Box(st, elements.Raw(func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		if elements.IsUnbounded(size.X) {
			size.X = gtx.Dp(320)
		}
		if elements.IsUnbounded(size.Y) {
			size.Y = gtx.Dp(240)
		}
		size = gtx.Constraints.Constrain(size)
		if !elements.Measuring() && current != nil && st.Visibility != properties.VisibilityHidden {
			kit.MarkLive()
			p := &placement{view: v, size: size, scale: gtx.Metric.PxPerDp, clip: elements.CurrentVisibleClip()}
			elements.TrackPosition(&p.origin)
			current.pending = append(current.pending, p)
		}
		return layout.Dimensions{Size: size}
	}))
	return v
}

// Key preserves browser identity when views are reordered. Use a unique key per window.
func (v *View) Key(key string) *View { v.key = key; return v }

// URL selects an absolute HTTP or HTTPS address. Unchanged values preserve in-page navigation.
func (v *View) URL(address string) *View { v.source = document{value: address}; return v }

// HTML selects a complete HTML document, including any inline scripts.
// Only pass trusted content. The last URL or HTML setting wins.
func (v *View) HTML(html string) *View { v.source = document{html: true, value: html}; return v }

// Controller attaches a controller for the lifetime of the mounted browser.
func (v *View) Controller(c *Controller) *View { v.controller = c; return v }

// OnLoad runs on the Giode UI goroutine when a page finishes loading.
func (v *View) OnLoad(f func(string)) *View { v.onLoad = f; return v }

// OnNavigate observes a navigation. The callback does not cancel it.
func (v *View) OnNavigate(f func(string)) *View { v.onNavigate = f; return v }

// OnError receives setup, navigation and command errors on the UI goroutine.
func (v *View) OnError(f func(error)) *View { v.onError = f; return v }

func (d document) validate() error {
	if strings.IndexByte(d.value, 0) >= 0 {
		return errors.New("webview: source contains a NUL byte")
	}
	if d.html || d.value == "" {
		return nil
	}
	u, err := url.Parse(d.value)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New("webview: expected an absolute HTTP or HTTPS URL")
	}
	return nil
}

// Controller controls one browser. Keep it outside the view function and
// call its methods from UI callbacks or App.Post. Its zero value is ready.
type Controller struct{ slot *slot }

// ErrDetached indicates that a controller has no mounted view.
var ErrDetached = errors.New("webview: controller is detached")

// Back visits the previous history entry.
func (c *Controller) Back() error { return c.send(back) }

// Forward visits the next history entry.
func (c *Controller) Forward() error { return c.send(forward) }

// Reload reloads the current page.
func (c *Controller) Reload() error { return c.send(reload) }

// Stop cancels the current load.
func (c *Controller) Stop() error { return c.send(stop) }

func (c *Controller) send(op action) error {
	if c.slot == nil || c.slot.driver == nil {
		return ErrDetached
	}
	return c.slot.driver.command(op, "")
}
