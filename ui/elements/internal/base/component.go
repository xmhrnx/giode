package base

import (
	"context"
	"fmt"

	"gioui.org/layout"
	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

// ComponentElement scopes work to the lifetime of a keyed view.
type ComponentElement struct {
	key     any
	view    func() Element
	mount   func(context.Context)
	update  func()
	unmount func()
}
type lifetime struct {
	alive   uint64
	cancel  context.CancelFunc
	unmount func()
}

var components = map[any]*lifetime{}

// Component wraps a view. Use a comparable key unique within the frame.
func Component(key any, view func() Element) *ComponentElement {
	return &ComponentElement{key: key, view: view}
}
func (c *ComponentElement) OnMount(fn func(context.Context)) *ComponentElement {
	c.mount = fn
	return c
}
func (c *ComponentElement) OnUpdate(fn func()) *ComponentElement  { c.update = fn; return c }
func (c *ComponentElement) OnUnmount(fn func()) *ComponentElement { c.unmount = fn; return c }
func (c *ComponentElement) render() Element {
	l := components[c.key]
	if l == nil {
		ctx, cancel := context.WithCancel(context.Background())
		l = &lifetime{cancel: cancel}
		components[c.key] = l
		if c.mount != nil {
			c.mount(ctx)
		}
	} else if l.alive != frameNumber && c.update != nil {
		c.update()
	}
	l.alive, l.unmount = frameNumber, c.unmount
	retainKeyed(func() { l.alive = frameNumber })
	return c.view()
}
func (c *ComponentElement) Layout(gtx layout.Context) layout.Dimensions {
	if Measuring() {
		return c.view().Layout(gtx)
	}
	return c.render().Layout(gtx)
}
func (c *ComponentElement) WebNode() dom.Node {
	return dom.El("div", dom.Attrs{"style": "display:contents", "data-g-key": fmt.Sprint(c.key)}, c.render())
}

func sweepComponents(all bool) {
	for k, l := range components {
		if all || l.alive != frameNumber {
			delete(components, k)
			l.cancel()
			if l.unmount != nil {
				l.unmount()
			}
		}
	}
}

// UnmountAll releases remaining components when their host stops.
func UnmountAll() { sweepComponents(true) }
