package datagrid

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (g *DataGrid) WebNode() dom.Node {
	wrap := dom.El("div", dom.Attrs{"style": dom.CSS(g.st, false) + dom.ViewportCSS})
	table := dom.El("table", dom.Attrs{"aria-label": g.label, "class": "g-grid"})
	head := dom.El("tr", nil)
	if g.checks {
		head = head.Add(dom.El("th", nil, "Select"))
	}
	for _, col := range g.order {
		c := g.cols[col]
		var label any = c.Title
		if c.Sortable {
			label = dom.Button(c.Title, func() { g.toggleSort(col, false) })
		}
		th := dom.El("th", dom.Attrs{"scope": "col"}, label)
		if c.Filterable && g.filterRow {
			th = th.Add(dom.El("input", dom.Attrs{"type": "search", "aria-label": "Filter " + c.Title, "value": g.filters[c.Key], "oninput": func(v string) { g.SetFilter(c.Key, v) }}))
		}
		head = head.Add(th)
	}
	body := dom.El("tbody", nil)
	count := g.count()
	v := &g.web
	height := max(1, g.rowH)
	start := min(count, max(0, (v.Top-g.headerH)/height-4))
	end := min(count, (v.Top+v.HeightOrDefault())/height+5)
	table = table.With("aria-rowcount", count+1).With("style", fmt.Sprintf("--g-row-height:%dpx", height))
	body = body.Add(dom.Spacer(start*height, true))
	forRow := func(i int) dom.Attrs {
		return dom.Attrs{"aria-rowindex": i + 2, "data-g-key": i, "style": fmt.Sprintf("height:%dpx", height)}
	}

	for i := start; i < end; i++ {
		row, grp := g.at(i)
		if grp != nil {
			body = body.Add(dom.El("tr", forRow(i), dom.El("th", dom.Attrs{"colspan": len(g.order) + 1}, dom.Button(fmt.Sprint(grp.value), func() { g.SetGroupOpen(grp.value, g.collapsed[grp.value]) }))))
			continue
		}
		var key any = row
		if src, ok := g.src.(Keyer); ok {
			key = src.Key(row)
		}
		tr := dom.El("tr", forRow(i)).With("class", "g-row").With("aria-selected", g.Selected(row)).With("data-g-key", fmt.Sprint("row-", key))
		if g.checks {
			tr = tr.Add(dom.El("td", nil, dom.El("input", dom.Attrs{"type": "checkbox", "checked": g.Selected(row), "aria-label": fmt.Sprint("Select row ", i+1), "onchange": dom.Bind(func() { g.toggle(i) }, g.onSelect != nil)})))
		} else if g.onSelect != nil {
			tr = tr.With("onclick", func() { g.Select(row) }).With("tabindex", 0)
		}
		if g.onActivate != nil {
			tr = tr.With("ondblclick", func() { g.onActivate(row) })
		}
		for _, col := range g.order {
			c := g.cols[col]
			v := g.src.Value(row, c.Key)
			var child any = fmt.Sprint(v)
			if c.Cell != nil {
				child = c.Cell(row, v)
			} else if c.Format != nil {
				child = c.Format(v)
			}
			if c.Editor != EditNone && g.onEdit != nil {
				field := dom.El("input", dom.Attrs{"aria-label": c.Title, "value": editText(c.Editor, v), "onchange": func(value string) {
					if next, err := parseEdit(c.Editor, value); err == nil {
						g.onEdit(row, c.Key, next)
					}
				}})
				switch c.Editor {
				case EditCheckbox:
					checked, _ := v.(bool)
					field = field.With("type", "checkbox").With("checked", checked).With("onchange", func(b bool) { g.onEdit(row, c.Key, b) })
				case EditDate:
					field = field.With("type", "date")
				case EditNumber:
					field = field.With("type", "number")
				case EditSelect:
					field.Tag = "select"
					for _, opt := range c.Options {
						field = field.Add(dom.El("option", dom.Attrs{"selected": fmt.Sprint(v) == opt}, opt))
					}
				}
				child = field
			}
			tr = tr.Add(dom.El("td", nil, dom.El("div", dom.Attrs{"class": "g-grid-cell"}, child)))
		}
		body = body.Add(tr)
	}
	body = body.Add(dom.Spacer((count-end)*height, true))
	return v.Observe(wrap.Add(table.Add(dom.El("thead", nil, head), body)), nil)
}
