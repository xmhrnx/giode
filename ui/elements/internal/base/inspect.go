package base

import (
	"fmt"

	"github.com/xmhrnx/giode/v2/internal/inspect"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func Inspecting() bool { return inspect.Current != nil && !Measuring() }

func InspectNode(kind, label string, st styles.Styles) *inspect.Node {
	bp := ActiveBreakpoint()
	if bp == "" {
		bp = "window default"
		if Compact() {
			bp = "compact (window width)"
		}
	}
	c := ResolveColor(st.Color)
	bg := properties.CalcColor(st.Background)
	p := st.Padding
	n := inspect.Current.Enter(kind, label, "")
	n.Properties = []inspect.Property{
		{Name: "Padding", Value: fmt.Sprintf("%d %d %d %d dp", p.Top, p.Right, p.Bottom, p.Left)},
		{Name: "Gap", Value: fmt.Sprintf("%v dp", st.Gap)},
		{Name: "Color", Value: properties.CalcColorReverse(c)},
		{Name: "Background", Value: properties.CalcColorReverse(bg)},
		{Name: "Breakpoint", Value: bp},
	}
	trackInspectNode(n)
	return n
}

func trackInspectNode(n *inspect.Node) {
	TrackPosition(&n.Origin)
	if clip := CurrentVisibleClip(); clip != nil {
		n.Clip = clip
	}
}
