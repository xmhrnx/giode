package titlebar

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/xmhrnx/giode/ui/components/kit"
	"github.com/xmhrnx/giode/ui/elements"
	"github.com/xmhrnx/giode/ui/i18n"
	"github.com/xmhrnx/giode/ui/styles"
	"github.com/xmhrnx/giode/ui/styles/properties"
)

// moreSize is the overflow button's width and height, in dp.
const moreSize = 28

// fit decides which leading and trailing elements show in a row avail
// pixels wide, besides the fixed ones and room for the title: when they
// don't all fit, the trailing ones go first, from the middle out, then
// the leading ones, also from the middle out, and the overflow button
// takes their place. It returns the elements that show, in order, and
// those left out.
func (t *TitleBar) fit(gtx layout.Context, avail int, startFixed, endFixed []elements.Element, width func(elements.Element) int) (leading, trailing, hidden []elements.Element) {
	gap := gtx.Dp(8)
	fixed, n := 0, 0
	for _, el := range append(append([]elements.Element(nil), startFixed...), endFixed...) {
		fixed += width(el)
		n++
	}
	room := 0
	if t.title != "" {
		// The title keeps a little room of its own.
		room = gtx.Dp(48) + gap
	}
	leadW := make([]int, len(t.leading))
	for i, el := range t.leading {
		leadW[i] = width(el)
	}
	trailW := make([]int, len(t.trailing))
	for i, el := range t.trailing {
		trailW[i] = width(el)
	}
	// Shown: leading[:nl] and trailing[len-nt:].
	nl, nt := len(t.leading), len(t.trailing)
	total := func() int {
		w, c := fixed, n
		for _, x := range leadW[:nl] {
			w += x
			c++
		}
		for _, x := range trailW[len(trailW)-nt:] {
			w += x
			c++
		}
		if nl < len(t.leading) || nt < len(t.trailing) {
			w += gtx.Dp(moreSize)
			c++
		}
		if c > 1 {
			w += (c - 1) * gap
		}
		return w + room
	}
	for total() > avail && (nl > 0 || nt > 0) {
		if nt > 0 {
			nt--
		} else {
			nl--
		}
	}
	leading = t.leading[:nl]
	trailing = t.trailing[len(t.trailing)-nt:]
	hidden = append(append(hidden, t.leading[nl:]...), t.trailing[:len(t.trailing)-nt]...)
	return leading, trailing, hidden
}

// moreButton is the overflow button: it opens a panel with the elements
// that didn't fit, below it.
func (t *TitleBar) moreButton(gtx layout.Context, glyphColor properties.Color, hidden []elements.Element) elements.Element {
	if t.more.Clicked(gtx) {
		t.moreOpen = !t.moreOpen
		kit.RequestFrame(gtx)
	}
	return elements.Raw(func(gtx layout.Context) layout.Dimensions {
		d := gtx.Dp(moreSize)
		sz := image.Pt(d, d)
		elements.TrackPosition(&t.moreAt)
		bgtx := gtx
		bgtx.Constraints = layout.Exact(sz)
		t.more.Layout(bgtx, func(gtx layout.Context) layout.Dimensions {
			if t.more.Hovered() || t.more.Pressed() || t.moreOpen {
				a := float32(0.12)
				if t.more.Pressed() {
					a = 0.22
				}
				paint.FillShape(gtx.Ops, properties.CalcColor(kit.Alpha(glyphColor, a)), clip.UniformRRect(image.Rectangle{Max: sz}, gtx.Dp(6)).Op(gtx.Ops))
				kit.MarkLive()
			}
			if t.more.Hovered() {
				pointer.CursorPointer.Add(gtx.Ops)
			}
			// Three dots.
			r := max(gtx.Dp(1.5), 1)
			c := properties.CalcColor(glyphColor)
			step := gtx.Dp(5)
			for i := -1; i <= 1; i++ {
				cx, cy := d/2+i*step, d/2
				paint.FillShape(gtx.Ops, c, clip.Ellipse{Min: image.Pt(cx-r, cy-r), Max: image.Pt(cx+r, cy+r)}.Op(gtx.Ops))
			}
			return layout.Dimensions{Size: sz}
		})
		kit.BlockDrag(gtx, sz)
		exp := elements.Collapsed
		if t.moreOpen {
			exp = elements.Expanded
		}
		elements.RecordSemantic(gtx, elements.SemanticNode{
			Kind: elements.SemanticButton, Label: i18n.T("giode.more"), Expanded: exp, Target: moreActor{t},
		}, sz)
		if t.moreOpen {
			t.layoutMorePanel(gtx, sz, hidden)
		}
		return layout.Dimensions{Size: sz}
	})
}

// layoutMorePanel shows the hidden elements in a column below the
// overflow button. A press outside it, Escape or Back closes it.
func (t *TitleBar) layoutMorePanel(gtx layout.Context, button image.Point, hidden []elements.Element) {
	elements.HandleDismiss(func() { t.moreOpen = false })
	elements.RegisterOverlay(func() elements.Element {
		return elements.Raw(func(gtx layout.Context) layout.Dimensions {
			for {
				ev, ok := gtx.Source.Event(pointer.Filter{Target: &t.outside, Kinds: pointer.Press})
				if !ok {
					break
				}
				if _, ok := ev.(pointer.Event); ok {
					t.moreOpen = false
					kit.RequestFrame(gtx)
				}
			}
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
			event.Op(gtx.Ops, &t.outside)
			return layout.Dimensions{}
		})
	})
	anchor := image.Rectangle{Min: t.moreAt, Max: t.moreAt.Add(button)}
	// Lined up with the button's end, so it opens towards the middle of
	// the bar, and kept inside the window.
	elements.RegisterPortalAroundEnd(gtx, anchor, 4, elements.PlaceAuto, func() elements.Element {
		items := make([]elements.Element, len(hidden))
		for i, el := range hidden {
			items[i] = noDrag(el)
		}
		return elements.Box(styles.Styles{
			FlexDirection: properties.FlexDirectionColumn, Gap: 6, Padding: properties.UniformInset(6),
			Background: "theme.background", BorderWidth: 1, BorderColor: kit.PopupBorder,
			BorderRadius: 8, BoxShadow: kit.PopupShadow,
		}, items...)
	})
}

type moreActor struct{ t *TitleBar }

func (a moreActor) Click() {
	a.t.moreOpen = !a.t.moreOpen
}
