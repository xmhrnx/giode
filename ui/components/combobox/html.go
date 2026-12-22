package combobox

import (
	"context"
	"time"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (l *List) WebNode() dom.Node {
	n := dom.El("div", dom.Attrs{"class": "g-menu"})
	if l.Loading {
		return n.Add(l.LoadingText)
	}
	if l.Err != nil {
		return n.Add(l.Err.Error())
	}
	if len(l.Items) == 0 {
		return n.Add(l.EmptyText)
	}
	for i, o := range l.Items {
		n = n.Add(dom.Button([]any{o.Icon, o.text(), " ", o.Detail}, nil).With("disabled", o.Disabled).With("aria-pressed", i == l.Index).With("data-g-select", true).With("onclick", dom.Bind(func() {
			l.Index = i
			if l.OnPick != nil {
				l.OnPick(o)
			}
		}, l.OnPick != nil)))
	}
	return n
}

func (f *fetcher) webQuery(s string) {
	f.request(s, len([]rune(s)) >= f.minChars, time.Now())
	if !f.waiting {
		return
	}
	f.waiting = false
	query := f.query
	f.mu.Lock()
	gen := f.gen
	ctx, cancel := context.WithCancel(context.Background())
	f.cancel = cancel
	f.mu.Unlock()
	go func() {
		defer cancel()
		select {
		case <-ctx.Done():
			return
		case <-time.After(f.debounce):
		}
		items, err := f.fn(ctx, query)
		f.mu.Lock()
		if f.gen == gen {
			f.result = items
			f.err = err
		}
		f.mu.Unlock()
		dom.Invalidate()
	}()
}

func (f *fetcher) webOptions(options []Option) []Option {
	if f.fn == nil {
		return options
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.result
}

func (c *Combobox) WebNode() dom.Node {
	field := c.field.WebNode()
	var labels []string
	opts := c.src.webOptions(c.options)
	for _, o := range opts {
		if !o.Disabled {
			labels = append(labels, o.text())
		}
	}
	if c.src.fn != nil {
		field = field.With("oninput", func(s string) { c.field.ChangeText(s); c.src.webQuery(s) })
	}
	field = field.With("onchange", dom.Bind(func(v string) {
		for _, o := range opts {
			if !o.Disabled && o.text() == v {
				c.pick(o)
				return
			}
		}
		c.hasValue = false
	}, c.onSelect != nil || c.src.fn != nil))
	return dom.Suggestions(field, labels)
}

func (m *MultiSelect) WebNode() dom.Node {
	n := dom.Styled("div", m.st).With("data-g-filter", true)
	opts := m.src.webOptions(m.options)
	input := dom.El("input", dom.Attrs{"type": "search", "aria-label": "Filter options", "placeholder": "Search"})
	if m.src.fn != nil {
		input = input.With("oninput", m.src.webQuery)
	}
	if m.creatable {
		input = input.With("onchange", func(v string) {
			if m.create(v) {
				m.field.SetText("")
			}
		})
	}
	n = n.Add(input)
	seen := map[string]bool{}
	for _, o := range append(append([]Option{}, m.values...), opts...) {
		if seen[o.Value] {
			continue
		}
		seen[o.Value] = true
		check := dom.El("input", dom.Attrs{"type": "checkbox", "checked": m.has(o.Value), "disabled": o.Disabled || !m.has(o.Value) && m.full(), "onchange": dom.Bind(func(b bool) {
			if b {
				m.add(o)
			} else {
				m.remove(o.Value)
			}
		}, m.onChange != nil || m.max > 0)})
		n = n.Add(dom.El("label", dom.Attrs{"data-option": o.text()}, check, o.text()))
	}
	return n
}

func (m *Mentions) WebNode() dom.Node {
	field := m.field.WebNode()
	field = field.With("oninput", func(s string) {
		m.field.ChangeText(s)
		n := len([]rune(s))
		m.field.SetSelection(n, n)
		m.update()
		if m.open && m.src.fn != nil {
			m.src.webQuery(m.query)
		}
	})
	n := dom.El("div", nil, field)
	if m.open {
		if m.src.fn != nil {
			m.list.Items = m.src.webOptions(nil)
		}
		n = n.Add(&m.list)
	}
	return n
}
