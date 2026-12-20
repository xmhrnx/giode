package box

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func TestPercentageBasis(t *testing.T) {
	for _, wrap := range []properties.Wrap{"wrap", "nowrap"} {
		for _, align := range []properties.Align{"start", "stretch"} {
			t.Run(string(wrap)+"/"+string(align), func(t *testing.T) {
				base.BeginFrame()
				defer base.EndFrame()
				left, right, nested := box(9999, 1), box(9999, 1), box(9999, 1)
				root := Row(styles.Styles{Width: 400, Wrap: wrap, Align: align},
					Box(styles.Styles{WidthPct: 50}, left),
					Stack(styles.Styles{WidthPct: 50}, right, Box(styles.Styles{WidthPct: 50}, nested)),
				)
				gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(800, 300)}}
				root.Layout(gtx)
				if right.at.X != 200 || nested.got.X != 100 {
					t.Fatalf("second child starts at %v, nested size %v", right.at, nested.got)
				}
			})
		}
	}
}

func TestPercentHeightAndClamps(t *testing.T) {
	base.BeginFrame()
	defer base.EndFrame()
	a, b, c := box(9999, 1), box(9999, 1), box(9999, 1)
	root := Stack(styles.Styles{Width: 400, Height: 200},
		Box(styles.Styles{Width: 120, WidthPct: 50, HeightPct: 25, MaxWidth: 180}, a),
		Box(styles.Styles{WidthPct: 12.5, HeightPct: 25, MinWidth: 60}, b),
		Box(styles.Styles{WidthPct: styles.ZeroPercent, HeightPct: 25}, c),
	)
	gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(800, 300)}}
	root.Layout(gtx)
	if a.got.X != 180 || b.got.X != 60 || c.got.X != 0 || b.at.Y != 50 || c.at.Y != 100 {
		t.Fatalf("widths %d %d %d, y offsets %d %d", a.got.X, b.got.X, c.got.X, b.at.Y, c.at.Y)
	}
}
