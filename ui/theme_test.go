package ui

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func TestRowDefaultAndExplicitAlignment(t *testing.T) {
	for _, tc := range []struct {
		name  string
		align properties.Align
		top   int
	}{
		{"center by default", "", 10}, {"explicit start", AlignStart, 0}, {"explicit end", AlignEnd, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := elements.Raw(func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(20, 20)
				elements.RecordSemantic(gtx, elements.SemanticNode{Kind: elements.SemanticCustom}, size)
				return layout.Dimensions{Size: size}
			})
			elements.BeginSemantics()
			row := Row(Styles{Align: tc.align}, item, Box(Styles{Width: 10, Height: 40}))
			row.Layout(layout.Context{Ops: new(op.Ops), Constraints: layout.Constraints{Max: image.Pt(200, 100)}})
			nodes := elements.EndSemantics()
			if len(nodes) != 1 || nodes[0].Bounds.Min.Y != tc.top {
				t.Fatalf("want item at y=%d, got %+v", tc.top, nodes)
			}
		})
	}
}

func TestInheritedThemeColor(t *testing.T) {
	defer SetMode(CurrentMode())
	for _, mode := range []properties.Mode{ModeLight, ModeDark} {
		SetMode(mode)
		if elements.ResolveColor("") != properties.CalcColor("theme.text") {
			t.Error("unstyled foreground must follow theme.text")
		}
		pop := elements.PushColor("#abc")
		inherited, explicit := elements.ResolveColor(""), elements.ResolveColor("#def")
		pop()
		if inherited != properties.CalcColor("#abc") || explicit != properties.CalcColor("#def") {
			t.Error("theme masked inherited or explicit foreground")
		}
	}
}
