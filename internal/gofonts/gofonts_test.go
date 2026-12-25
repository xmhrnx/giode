package gofonts

import (
	"testing"

	"gioui.org/font/gofont"
)

func TestCollection(t *testing.T) {
	got, want := Collection(), gofont.Collection()
	if len(got) != len(want) {
		t.Fatalf("%d fonts, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Font != want[i].Font {
			t.Errorf("font %d is %v, want %v", i, got[i].Font, want[i].Font)
		}
		g, w := got[i].Face.Face(), want[i].Face.Face()
		for it := w.Cmap.Iter(); it.Next(); {
			r, id := it.Char()
			if gid, ok := g.Cmap.Lookup(r); !ok || gid != id {
				t.Fatalf("%v: %U is glyph %d, want %d", want[i].Font, r, gid, id)
			}
			if g.HorizontalAdvance(id) != w.HorizontalAdvance(id) {
				t.Errorf("%v: %U has another width", want[i].Font, r)
			}
		}
	}
}
