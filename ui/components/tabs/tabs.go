// Package tabs provides a stateful tab bar with per-tab views.
package tabs

import (
	"gioui.org/widget"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

var (
	defaultActive     = "theme.primary"
	defaultText       = "theme.muted"
	defaultActiveText = "theme.text"
)

// Tab is one tab: its label and the view shown while selected.
type Tab struct {
	Label string
	View  func() elements.Element
}

// Tabs is a stateful tab bar. Create it once with New and lay it out
// every frame; only the selected tab's view is built.
type Tabs struct {
	// Contextual gives it a context menu (Context).
	elements.Contextual

	tabs     []Tab
	selected int
	clicks   []*widget.Clickable
	onChange func(index int)
	st       styles.Styles
}

// New returns a Tabs with the given styles and tabs: Color is the
// active indicator and BorderColor is the active text.
func New(st styles.Styles, tabs ...Tab) *Tabs {
	t := &Tabs{tabs: tabs, st: st}
	for range tabs {
		t.clicks = append(t.clicks, new(widget.Clickable))
	}
	return t
}

// Add appends a tab. It returns t for chaining.
func (t *Tabs) Add(tab Tab) *Tabs {
	t.tabs = append(t.tabs, tab)
	t.clicks = append(t.clicks, new(widget.Clickable))
	return t
}

// Remove takes away the tab at index i; the selection stays on the same
// tab, or moves to its neighbour when it was the one removed (without
// invoking OnChange).
func (t *Tabs) Remove(i int) {
	if i < 0 || i >= len(t.tabs) {
		return
	}
	t.tabs = append(t.tabs[:i], t.tabs[i+1:]...)
	t.clicks = append(t.clicks[:i], t.clicks[i+1:]...)
	if t.selected > i || t.selected >= len(t.tabs) {
		t.selected = max(t.selected-1, 0)
	}
}

// SetLabel renames the tab at index i.
func (t *Tabs) SetLabel(i int, label string) {
	if i >= 0 && i < len(t.tabs) {
		t.tabs[i].Label = label
	}
}

// SetTabs replaces the tabs, keeping the selected index when it's still
// there.
func (t *Tabs) SetTabs(tabs ...Tab) {
	t.tabs = tabs
	for len(t.clicks) < len(tabs) {
		t.clicks = append(t.clicks, new(widget.Clickable))
	}
	t.clicks = t.clicks[:len(tabs)]
	if t.selected >= len(tabs) {
		t.selected = max(len(tabs)-1, 0)
	}
}

// Len returns the number of tabs.
func (t *Tabs) Len() int {
	return len(t.tabs)
}

// Selected returns the index of the active tab.
func (t *Tabs) Selected() int {
	dom.Observe(t)
	return t.selected
}

// SetSelected switches the active tab without invoking OnChange.
func (t *Tabs) SetSelected(i int) {
	if i >= 0 && i < len(t.tabs) {
		t.selected = i
	}
}

// OnChange sets the handler invoked when the active tab changes. It
// returns t for chaining.
func (t *Tabs) OnChange(fn func(index int)) *Tabs {
	t.onChange = fn
	return t
}
