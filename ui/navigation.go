package ui

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// PagesElement manages one visible page, with optional numbered steps.
type PagesElement struct {
	pages         []Element
	selected      int
	stepper, loop bool
	next, back    *ButtonElement
	steps         []*ButtonElement
	changed       func(int)
	st            Styles
}

// Carousel shows one slide and previous and next controls.
func Carousel(st Styles, children ...Element) *PagesElement {
	p := &PagesElement{pages: children, st: styles.Merge(Styles{Gap: 10, Width: -1}, st), loop: true}
	p.next = Button("Next").OnClick(p.Next)
	p.back = Button("Back").Variant(VariantGhost).OnClick(p.Previous)
	return p
}

// Stepper presents sequential content with direct step navigation.
func Stepper(st Styles, children ...Element) *PagesElement {
	p := Carousel(st, children...)
	p.stepper = true
	p.loop = false
	for i := range children {
		p.steps = append(p.steps, Button(fmt.Sprint(i+1)).OnClick(func() { p.Choose(i) }))
	}
	return p
}
func (p *PagesElement) Labels(labels ...string) *PagesElement {
	for i, label := range labels {
		if i < len(p.steps) {
			p.steps[i].Label(label)
		}
	}
	return p
}
func (p *PagesElement) Loop(loop bool) *PagesElement { p.loop = loop; return p }
func (p *PagesElement) Current() int {
	dom.Observe(p)
	return p.selected
}
func (p *PagesElement) SetCurrent(index int)                { p.selected = max(0, min(index, len(p.pages)-1)) }
func (p *PagesElement) OnChange(fn func(int)) *PagesElement { p.changed = fn; return p }
func (p *PagesElement) Choose(i int) {
	n := len(p.pages)
	if n == 0 {
		return
	}
	if p.loop {
		i = ((i % n) + n) % n
	}
	old := p.selected
	p.SetCurrent(i)
	if old != p.selected && p.changed != nil {
		p.changed(p.selected)
	}
}
func (p *PagesElement) Next()     { p.Choose(p.selected + 1) }
func (p *PagesElement) Previous() { p.Choose(p.selected - 1) }
func (p *PagesElement) Layout(gtx Context) Dimensions {
	n := len(p.pages)
	if n == 0 {
		return Dimensions{}
	}
	var body []Element
	if p.stepper {
		steps := make([]Element, n)
		for i, b := range p.steps {
			v := VariantGhost
			if i == p.selected {
				v = VariantContained
			}
			steps[i] = b.Variant(v)
		}
		body = append(body, Group(Styles{}, steps...))
	}
	body = append(body, p.pages[p.selected])
	if n > 1 {
		p.back.Disabled(!p.loop && p.selected == 0)
		p.next.Disabled(!p.loop && p.selected == n-1)
		body = append(body, Row(Styles{Width: -1, Justify: JustifySpaceBetween}, p.back, Text(fmt.Sprintf("%d / %d", p.selected+1, n)), p.next))
	}
	return Stack(p.st, body...).Layout(gtx)
}

// Lightbox presents media slides in a dismissible dialog.
func Lightbox(open *bool, st Styles, children ...Element) *DialogElement {
	pages := Carousel(Styles{}, children...)
	close := CloseButton().OnClick(func() { *open = false })
	return Dialog(open, func() Element { return Stack(Styles{Gap: 8}, close, pages) }, st)
}

// Tour presents a sequence of instructional panels with a finish action.
func Tour(open *bool, st Styles, children ...Element) *DialogElement {
	pages := Stepper(Styles{}, children...)
	finish := Button("Finish").OnClick(func() { *open = false; pages.SetCurrent(0) })
	return Dialog(open, func() Element {
		if pages.Current() >= len(children)-1 {
			return Stack(Styles{Gap: 12}, pages, finish)
		}
		return pages
	}, st)
}

// TableOfContents navigates by a zero-based heading index.
func TableOfContents(headings []string, onSelect func(int), st ...Styles) Element {
	var links []Element
	for i, label := range headings {
		links = append(links, NavLink(label).OnClick(func() {
			if onSelect != nil {
				onSelect(i)
			}
		}))
	}
	return Stack(styles.Merge(Styles{Gap: 4}, st...), links...)
}

// FloatingIndicator draws a selection rule beneath the active child.
func FloatingIndicator(active int, st Styles, children ...Element) *BoxElement {
	items := make([]Element, len(children))
	for i, c := range children {
		color := "transparent"
		if i == active {
			color = "theme.primary"
		}
		items[i] = Stack(Styles{Gap: 5}, c, Box(Styles{Width: -1, Height: 3, Background: color, BorderRadius: 2}))
	}
	return SimpleGrid(max(1, len(items)), st, items...)
}

// Dropzone accepts drags and highlights the drop location.
func Dropzone(content Element, st ...Styles) *DropTargetElement {
	return DropTarget(func(d DropState) Element {
		s := styles.Merge(Styles{Width: -1, MinHeight: 84, BorderWidth: 1, BorderRadius: 10, BorderColor: "theme.border", Padding: UniformInset(12)}, st...)
		if d.Over {
			s.Background = Mix("theme.primary", "theme.surface", .12)
			s.BorderColor = "theme.primary"
		}
		return Center(s, content)
	})
}
