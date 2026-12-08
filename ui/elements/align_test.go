package elements

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func TestAlignStretch(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(600, 400)}}
	var a, b layout.Dimensions
	probe := func(d *layout.Dimensions, h properties.Height) Element {
		return Raw(func(gtx layout.Context) layout.Dimensions {
			*d = Box(styles.Styles{Width: 100, Height: h}).Layout(gtx)
			*d = layout.Dimensions{Size: image.Pt(d.Size.X, max(d.Size.Y, gtx.Constraints.Min.Y))}
			return *d
		})
	}
	row := Row(styles.Styles{Align: properties.AlignStretch, Gap: 8}, probe(&a, 40), probe(&b, 120))
	dims := row.Layout(gtx)
	if a.Size.Y != 120 || b.Size.Y != 120 || dims.Size.Y != 120 {
		t.Errorf("stretched row: children %d and %d tall, row %d; want 120 each", a.Size.Y, b.Size.Y, dims.Size.Y)
	}
	// Cards: a box sized by its content grows to the tallest.
	var inner int
	short := Box(styles.Styles{Width: 100, Background: "#fff"}, Raw(func(gtx layout.Context) layout.Dimensions {
		inner = gtx.Constraints.Max.Y
		return layout.Dimensions{Size: image.Pt(100, 30)}
	}))
	tall := Box(styles.Styles{Width: 100, Background: "#fff"}, Box(styles.Styles{Height: 90}))
	if d := Row(styles.Styles{Align: properties.AlignStretch}, short, tall).Layout(gtx); d.Size.Y != 90 {
		t.Errorf("row %d tall, want 90", d.Size.Y)
	}
	if inner != 90 {
		t.Errorf("the short card's content may be %d tall, want the stretched 90", inner)
	}
}

// A stretched row measures a growing child at the width it will get,
// not the row's: a grid fits fewer columns there, so it's taller.
func TestAlignStretchMeasuresAtFlexWidth(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(image.Pt(1000, 600))}
	var widths []int
	// 20 cards of 100 px in rows of 50 px: 800 wide fits 8 a row (3
	// rows, 150 px), 1000 wide 10 (2 rows, 100 px).
	grid := Raw(func(gtx layout.Context) layout.Dimensions {
		w := gtx.Constraints.Max.X
		widths = append(widths, w)
		cols := max(1, w/100)
		return layout.Dimensions{Size: image.Pt(w, (20+cols-1)/cols*50)}
	})
	sidebar := Box(styles.Styles{Width: 200, Background: "#eee"})
	workspace := Box(styles.Styles{FlexGrow: 1}, grid)
	row := Row(styles.Styles{Align: properties.AlignStretch, Wrap: properties.WrapNoWrap}, sidebar, workspace)
	gtx.Constraints.Min.Y = 0
	d := row.Layout(gtx)
	for _, w := range widths {
		if w != 800 {
			t.Fatalf("the workspace's content was laid out %v wide; want 800 every time", widths)
		}
	}
	if d.Size.Y < 150 {
		t.Errorf("row %d tall, want at least the grid's 150", d.Size.Y)
	}
}
