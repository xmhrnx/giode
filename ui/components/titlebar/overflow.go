package titlebar

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// moreSize is the overflow button's width and height, in dp.
const moreSize = 28

// fit decides which leading and trailing elements show in a row avail
// pixels wide, besides the fixed ones and room for the title: when they
// don't all fit, the trailing ones go first, from the middle out, then
// the leading ones, also from the middle out, and the overflow button
// takes their place. Flexible elements (Flex) count at their minimum
// width and go last; spare is the width left for them past their
// minimums. It returns the elements that show, in order, and those
// left out.
func (t *TitleBar) fit(gtx layout.Context, avail int, startFixed, endFixed []elements.Element, width func(elements.Element) int) (leading, trailing, hidden []elements.Element, spare int) {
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
	all := append(append([]elements.Element(nil), t.leading...), t.trailing...)
	nl := len(t.leading)
	w := make([]int, len(all))
	for i, el := range all {
		w[i] = width(el)
		if f, ok := el.(*flexElement); ok {
			w[i] = min(w[i], gtx.Dp(f.min))
		}
	}
	shown := make([]bool, len(all))
	for i := range shown {
		shown[i] = true
	}
	total := func() int {
		sum, c := fixed, n
		some := false
		for i, ok := range shown {
			if ok {
				sum += w[i]
				c++
			} else {
				some = true
			}
		}
		if some {
			sum += gtx.Dp(moreSize)
			c++
		}
		if c > 1 {
			sum += (c - 1) * gap
		}
		return sum + room
	}
	// Who goes first: the trailing elements from the middle out, then
	// the leading ones, the flexible ones last.
	var order []int
	for pass := range 2 {
		for i := nl; i < len(all); i++ {
			if _, flex := all[i].(*flexElement); flex == (pass == 1) {
				order = append(order, i)
			}
		}
		for i := nl - 1; i >= 0; i-- {
			if _, flex := all[i].(*flexElement); flex == (pass == 1) {
				order = append(order, i)
			}
		}
	}
	for _, i := range order {
		if total() <= avail {
			break
		}
		shown[i] = false
	}
	for i, el := range all {
		switch {
		case !shown[i]:
			hidden = append(hidden, el)
		case i < nl:
			leading = append(leading, el)
		default:
			trailing = append(trailing, el)
		}
	}
	return leading, trailing, hidden, max(0, avail-total())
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
