package swipeable

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (s *Swipeable) WebNode() dom.Node {
	n := dom.El("div", dom.Attrs{"class": "g-swipe"})
	add := func(actions []Action) {
		for _, a := range actions {
			n = n.Add(dom.Button([]any{a.Icon, a.Label}, a.OnTap))
		}
	}
	add(s.leading)
	n = n.Add(dom.El("div", nil, s.content()))
	add(s.trailing)
	return n
}
