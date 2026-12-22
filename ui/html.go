package ui

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

func (t *ToggleElement) WebNode() dom.Node {
	n := t.PressableElement.WebNode()
	if t.radio {
		return dom.El("label", nil, dom.El("input", dom.Attrs{"type": "radio", "checked": t.active, "onchange": dom.Bind(t.Click, t.changed != nil || t.clicked != nil)}), n.Attrs["aria-label"])
	}
	if t.changed == nil && t.clicked == nil {
		// Synchronize the final value even if several clicks preceded startup.
		n = n.With("onclick", dom.Bind(t.SetChecked, false))
	}
	return n.With("data-g-toggle", true).With("aria-pressed", t.active)
}

func (r *RatingElement) WebNode() dom.Node {
	labels := make([]any, len(r.buttons))
	for i := range labels {
		labels[i] = dom.El("span", dom.Attrs{"aria-label": fmt.Sprintf("%d stars", i+1)}, "★")
	}
	return dom.Choices(r.st, labels, r.selected-1, r.changed != nil, func(i int) { r.Change(i + 1) }).With("class", "g-group g-choices g-rating")
}

func (f *PatternField) WebNode() dom.Node { return f.field.WebNode() }
func (p *PathSelector) WebNode() dom.Node {
	var options []any
	var paths [][]int
	var add func([]ChoiceNode, string, []int)
	add = func(nodes []ChoiceNode, prefix string, path []int) {
		for i, n := range nodes {
			next := append(slices.Clone(path), i)
			label := prefix + n.Label
			options = append(options, dom.El("option", dom.Attrs{"value": len(paths), "selected": slices.Equal(p.path, next), "disabled": n.Disabled}, label))
			paths = append(paths, next)
			if !n.Disabled {
				add(n.Children, label+" / ", next)
			}
		}
	}
	add(p.nodes, "", nil)
	return dom.Styled("select", p.st, options).With("onchange", dom.Bind(func(s string) {
		if i, err := strconv.Atoi(s); err == nil && i >= 0 && i < len(paths) {
			p.setPath(paths[i])
		}
	}, p.changed != nil))
}

func (p *PagesElement) WebNode() dom.Node {
	var labels, panels []any
	for i, page := range p.pages {
		var label any = i + 1
		if i < len(p.steps) {
			label = p.steps[i].WebNode().Children
		}
		labels = append(labels, label)
		panels = append(panels, page)
	}
	return dom.Panels(p.st, labels, panels, p.selected, p.changed != nil, p.Choose)
}

func (p *PeriodPickerElement) WebNode() dom.Node {
	kind, format := "date", time.DateOnly
	switch p.unit {
	case periodMonth, periodQuarter:
		kind, format = "month", "2006-01"
	case periodYear:
		kind, format = "number", "2006"
	}
	value := ""
	if !p.selected.IsZero() {
		value = p.selected.Format(format)
	}
	return dom.Styled("input", p.st).With("type", kind).With("aria-label", "Period").With("value", value).With("onchange", dom.Bind(func(raw string) {
		if v, err := time.ParseInLocation(format, raw, p.at.Location()); err == nil {
			p.Choose(v)
		}
	}, p.changed != nil || p.unit == periodQuarter || p.unit == periodWeek))
}

func (p *PopoverElement) WebNode() dom.Node {
	class := "g-popover"
	if p.hover {
		class += " g-hover"
	}
	return dom.El("details", dom.Attrs{"class": class, "open": p.open, "ontoggle": dom.Bind(p.SetOpen, p.changed != nil)}, dom.El("summary", nil, p.webTrigger), dom.El("div", nil, p.content))
}

func (m *ModalsElement) WebNode() dom.Node {
	n := m.dialog.WebNode()
	if m.visible {
		n.Children[0] = dom.Button("×", nil).With("aria-label", "Close").With("data-g-close", true).With("onclick", dom.Bind(m.Close, len(m.stack) > 1))
	}
	return n
}

func (r *ResourceViews) WebNode() dom.Node {
	n := dom.Styled("div", r.st).With("class", "g-resources")
	for i, v := range r.views {
		n = n.Add(dom.El("section", nil, dom.El("h2", nil, r.names[i]), v))
	}
	return n
}

func (r *RollingNumberElement) WebNode() dom.Node {
	return NumberFormatter(r.target, r.decimals, r.st...).WebNode()
}

func (t *TrackElement) WebNode() dom.Node {
	input := func(high bool) dom.Node {
		maxValue := 1
		value := t.Value()
		if t.circular {
			maxValue = 360
		}
		label := "Value"
		if t.two {
			label = "Minimum"
		}
		if high {
			value = t.high
			label = "Maximum"
		}
		n := dom.El("input", dom.Attrs{"type": "range", "min": 0, "max": maxValue, "value": value, "step": "any", "aria-label": label, "oninput": dom.Bind(func(s string) {
			f, err := strconv.ParseFloat(s, 32)
			if err != nil {
				return
			}
			v := float32(f)
			if high {
				t.ChangeRange(t.low, v)
			} else if t.two {
				t.ChangeRange(v, t.high)
			} else {
				t.Change(v)
			}
		}, t.changed != nil || t.ranged != nil)})
		return n
	}
	n := dom.Styled("div", t.st).With("class", "g-track")
	if t.webBefore != nil || t.webAfter != nil {
		n = n.With("class", "g-compare").Add(dom.Image(t.webAfter, "After", Styles{}), dom.Image(t.webBefore, "Before", Styles{}).With("style", fmt.Sprintf("clip-path:inset(0 %g%% 0 0)", 100-100*t.low)))
		return n.Add(input(false).With("data-g-compare", true))
	}
	if t.webHue {
		n = n.With("class", "g-track g-hue")
	}
	n = n.Add(input(false))
	if t.two {
		n = n.Add(input(true))
	}
	return n
}

func webOptionList(native Element, l *ComboboxList) Element {
	return dom.Alternative(native, l.WebNode)
}

func cover(visible bool, content, indicator Element, st []Styles) Element {
	return dom.Alternative(nativeCover(visible, content, indicator, st), func() dom.Node { return webCover(visible, content, indicator, st) })
}

func webCover(visible bool, content, indicator Element, st []Styles) dom.Node {
	n := dom.El("div", dom.Attrs{"class": "g-cover"}, dom.El("div", dom.Attrs{"inert": visible}, content))
	if visible {
		n = n.Add(dom.Styled("div", styles.Merge(Styles{}, st...), indicator).With("class", "g-shield"))
	}
	return n
}
