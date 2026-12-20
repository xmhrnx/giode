package text

import (
	"testing"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

func TestOptionalTextStyles(t *testing.T) {
	label := Text("Default")
	for _, axis := range []layout.Axis{layout.Horizontal, layout.Vertical} {
		if label.FlexWeight(axis) != 0 || label.FlexPercent(axis) != 0 || label.HasPercent(axis) || label.ZIndex() != 0 {
			t.Fatal("unexpected layout hints for unstyled text")
		}
	}
	args := []styles.Styles{{Color: "theme.danger", ZIndex: 3}}
	label = Text("Warning", args...)
	args[0] = styles.Styles{}
	if label.ZIndex() != 3 || label.resolveStyles().Color != "theme.danger" {
		t.Fatal("caller mutated label style")
	}
}
