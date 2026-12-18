package platform

import (
	"image"
	"slices"
	"testing"

	"github.com/xmhrnx/giode/v2/internal/nativeview"
)

type observedView struct {
	name string
	log  *[]string
}

func (v observedView) record(event string) { *v.log = append(*v.log, v.name+" "+event) }
func (v observedView) Begin(Host, image.Rectangle) func() {
	v.record("begin")
	pop := nativeview.Observe(func() func(image.Rectangle) {
		return func(image.Rectangle) { v.record("cover") }
	})
	return func() { pop(); v.record("commit") }
}
func (v observedView) Detach(Host) { v.record("detach") }

func TestRenderersSharePortalAndWindowLifecycle(t *testing.T) {
	previous, handler := NativeViews, nativeview.BeforePortal
	defer func() { NativeViews, nativeview.BeforePortal = previous, handler }()
	NativeViews = nil
	nativeview.BeforePortal = nil
	var log []string
	RegisterNativeViews(observedView{"widget", &log})
	RegisterNativeViews(observedView{"browser", &log})
	area := image.Rect(0, 0, 300, 100)
	commit := NativeViews.Begin(nil, area)
	nativeview.BeforePortal()(area)
	commit()
	NativeViews.Detach(nil)
	want := []string{"widget begin", "browser begin", "widget cover", "browser cover", "browser commit", "widget commit", "browser detach", "widget detach"}
	if !slices.Equal(log, want) || nativeview.BeforePortal != nil {
		t.Fatalf("renderer callbacks %q", log)
	}
}
