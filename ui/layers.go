package ui

import (
	"fmt"
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"
	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// Portal draws the children in the window's overlay pass.
func Portal(st Styles, children ...Element) Element {
	return dom.Alternative(nativePortal(st, children...), func() dom.Node { return dom.Styled("div", st, children).With("class", "g-portal") })
}

func nativePortal(st Styles, children ...Element) Element {
	return Raw(func(gtx Context) Dimensions {
		if !elements.Measuring() {
			kit.MarkLive()
			elements.RegisterOverlay(func() Element { return Stack(st, children...) })
		}
		return Dimensions{}
	})
}

// Affix positions content a fixed distance from the window's upper left.
func Affix(x, y int, content Element) Element {
	return dom.Alternative(nativeAffix(x, y, content), func() dom.Node {
		return dom.El("div", dom.Attrs{"style": fmt.Sprintf("position:fixed;left:%dpx;top:%dpx", x, y)}, content)
	})
}

func nativeAffix(x, y int, content Element) Element {
	return Raw(func(gtx Context) Dimensions {
		if !elements.Measuring() {
			kit.MarkLive()
			anchor := image.Pt(gtx.Dp(unit.Dp(x)), gtx.Dp(unit.Dp(y)))
			elements.RegisterPortalAt(gtx, anchor, false, func() Element { return content })
		}
		return Dimensions{}
	})
}

// ActionBar floats a group of actions at the bottom of the window.
func ActionBar(open bool, st Styles, children ...Element) Element {
	return dom.Alternative(nativeActionBar(open, st, children...), func() dom.Node {
		return dom.Styled("div", st, children).With("role", "toolbar").With("class", "g-group").With("hidden", !open)
	})
}

func nativeActionBar(open bool, st Styles, children ...Element) Element {
	if !open {
		return Raw(func(Context) Dimensions { return Dimensions{} })
	}
	return Portal(Styles{Width: -1, Height: -1, Justify: JustifyEnd, Align: AlignCenter, Padding: UniformInset(16)}, Group(styles.Merge(panelDefaults(), st), children...))
}

// Overlay dims its content and blocks presses while visible.
func Overlay(visible bool, content Element, st ...Styles) Element {
	return cover(visible, content, nil, st)
}

// LoadingOverlay shields busy content with a centered activity indicator.
func LoadingOverlay(visible bool, content Element, st ...Styles) Element {
	return cover(visible, content, Loader(), st)
}
func nativeCover(visible bool, content, indicator Element, st []Styles) Element {
	if !visible {
		return content
	}
	shield := Pressable(func(PressState) Element {
		s := styles.Merge(Styles{Width: -1, Height: -1, Background: Alpha("theme.background", .7)}, st...)
		if indicator == nil {
			return Box(s)
		}
		return Center(s, indicator)
	}).Focusable(false).OnClick(func(ClickEvent) {})
	return Raw(func(gtx Context) Dimensions {
		dims := content.Layout(gtx)
		gtx.Constraints = layout.Exact(dims.Size)
		shield.Layout(gtx)
		return dims
	})
}

// Collapsible removes hidden content from layout and input.
func Collapsible(open bool, content Element) Element {
	return dom.Alternative(nativeCollapsible(open, content), func() dom.Node { return dom.El("div", dom.Attrs{"hidden": !open}, content) })
}

func nativeCollapsible(open bool, content Element) Element {
	if open {
		return content
	}
	return Raw(func(Context) Dimensions { return Dimensions{} })
}

// FocusTrap restricts Tab traversal and restores focus on deactivation.
// Keep the returned element mounted while changing active.
func FocusTrap(active *bool, content Element) Element {
	return dom.Alternative(nativeFocusTrap(active, content), func() dom.Node { return dom.El("div", dom.Attrs{"data-g-trap": active != nil && *active}, content) })
}

func nativeFocusTrap(active *bool, content Element) Element {
	var scope kit.FocusScope
	return Raw(func(gtx Context) Dimensions {
		if elements.Measuring() {
			return content.Layout(gtx)
		}
		kit.MarkLive()
		if active != nil && !*active {
			scope.Release(gtx)
			return content.Layout(gtx)
		}
		pop := kit.PushFocusScope(&scope)
		d := content.Layout(gtx)
		pop()
		scope.Trap(gtx)
		return d
	})
}

// Toolbar supports arrow navigation between focusable children.
func Toolbar(st Styles, children ...Element) Element {
	return dom.Alternative(nativeToolbar(st, children...), func() dom.Node {
		return dom.Styled("div", st, children).With("role", "toolbar").With("class", "g-group")
	})
}

func nativeToolbar(st Styles, children ...Element) Element {
	body := Group(st, children...)
	var tags []any
	return AccessibleGroup(SemanticNode{Kind: SemanticToolbar}, Raw(func(gtx Context) Dimensions {
		if elements.Measuring() {
			return body.Layout(gtx)
		}
		tags = tags[:0]
		pop := kit.PushFocusRecord(&tags)
		dims := body.Layout(gtx)
		pop()
		for i, t := range tags {
			if !gtx.Focused(t) {
				continue
			}
			for {
				ev, ok := gtx.Event(key.Filter{Focus: t, Name: key.NameLeftArrow}, key.Filter{Focus: t, Name: key.NameRightArrow})
				if !ok {
					break
				}
				e := ev.(key.Event)
				if e.State != key.Press {
					continue
				}
				delta := 1
				if (e.Name == key.NameLeftArrow) != kit.RTL(gtx) {
					delta = -1
				}
				gtx.Execute(key.FocusCmd{Tag: tags[(i+len(tags)+delta)%len(tags)]})
			}
			break
		}
		return dims
	}))
}

// PopoverElement anchors a floating panel to its trigger.
type PopoverElement struct {
	webTrigger  Element
	trigger     *PressableElement
	button      interface{ Activations() uint64 }
	outside     int
	content     Element
	open, hover bool
	leave       time.Time
	changed     func(bool)
}

// Popover toggles a floating panel when the trigger is activated.
func Popover(trigger, content Element, st ...Styles) *PopoverElement {
	p := &PopoverElement{webTrigger: trigger, content: Paper(styles.Merge(panelDefaults(), st...), content)}
	p.trigger = Pressable(func(PressState) Element { return trigger })
	if b, ok := trigger.(interface{ Activations() uint64 }); ok {
		p.button = b
		p.trigger.Focusable(false)
	} else {
		p.trigger.OnClick(func(ClickEvent) { p.SetOpen(!p.open) })
	}
	return p
}

// HoverCard opens a floating panel while the pointer is above its target or panel.
func HoverCard(trigger, content Element, st ...Styles) *PopoverElement {
	p := Popover(trigger, content, st...)
	p.hover = true
	panel := p.content
	p.content = Pressable(func(PressState) Element { return panel }).Focusable(false)
	return p
}
func (p *PopoverElement) SetOpen(v bool) {
	if p.open == v {
		return
	}
	p.open = v
	if p.changed != nil {
		p.changed(v)
	}
}
func (p *PopoverElement) Opened() bool {
	dom.Observe(p)
	return p.open
}
func (p *PopoverElement) OnChange(fn func(bool)) *PopoverElement { p.changed = fn; return p }
func (p *PopoverElement) Layout(gtx Context) Dimensions {
	origin := elements.AbsolutePosition()
	var clicks uint64
	if p.button != nil {
		clicks = p.button.Activations()
	}
	dims := p.trigger.Layout(gtx)
	if elements.Measuring() {
		return dims
	}
	kit.MarkLive()
	if p.button != nil && clicks != p.button.Activations() {
		p.SetOpen(!p.open)
	}
	if p.hover {
		if p.trigger.Hovered() || p.content.(*PressableElement).Hovered() {
			p.SetOpen(true)
			p.leave = time.Time{}
		} else if p.open {
			if p.leave.IsZero() {
				p.leave = gtx.Now.Add(200 * time.Millisecond)
			}
			if gtx.Now.Before(p.leave) {
				kit.RequestFrameAt(gtx, p.leave)
			} else {
				p.SetOpen(false)
			}
		}
	}
	if p.open {
		elements.HandleDismiss(func() { p.SetOpen(false) })
		if !p.hover {
			elements.RegisterOverlay(func() Element { return Raw(p.layoutOutside) })
		}
		elements.RegisterPortalAround(gtx, image.Rectangle{Max: dims.Size}.Add(origin), gtx.Dp(5), elements.PlaceBelow, func() Element { return p.content })
	}
	return dims
}

// A full-window input area below the portal consumes the dismissing press.
// The panel and its controls are drawn above it.
func (p *PopoverElement) layoutOutside(gtx Context) Dimensions {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &p.outside, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press {
			p.SetOpen(false)
			kit.RequestFrame(gtx)
		}
	}
	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &p.outside)
	return Dimensions{}
}

// ComboboxPopover attaches a selection menu to an arbitrary trigger.
func ComboboxPopover(options []ComboOption, onSelect func(ComboOption), trigger Element) *PopoverElement {
	var list ComboboxList
	list.SetItems(options)
	panel := Raw(func(gtx Context) Dimensions { return list.Layout(gtx, min(gtx.Dp(280), gtx.Constraints.Max.X)) })
	p := Popover(trigger, webOptionList(panel, &list))
	list.OnPick = func(o ComboOption) {
		p.SetOpen(false)
		if onSelect != nil {
			onSelect(o)
		}
	}
	return p
}

// EmojiPickerPopover attaches an emoji panel to a trigger.
func EmojiPickerPopover(onPick func(string), trigger Element) *PopoverElement {
	picker := EmojiPicker()
	p := Popover(trigger, picker)
	picker.OnPick(func(v string) {
		p.SetOpen(false)
		if onPick != nil {
			onPick(v)
		}
	})
	return p
}

// EmojiPickerInput inserts chosen emoji at the editor's caret.
func EmojiPickerInput(placeholder string, onChange func(string), st ...Styles) Element {
	field := Input.Text(placeholder, Styles{FlexGrow: 1}).OnChange(onChange)
	picker := EmojiPickerPopover(func(s string) { field.InsertText(s); field.Focus() }, Text("☺", Styles{FontSize: 22}))
	return Row(styles.Merge(Styles{Gap: 6}, st...), field, picker)
}

// ColorInput combines a color string field with a picker.
func ColorInput(value string, onChange func(string), st ...Styles) Element {
	return dom.Alternative(nativeColorInput(value, onChange, st...), func() dom.Node { return ColorPicker(value, st...).OnChange(onChange).WebNode() })
}

func nativeColorInput(value string, onChange func(string), st ...Styles) Element {
	field := Input.Text("Color", Styles{FlexGrow: 1})
	picker := ColorPicker(value)
	field.SetText(value)
	picker.OnChange(func(v string) {
		field.SetText(v)
		if onChange != nil {
			onChange(v)
		}
	})
	field.OnChange(func(v string) {
		picker.SetValue(v)
		if onChange != nil {
			onChange(v)
		}
	})
	swatch := Raw(func(gtx Context) Dimensions { return ColorSwatch(picker.Value()).Layout(gtx) })
	return Row(styles.Merge(Styles{Gap: 8}, st...), field, Popover(swatch, picker))
}

// Spoiler clips tall content until the reader expands it.
func Spoiler(maxHeight int, content Element, st ...Styles) Element {
	return dom.Alternative(nativeSpoiler(maxHeight, content, st...), func() dom.Node {
		return dom.Styled("div", styles.Merge(Styles{}, st...), dom.El("div", dom.Attrs{"style": fmt.Sprintf("max-height:%dpx;overflow:hidden", maxHeight)}, content), dom.Button("Show more", nil).With("aria-expanded", false).With("data-g-spoiler", maxHeight))
	})
}

func nativeSpoiler(maxHeight int, content Element, st ...Styles) Element {
	expanded := false
	button := Button("Show more").Variant(VariantGhost).OnClick(func() { expanded = !expanded })
	return Raw(func(gtx Context) Dimensions {
		limit := gtx.Dp(unit.Dp(max(1, maxHeight)))
		body := Raw(func(gtx Context) Dimensions {
			m := gtx
			m.Constraints.Max.Y = 1000000
			if !expanded {
				defer clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, limit)}.Push(gtx.Ops).Pop()
			}
			d := content.Layout(m)
			if !expanded {
				d.Size.Y = min(d.Size.Y, limit)
			}
			d.Size = gtx.Constraints.Constrain(d.Size)
			return d
		})
		m := gtx
		m.Constraints.Max.Y = 1000000
		m.Constraints.Min = image.Point{}
		if elements.Measure(m, content).Size.Y <= limit {
			return content.Layout(gtx)
		}
		if expanded {
			button.Label("Show less")
		} else {
			button.Label("Show more")
		}
		return Stack(styles.Merge(Styles{Gap: 4, Width: -1}, st...), body, button).Layout(gtx)
	})
}

// Scroller adds previous and next buttons to a horizontal viewport.
func Scroller(st Styles, children ...Element) Element {
	area := Scroll(func() Element { return Row(Styles{Gap: 8}, children...) }, Styles{FlexGrow: 1}).Axis(Horizontal)
	prev := Button("‹").Variant(VariantGhost).OnClick(func() { area.ScrollBy(-160, 0) })
	next := Button("›").Variant(VariantGhost).OnClick(func() { area.ScrollBy(160, 0) })
	return Row(styles.Merge(Styles{Width: -1, Gap: 4}, st), prev, area, next)
}

// OverflowList fits the leading children and moves the rest into a popover.
func OverflowList(st Styles, children ...Element) Element {
	return dom.Alternative(nativeOverflowList(st, children...), func() dom.Node { return dom.Styled("div", st, children).With("class", "g-group g-overflow") })
}

func nativeOverflowList(st Styles, children ...Element) Element {
	var hidden []Element
	more := Popover(Text("More …", Styles{Color: "theme.primary"}), Raw(func(gtx Context) Dimensions { return Stack(Styles{Gap: 6}, hidden...).Layout(gtx) }))
	return Raw(func(gtx Context) Dimensions {
		g := gtx
		g.Constraints.Min = image.Point{}
		gap := gtx.Dp(unit.Dp(st.Gap))
		used := 0
		reserve := elements.Measure(g, more).Size.X + gap
		items := make([]Element, 0, len(children))
		for i, c := range children {
			w := elements.Measure(g, c).Size.X
			if i == len(children)-1 {
				reserve = 0
			}
			if used+w+reserve > g.Constraints.Max.X {
				hidden = children[i:]
				items = append(items, more)
				break
			}
			items = append(items, c)
			used += w + gap
		}
		return Row(st, items...).Layout(gtx)
	})
}

// FloatingWindow creates a movable panel with a title bar.
func FloatingWindow(title string, st Styles, children ...Element) Element {
	return dom.Alternative(nativeFloatingWindow(title, st, children...), func() dom.Node {
		return dom.Styled("section", st, dom.El("header", dom.Attrs{"data-g-move": true}, title), children).With("class", "g-floating")
	})
}

func nativeFloatingWindow(title string, st Styles, children ...Element) Element {
	pos, base := image.Pt(20, 20), image.Point{}
	handle := Pressable(func(PressState) Element {
		return Text(title, Styles{FontWeight: "semibold", Width: -1, Padding: UniformInset(8)})
	}).
		OnDragStart(func(DragEvent) { base = pos }).
		OnDragMove(func(e DragEvent) { pos = base.Add(image.Pt(int(e.DeltaDp.X), int(e.DeltaDp.Y))) })
	body := Card(styles.Merge(Styles{Width: 340}, st), append([]Element{handle, Divider()}, children...)...)
	return Raw(func(gtx Context) Dimensions { return Affix(pos.X, pos.Y, body).Layout(gtx) })
}

// Notifications manages timed notification messages.
func Notifications(st ...Styles) *ToasterElement { return Toaster(st...) }

// ModalsElement presents the last dialog in its stack.
type ModalsElement struct {
	stack   []Element
	visible bool
	dialog  *DialogElement
}

// Modals creates a stack of dialogs. Mount it once in the window.
func Modals(st ...Styles) *ModalsElement {
	m := new(ModalsElement)
	m.dialog = Dialog(&m.visible, func() Element {
		if len(m.stack) == 0 {
			return Space()
		}
		return m.stack[len(m.stack)-1]
	}, st...)
	return m
}
func (m *ModalsElement) Open(content Element) { m.stack = append(m.stack, content); m.visible = true }
func (m *ModalsElement) Close() {
	if len(m.stack) > 0 {
		m.stack[len(m.stack)-1] = nil
		m.stack = m.stack[:len(m.stack)-1]
	}
	m.visible = len(m.stack) > 0
}
func (m *ModalsElement) Layout(gtx Context) Dimensions {
	if !m.visible && len(m.stack) > 0 && !elements.Measuring() {
		m.Close()
	}
	return m.dialog.Layout(gtx)
}
func (m *ModalsElement) OutOfFlow() {}
