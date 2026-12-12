// Package titlebar provides a custom window title bar - drag handle,
// title, optional icon and menus, and minimize/maximize/close buttons
// - for frameless windows that replace the operating system's own.

package titlebar

import (
	"image"
	"runtime"

	"gioui.org/gesture"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Layout lays out the bar across the available width.
func (t *TitleBar) Layout(gtx layout.Context) layout.Dimensions {
	dims := t.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	t.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (t *TitleBar) layoutSelf(gtx layout.Context) layout.Dimensions {
	// Handles its input without an input pass; see kit.OpaqueInput.
	kit.OpaqueInput()
	for i := range t.buttons {
		for {
			c, ok := t.buttons[i].Update(gtx)
			if !ok {
				break
			}
			t.press(Button(i), c.Modifiers)
			kit.RequestFrame(gtx)
		}
	}
	// Double-clicking the bar maximizes. Windows handles this itself
	// (the bar is a real caption there); this covers the platforms
	// that only implement dragging.
	for {
		ev, ok := t.dbl.Update(gtx.Source)
		if !ok {
			break
		}
		if ev.Kind == gesture.KindClick && ev.NumClicks == 2 {
			t.win.ToggleMaximize()
		}
	}

	st := styles.Merge(styles.Styles{
		Background: defaultBackground,
		Color:      defaultText,
		FontSize:   13,
	}, t.st)
	focused := t.win.Focused()
	textColor := st.Color
	if !focused {
		textColor = defaultInactive
		if t.st.Color != "" {
			textColor = kit.Alpha(t.st.Color, 0.6)
		}
	}

	h := gtx.Dp(t.barHeight())
	// The system's window buttons over the view (Windows, with content
	// under the title bar): the bar leaves them their place, clear, and
	// matches their actual client-pixel height, including at fractional DPI.
	sys := t.systemButtons(gtx)
	if !sys.Empty() {
		if t.st.Height > 0 {
			h = max(h, sys.Max.Y)
		} else {
			h = sys.Max.Y
		}
	}
	size := image.Pt(gtx.Constraints.Max.X, h)
	if size.X >= 1e6 {
		size.X = gtx.Constraints.Min.X
	}
	gtx.Constraints = layout.Exact(size)

	// Background and bottom border, clear of the system's buttons: the
	// system draws them only where the window is transparent.
	bg := size
	if !sys.Empty() {
		bg.X = max(0, min(size.X, sys.Min.X))
	}
	properties.PaintBackground(gtx.Ops, bg, st.Background, 0)
	if !sys.Empty() && h > sys.Max.Y {
		// A taller explicit bar still paints below the native controls.
		offset := op.Offset(image.Pt(bg.X, sys.Max.Y)).Push(gtx.Ops)
		properties.PaintBackground(gtx.Ops, image.Pt(size.X-bg.X, h-sys.Max.Y), st.Background, 0)
		offset.Pop()
	}
	if bw := gtx.Dp(unit.Dp(st.BorderWidth)); bw > 0 && st.BorderColor != "" {
		paint.FillShape(gtx.Ops, properties.CalcColor(st.BorderColor), clip.Rect{Min: image.Pt(0, h-bw), Max: bg}.Op())
	}

	// The double-click listener sits under the drag handle, which must
	// be the topmost area for the platform to see it; the handle comes
	// before the contents, which carve themselves out of it.
	cl := clip.Rect{Max: size}.Push(gtx.Ops)
	t.dbl.Add(gtx.Ops)
	cl.Pop()
	kit.DragArea(gtx, size)
	// The title bar, where the system hit-tests the window itself; the
	// elements on it mark themselves as not (noDrag).
	elements.CaptionArea(size, true)
	// Its buttons, tabs and drag area work at the first click while the
	// window isn't in front, as a native title bar's do (macOS).
	elements.FirstClickArea(size)

	pad := st.Padding
	if pad == (properties.Inset{}) {
		pad = properties.SymmetricInset(12, 0)
	}
	// Windows' buttons sit flush with the right edge, outside the
	// padding; the others are part of the row.
	bw := 0
	switch {
	case !sys.Empty():
		// Room for the system's buttons, from their left edge.
		bw = max(0, size.X-sys.Min.X)
	case !t.variant.centered() && !t.native:
		bw = t.windowsButtonsWidth(gtx)
	}
	rowW := max(0, size.X-bw)

	// Everything but the title keeps its natural width; the title gets
	// what's left and ends in an ellipsis, so a long one never pushes
	// the menus under the window buttons. When the leading and trailing
	// elements don't fit even so, the ones nearest the middle go into
	// the overflow button's panel.
	gap := gtx.Dp(8)
	mgtx := gtx
	mgtx.Constraints = layout.Constraints{Max: image.Pt(rowW, h)}
	width := func(el elements.Element) int {
		if el == nil {
			return 0
		}
		return elements.Measure(mgtx, el).Size.X
	}
	var startFixed, endFixed []elements.Element
	switch {
	case t.native && nativeLights:
		// Room for the native traffic lights.
		startFixed = append(startFixed, elements.Box(styles.Styles{Width: nativeLightsWidth, Height: 1}))
	case t.variant == VariantMac && !t.native:
		startFixed = append(startFixed, t.macButtons(focused))
	}
	if t.icon != nil {
		startFixed = append(startFixed, t.icon)
	}
	if t.variant.circular() && !t.native {
		endFixed = append(endFixed, t.circleButtons(textColor))
	}
	padX := gtx.Dp(unit.Dp(pad.Left)) + gtx.Dp(unit.Dp(pad.Right))
	for _, el := range append(append([]elements.Element(nil), t.leading...), t.trailing...) {
		if f, ok := el.(*flexElement); ok {
			f.max = 0
		}
	}
	leading, trailing, hidden, spare := t.fit(gtx, rowW-padX, startFixed, endFixed, width)
	t.shareFlex(gtx, append(append([]elements.Element(nil), leading...), trailing...), spare, width)
	var left, right []elements.Element
	left = append(append(left, startFixed...), leading...)
	right = append(right, trailing...)
	if len(hidden) > 0 {
		right = append(right, t.moreButton(gtx, textColor, hidden))
	} else {
		t.moreOpen = false
	}
	right = append(right, endFixed...)
	measure := func(els []elements.Element) (w, n int) {
		for _, el := range els {
			if el == nil {
				continue
			}
			w += width(el)
			n++
		}
		return w, n
	}
	leftW, leftN := measure(left)
	rightW, rightN := measure(right)

	placement := t.placementFor()
	var titleMax int
	switch placement {
	case TitleAuto:
		// Centered over the bar, clear of both sides.
		side := max(gtx.Dp(unit.Dp(pad.Left))+leftW+leftN*gap, gtx.Dp(unit.Dp(pad.Right))+rightW+rightN*gap)
		titleMax = max(0, size.X-2*side)
	case TitleCenter:
		// In the spacer, which gets what's left: it sizes the title.
		titleMax = rowW
	default:
		// The title, then the leading elements, a spacer and the
		// trailing ones: one gap after each element but the last.
		n := leftN + rightN + 2
		titleMax = max(0, rowW-padX-leftW-rightW-(n-1)*gap-gtx.Dp(8))
	}
	if t.titleMax > 0 {
		titleMax = min(titleMax, gtx.Dp(t.titleMax))
	}
	titleWeight := st.FontWeight
	if titleWeight == "" && t.variant == VariantGNOME {
		titleWeight = properties.FontWeightBold
	}
	titleText := elements.Text(t.title, styles.Styles{
		Color: textColor, FontSize: st.FontSize, FontWeight: titleWeight,
		TextOverflow: properties.TextOverflowEllipsis, MaxLines: 1,
	})
	titleBox := elements.Raw(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = 0
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, titleMax)
		return titleText.Layout(gtx)
	})

	var row []elements.Element
	for _, el := range startFixed {
		if el == t.icon {
			el = noDrag(el)
		}
		row = append(row, el)
	}
	switch placement {
	case TitleAuto:
		// The title is centered over the whole bar below; reserve the
		// flexible space here.
		row = append(row, t.wrap(leading)...)
		row = append(row, elements.Box(styles.Styles{FlexGrow: 1}))
	case TitleCenter:
		// Centered in the space after the leading elements. The spacer
		// stays part of the drag area: the title takes no presses.
		row = append(row, t.wrap(leading)...)
		row = append(row, elements.Box(styles.Styles{FlexGrow: 1, Height: -1}, elements.Raw(func(gtx layout.Context) layout.Dimensions {
			sz := gtx.Constraints.Max
			if sz.X >= 1e6 {
				sz.X = gtx.Constraints.Min.X
			}
			tgtx := gtx
			tgtx.Constraints = layout.Constraints{Max: image.Pt(min(sz.X, titleMax), sz.Y)}
			td := elements.Measure(tgtx, titleBox)
			at := image.Pt((sz.X-td.Size.X)/2, (sz.Y-td.Size.Y)/2)
			off := op.Offset(at).Push(gtx.Ops)
			pop := elements.PushOffset(at)
			titleBox.Layout(tgtx)
			pop()
			off.Pop()
			return layout.Dimensions{Size: sz}
		})))
	default:
		row = append(row, elements.Box(styles.Styles{Padding: properties.Inset{End: 8}}, titleBox))
		row = append(row, t.wrap(leading)...)
		row = append(row, elements.Box(styles.Styles{FlexGrow: 1}))
	}
	row = append(row, t.wrap(right[:len(right)-len(endFixed)])...)
	row = append(row, endFixed...)

	content := elements.Row(styles.Styles{
		Width: -1, Height: -1, Align: properties.AlignCenter, Gap: 8,
		Wrap: properties.WrapNoWrap, Padding: pad,
	}, row...)

	if t.variant.centered() {
		content.Layout(gtx)
		if placement != TitleAuto {
			elements.RecordSemantic(gtx, elements.SemanticNode{Kind: elements.SemanticText, Label: t.title}, size)
			return layout.Dimensions{Size: size}
		}
		// Centered title, painted over the empty middle.
		macro := op.Record(gtx.Ops)
		tgtx := gtx
		tgtx.Constraints = layout.Constraints{Max: image.Pt(titleMax, h)}
		td := titleBox.Layout(tgtx)
		call := macro.Stop()
		off := op.Offset(image.Pt((size.X-td.Size.X)/2, (h-td.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
	} else {
		// Right to left, the buttons sit at the left edge and the row
		// (mirrored by its Box) fills the rest.
		rowX, btnX := 0, rowW
		if kit.RTL(gtx) {
			rowX, btnX = bw, 0
		}
		func() {
			off := op.Offset(image.Pt(rowX, 0)).Push(gtx.Ops)
			defer off.Pop()
			defer elements.PushOffset(image.Pt(rowX, 0))()
			cgtx := gtx
			cgtx.Constraints = layout.Exact(image.Pt(rowW, h))
			content.Layout(cgtx)
		}()
		off := op.Offset(image.Pt(btnX, 0)).Push(gtx.Ops)
		pop := elements.PushOffset(image.Pt(btnX, 0))
		if !t.native {
			t.windowsButtons(gtx, h, textColor)
		}
		pop()
		off.Pop()
	}
	elements.RecordSemantic(gtx, elements.SemanticNode{Kind: elements.SemanticText, Label: t.title}, size)
	return layout.Dimensions{Size: size}
}

// shareFlex gives the flexible elements among shown the width they
// take: their minimum (or natural width, when smaller) and an equal
// share of spare, up to their natural width.
func (t *TitleBar) shareFlex(gtx layout.Context, shown []elements.Element, spare int, width func(elements.Element) int) {
	var flex []*flexElement
	var natural []int
	for _, el := range shown {
		if f, ok := el.(*flexElement); ok {
			flex = append(flex, f)
			natural = append(natural, width(f))
		}
	}
	// Those that need less than an equal share give the rest back.
	left := len(flex)
	done := make([]bool, len(flex))
	for changed := true; changed && left > 0; {
		changed = false
		share := spare / left
		for i, f := range flex {
			base := min(natural[i], gtx.Dp(f.min))
			if !done[i] && natural[i] <= base+share {
				f.max = natural[i]
				spare -= natural[i] - base
				done[i] = true
				left--
				changed = true
			}
		}
	}
	for i, f := range flex {
		if !done[i] {
			f.max = min(natural[i], gtx.Dp(f.min)+spare/max(left, 1))
		}
	}
}

// wrap makes custom elements non-draggable over their whole area.
func (t *TitleBar) wrap(els []elements.Element) []elements.Element {
	out := make([]elements.Element, len(els))
	for i, el := range els {
		out[i] = noDrag(el)
	}
	return out
}

func noDrag(el elements.Element) elements.Element {
	return elements.Raw(func(gtx layout.Context) layout.Dimensions {
		dims := el.Layout(gtx)
		kit.BlockDrag(gtx, dims.Size)
		elements.CaptionArea(dims.Size, false)
		return dims
	})
}

// systemButtons is where the system draws the window buttons over the
// bar, in its pixels, with NativeButtons; empty otherwise.
func (t *TitleBar) systemButtons(gtx layout.Context) image.Rectangle {
	if !t.native {
		return image.Rectangle{}
	}
	r := elements.CaptionButtons()
	if r.Empty() {
		return r
	}
	// From the window's coordinates to the bar's, which usually sits at
	// the window's top left.
	return r.Sub(elements.AbsolutePosition())
}

// --- Windows-style buttons ---------------------------------------------------

const winButtonWidth = 46

// nativeLightsWidth is the room macOS's traffic lights take at the start
// of a transparent title bar, in dp, less the bar's own padding.
const nativeLightsWidth = 60

// nativeLights reports whether the window has native traffic lights at
// the start of its title bar; a variable for tests.
var nativeLights = runtime.GOOS == "darwin"

func (t *TitleBar) windowsButtonsWidth(gtx layout.Context) int {
	return len(t.visible()) * gtx.Dp(winButtonWidth)
}
