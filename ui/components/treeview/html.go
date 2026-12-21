package treeview

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (t *Tree) WebNode() dom.Node {
	n := dom.Styled("ul", t.st).With("class", "g-tree")
	var branch func(Node, int) dom.Node
	branch = func(item Node, level int) dom.Node {
		key := item.Key()
		open := t.Expanded(key)
		state := RowState{Depth: level, Expanded: open, Selected: t.hasSelected && t.selected == key}
		var label any = fmt.Sprint(key)
		if t.draw != nil {
			label = t.draw(item, state)
		}
		if t.onSelect != nil || t.onActivate != nil {
			b := dom.Button(label, func() { t.selectNode(item) }).With("aria-pressed", state.Selected)
			if t.onActivate != nil {
				b = b.With("ondblclick", func() { t.onActivate(item) })
			}
			label = b
		}
		if !item.HasChildren() {
			return dom.El("li", nil, label)
		}
		dynamic := t.onExpand != nil || t.onCollapse != nil
		d := dom.El("details", dom.Attrs{"open": open, "ontoggle": dom.Bind(func(v bool) {
			if t.Expanded(key) != v {
				t.Expand(key, v)
			}
		}, dynamic)}, dom.El("summary", nil, label))
		if open || !dynamic {
			list := dom.El("ul", nil)
			for _, child := range item.Children() {
				list = list.Add(branch(child, level+1))
			}
			d = d.Add(list)
		}
		return dom.El("li", nil, d)
	}
	for _, root := range t.roots() {
		n = n.Add(branch(root, 0))
	}
	return n
}
