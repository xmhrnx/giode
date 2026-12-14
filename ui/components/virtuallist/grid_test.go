package virtuallist

import (
	"image"
	"slices"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

func gridContext(width, height int, scale float32) layout.Context {
	return layout.Context{
		Ops:         new(op.Ops),
		Constraints: layout.Exact(image.Pt(width, height)),
		Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
	}
}

func TestGridViewportAndReflow(t *testing.T) {
	n := 1_000_000
	var built []int
	item := func(i int) elements.Element {
		built = append(built, i)
		return elements.Raw(func(gtx layout.Context) layout.Dimensions {
			if gtx.Constraints.Min != gtx.Constraints.Max {
				t.Error("cell did not receive exact constraints")
			}
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
	}
	grid := NewGrid(func() int { return n }, 100, item, styles.Styles{Gap: 10})
	frame := func(w int, want ...int) {
		t.Helper()
		built = nil
		grid.Layout(gridContext(w, 110, 1))
		if !slices.Equal(built, want) {
			t.Fatalf("width %d built %v, want %v", w, built, want)
		}
	}
	frame(320, 0, 1, 2)
	if grid.Columns() != 3 || grid.cell(2, 320) != image.Rect(220, 0, 320, 100) {
		t.Fatalf("columns %d, cell %v", grid.Columns(), grid.cell(2, 320))
	}
	grid.ScrollToIndex(600_001, AlignStart)
	frame(320, 600000, 600001, 600002)
	frame(319, 600000, 600001)
	if grid.Columns() != 2 || grid.cell(1, 319).Max.X != 319 {
		t.Fatal("columns did not share the remaining pixel")
	}
	grid.ScrollToIndex(n-1, AlignEnd)
	frame(320, 999999)
	if _, y := grid.ScrollOffset(); int(y) != grid.contentHeight()-110 {
		t.Errorf("bottom offset %v", y)
	}
	n = 2
	frame(90, 0, 1)
	n = 0
	frame(320)
	if a, b := grid.VisibleRange(); b >= a {
		t.Fatal("expected empty viewport")
	}
}

func TestGridGapsScaleAndRTL(t *testing.T) {
	var built []int
	grid := NewGrid(func() int { return 7 }, 100, func(i int) elements.Element {
		built = append(built, i)
		return nil
	}, styles.Styles{Gap: 8, RowGap: 12}).CellHeight(50)
	gtx := gridContext(312, 75, 1.5)
	gtx.Locale.Direction = system.RTL
	grid.Layout(gtx)
	if !slices.Equal(built, []int{0, 1}) || grid.cell(0, 312) != image.Rect(162, 0, 312, 75) {
		t.Fatalf("built %v, first cell %v", built, grid.cell(0, 312))
	}
	if grid.contentHeight() != 354 {
		t.Errorf("height including three gaps: %d", grid.contentHeight())
	}
	for p, want := range map[image.Point]int{image.Pt(0, 10): 1, image.Pt(150, 10): -1, image.Pt(162, 0): 0} {
		if got := grid.itemAt(p, 312); got != want {
			t.Errorf("item at %v = %d, want %d", p, got, want)
		}
	}
	grid.ScrollBy(0, 75)
	grid.Overscan(1)
	built = nil
	grid.Layout(gtx)
	if a, b := grid.VisibleRange(); a != 2 || b != 3 || !slices.Equal(built, []int{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("visible %d..%d built %v", a, b, built)
	}
	if grid.itemAt(image.Pt(12, 17), 312) != -1 || grid.itemAt(image.Pt(12, 18), 312) != 3 {
		t.Error("row gap is interactive")
	}
	grid.Overscan(0)
	built = nil
	grid.Layout(gridContext(312, 8, 1.5))
	if len(built) != 0 {
		t.Errorf("built cells inside row gap: %v", built)
	}
}

func TestGridKeyboard(t *testing.T) {
	h := &harness{l: NewGrid(func() int { return 100 }, 100, nil), scale: 1}
	h.frame()
	h.r.Source().Execute(key.FocusCmd{Tag: h.l})
	h.frame()
	for _, k := range []key.Name{key.NameRightArrow, key.NameDownArrow} {
		h.r.Queue(key.Event{Name: k, State: key.Press})
		h.frame()
		h.frame()
	}
	if h.l.FocusedIndex() != 4 {
		t.Fatalf("focused %d", h.l.FocusedIndex())
	}
}

func TestGridPartialRows(t *testing.T) {
	grid := NewGrid(func() int { return 8 }, 100, nil, styles.Styles{Gap: 5})
	grid.Layout(gridContext(310, 100, 1))
	grid.ScrollBy(0, 6)
	grid.Layout(gridContext(310, 100, 1))
	if first, last := grid.VisibleRange(); first != 0 || last != 5 {
		t.Fatalf("expected two partial rows, got %d..%d", first, last)
	}
	grid.ScrollToIndex(7, AlignNearest)
	grid.Layout(gridContext(310, 100, 1))
	if first, last := grid.VisibleRange(); first != 6 || last != 7 {
		t.Fatalf("last row %d..%d", first, last)
	}
	if i := grid.itemAt(image.Pt(250, 50), 310); i != -1 {
		t.Errorf("empty last cell hit item %d", i)
	}
}
