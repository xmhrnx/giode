// Package session stores named application snapshots. Call Restore before
// constructing the window and apply offsets after recreating the controls.
package session

import (
	"context"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/system/storage"
)

type Window struct {
	X, Y, Width, Height int
	Maximized           bool
}
type Snapshot struct {
	Windows   map[string]Window
	Path      string
	History   []string
	Scroll    map[string][2]float32
	Selection map[string]string
}

func (s Snapshot) Save(ctx context.Context, d *storage.DB, name string) error {
	return d.Save(ctx, "session:"+name, s)
}
func Restore(ctx context.Context, d *storage.DB, name string) (Snapshot, error) {
	var s Snapshot
	err := d.Load(ctx, "session:"+name, &s)
	return s, err
}

// ApplyWindow restores the saved size and position where the OS permits.
func (w Window) ApplyWindow(a *app.App) error {
	if w.Width > 0 && w.Height > 0 {
		a.SetSize(w.Width, w.Height)
	}
	err := a.SetPosition(float32(w.X), float32(w.Y))
	if w.Maximized {
		a.Maximize()
	}
	return err
}
func (s Snapshot) ApplyScroll(name string, control interface {
	ScrollTo(float32)
	ScrollToX(float32)
}) {
	if xy, ok := s.Scroll[name]; ok {
		control.ScrollToX(xy[0])
		control.ScrollTo(xy[1])
	}
}
