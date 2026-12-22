// Package workspace manages two resizable stacks of docked tabs. An app
// may detach a panel into a native portal and reattach it on close.
package workspace

import (
	"errors"
	"slices"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/components/doctabs"
	"github.com/xmhrnx/giode/v2/ui/components/splitpane"
)

type Panel struct {
	ID, Title string
	View      func() ui.Element
}
type Layout struct {
	Groups   [2][]string
	Selected [2]string
	Ratio    float32
}
type Workspace struct {
	app     *app.App
	panels  map[string]Panel
	layout  Layout
	tabs    [2]*doctabs.DocTabs
	split   *splitpane.SplitPane
	portals map[string]*app.PortalWindow
}

func New(a *app.App, panels ...Panel) *Workspace {
	w := &Workspace{app: a, panels: map[string]Panel{}, portals: map[string]*app.PortalWindow{}}
	w.layout.Ratio = .5
	for _, p := range panels {
		if _, found := w.panels[p.ID]; found || p.ID == "" || p.View == nil {
			continue
		}
		w.panels[p.ID] = p
		w.layout.Groups[0] = append(w.layout.Groups[0], p.ID)
	}
	w.split = splitpane.New(func() ui.Element { return w.group(0) }, func() ui.Element { return w.group(1) }).MinSizes(100, 100).OnResize(func(r, _ float32) { w.layout.Ratio = r })
	w.sync()
	return w
}
func (w *Workspace) sync() {
	for i, ids := range w.layout.Groups {
		tabs := doctabs.New().Closable(false)
		for _, id := range ids {
			if w.portals[id] == nil {
				tabs.Add(doctabs.Tab{ID: id, Title: w.panels[id].Title})
			}
		}
		if tabs.Len() > 0 {
			tabs.Select(tabs.Tabs()[0].ID)
			tabs.Select(w.layout.Selected[i])
			w.layout.Selected[i] = tabs.Selected()
		}
		tabs.OnSelect(func(id string) { w.layout.Selected[i] = id }).OnReorder(func(order []string) {
			ids := slices.Clone(order)
			for _, id := range w.layout.Groups[i] {
				if w.portals[id] != nil {
					ids = append(ids, id)
				}
			}
			w.layout.Groups[i] = ids
		})
		w.tabs[i] = tabs
	}
	w.split.Ratio(w.layout.Ratio)
}
func (w *Workspace) Dock(id string, group int) error {
	if _, ok := w.panels[id]; !ok || group < 0 || group > 1 {
		return errors.New("workspace: unknown panel or group")
	}
	if p := w.portals[id]; p != nil {
		p.Close()
	}
	for j, v := range w.layout.Groups {
		w.layout.Groups[j] = slices.DeleteFunc(v, func(k string) bool { return k == id })
	}
	w.layout.Groups[group] = append(w.layout.Groups[group], id)
	w.layout.Selected[group] = id
	w.sync()
	return nil
}
func (w *Workspace) Detach(id string) error {
	p, ok := w.panels[id]
	if !ok || w.app == nil {
		return errors.New("workspace: missing app or panel")
	}
	if portal := w.portals[id]; portal != nil {
		portal.Raise()
		return nil
	}
	w.portals[id] = w.app.OpenPortal(app.PortalOptions{Title: p.Title, OnClose: func() { delete(w.portals, id); w.sync() }}, p.View)
	w.sync()
	return nil
}
func (w *Workspace) Save(store *settings.Store, key string) error { return store.Set(key, w.layout) }
func (w *Workspace) Restore(store *settings.Store, key string) bool {
	var l Layout
	if !store.Get(key, &l) || l.Ratio <= 0 || l.Ratio >= 1 {
		return false
	}
	seen := map[string]bool{}
	for i, ids := range l.Groups {
		l.Groups[i] = nil
		for _, id := range ids {
			if _, ok := w.panels[id]; ok && !seen[id] {
				l.Groups[i] = append(l.Groups[i], id)
				seen[id] = true
			}
		}
	}
	for _, ids := range w.layout.Groups {
		for _, id := range ids {
			if !seen[id] {
				l.Groups[0] = append(l.Groups[0], id)
			}
		}
	}
	w.layout = l
	w.sync()
	return true
}
func (w *Workspace) group(i int) ui.Element {
	tabs := w.tabs[i]
	if tabs.Len() == 0 {
		return ui.Text("")
	}
	id := tabs.Selected()
	controls := []ui.Element{tabs}
	menu := []ui.Element{ui.Button("Move to other pane").OnClick(func() { w.Dock(id, 1-i) })}
	if w.app != nil {
		menu = append(menu, ui.Button("Detach").OnClick(func() { w.Detach(id) }))
	}
	controls = append(controls, ui.Row(ui.Styles{Gap: 4}, menu...), ui.Box(ui.Styles{Width: -1, FlexGrow: 1}, w.panels[id].View()))
	return ui.Stack(ui.Styles{Width: -1, Height: -1}, controls...)
}
func (w *Workspace) View() ui.Element {
	if w.tabs[0].Len() == 0 {
		return w.group(1)
	}
	if w.tabs[1].Len() == 0 {
		return w.group(0)
	}
	return w.split
}
