package text

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"golang.org/x/image/math/fixed"

	"github.com/xmhrnx/giode/v2/internal/inspect"
	"github.com/xmhrnx/giode/v2/internal/textrender"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
	"github.com/xmhrnx/giode/v2/ui/fonts"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// resolveStyles returns the styles to lay out and paint with: the
// base styles, with the hover styles merged on top while hovered.
func (t *TextElement) resolveStyles() styles.Styles {
	var st styles.Styles
	if t.st != nil {
		st = *t.st
	}
	if t.Enabled() && t.Hovered() && t.hoverSt != nil {
		return styles.Merge(st, *t.hoverSt)
	}
	return st
}

// Layout shapes and paints the text with its decoration.
func (t *TextElement) Layout(gtx layout.Context) layout.Dimensions {
	dims := t.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	t.AnchorContext(gtx, dims.Size)
	return dims
}

// shapeParams are the shaping parameters for s in st: the string as
// drawn (tab stops and text transform applied), the parameters, the
// letter spacing in 26.6 pixels, and the label settings.
func shapeParams(gtx layout.Context, st styles.Styles, s string) (string, text.Parameters, fixed.Int26_6, widget.Label) {
	face := fonts.ForText(font.Font{
		Weight:   st.FontWeight.Weight(),
		Style:    st.FontStyle.Style(),
		Typeface: font.Typeface(st.FontFamily),
	}, s)
	label := widget.Label{
		Alignment:  st.TextAlign.LayoutAlignment(),
		MaxLines:   int(st.MaxLines),
		LineHeight: unit.Sp(st.LineHeight),
	}
	if st.LineHeight != 0 {
		// LineHeight is the distance between baselines, not a size Gio
		// scales by its default 1.2.
		label.LineHeightScale = 1
	}
	if st.TextOverflow == properties.TextOverflowEllipsis {
		label.Truncator = "…"
		if label.MaxLines == 0 {
			label.MaxLines = 1
		}
	}
	str := st.TabWidth.Expand(st.TextTransform.Apply(s))
	params := text.Parameters{
		Font:            face,
		PxPerEm:         fixed.I(gtx.Sp(properties.ResolveFontSize(st.FontSize))),
		MaxLines:        label.MaxLines,
		Truncator:       label.Truncator,
		Alignment:       label.Alignment,
		Locale:          gtx.Locale,
		LineHeight:      fixed.I(gtx.Sp(label.LineHeight)),
		LineHeightScale: label.LineHeightScale,
		WrapPolicy:      wrapPolicy(label.MaxLines, label.Truncator),
	}
	// LetterSpacing, sp to 26.6 pixels.
	pxPerSp := gtx.Metric.PxPerSp
	if pxPerSp == 0 {
		pxPerSp = 1
	}
	spacing := fixed.Int26_6(float32(st.LetterSpacing) * pxPerSp * 64)
	return str, params, spacing, label
}

// LaidOut lays s out in st as Text would in gtx's constraints, for
// drawing it another way (package canvas rasterizes it on the CPU): the
// layout and the text color.
func LaidOut(gtx layout.Context, s string, st styles.Styles) (*textrender.Laid, color.NRGBA) {
	gtx = withWidths(gtx, st)
	str, params, spacing, _ := shapeParams(gtx, st, s)
	return textrender.LayoutSpaced(fonts.Shaper(), params, gtx.Constraints, str, spacing), base.ResolveColor(st.Color)
}

// layoutSelf lays it out without its context menu area.
func (t *TextElement) layoutSelf(gtx layout.Context) layout.Dimensions {
	if t.Update(gtx) != t.lastHovered {
		t.lastHovered = !t.lastHovered
		kit.MarkLive()
	}
	st := t.resolveStyles()
	if st.Display == properties.DisplayNone {
		return layout.Dimensions{}
	}

	shaper := fonts.Shaper()
	if shaper == nil {
		return layout.Dimensions{}
	}
	gtx = withWidths(gtx, st)
	if st.Visibility == properties.VisibilityHidden {
		// Measure without painting: keep the space, drop the ops.
		gtx.Ops = new(op.Ops)
	}

	col := base.ResolveColor(st.Color)
	colMacro := op.Record(gtx.Ops)
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	textColor := colMacro.Stop()

	str, params, spacing, _ := shapeParams(gtx, st, t.str)
	face := params.Font
	var dims layout.Dimensions
	var l *textrender.Laid
	if t.selKey != nil && st.Visibility != properties.VisibilityHidden && spacing == 0 {
		dims = t.layoutSelectable(gtx, st, str, face, properties.ResolveFontSize(st.FontSize), textColor)
		if decorated(st.TextDecoration) {
			// The same layout, for where the lines are.
			l = textrender.LayoutSpaced(shaper, params, gtx.Constraints, str, spacing)
		}
	} else {
		// Laid out from cache and drawn as cached line images; see
		// internal/textrender.
		l = textrender.LayoutSpaced(shaper, params, gtx.Constraints, str, spacing)
		if st.Visibility != properties.VisibilityHidden {
			registerSelectable(gtx, str, l.Dims.Size, l.StopLines, st.Color)
			semantic.LabelOp(str).Add(gtx.Ops)
			l.Draw(gtx.Ops, shaper, col)
		}
		dims = l.Dims
	}

	paintDecoration(gtx, l, st.TextDecoration, col)
	if st.Visibility != properties.VisibilityHidden {
		if base.Inspecting() {
			n := base.InspectNode("Text", str, st)
			inspect.Current.Leave(n, dims.Size)
		}
		base.RecordSemanticLabeled(gtx, base.SemanticText, str, "", dims.Size)
	}
	t.RegisterArea(gtx, image.Pt(0, 0), dims.Size, st.Cursor)
	return dims
}
