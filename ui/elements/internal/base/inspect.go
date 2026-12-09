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
	details := fmt.Sprintf("Padding  %d %d %d %d dp    Gap  %v dp\nColor  %s    Background  %s\nBreakpoint  %s", p.Top, p.Right, p.Bottom, p.Left, st.Gap, properties.CalcColorReverse(c), properties.CalcColorReverse(bg), bp)
	n := inspect.Current.Enter(kind, label, details)
	trackInspectNode(n)
	return n
}

func trackInspectNode(n *inspect.Node) {
	TrackPosition(&n.Origin)
	if clip := CurrentVisibleClip(); clip != nil {
		n.Clip = clip
	}
}
