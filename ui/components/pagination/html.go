package pagination

import (
	"strconv"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (p *Pagination) WebNode() dom.Node {
	n := dom.Styled("nav", p.st).With("aria-label", "Pagination").With("class", "g-group").With("data-g-pages", p.total)
	link := func(label any, page int) dom.Node {
		btn := dom.Button(label, nil).With("data-g-page", page).With("disabled", page < 1 || page > p.total)
		if page == p.current {
			btn = btn.With("aria-current", "page")
		}
		return btn
	}
	if p.total <= 0 {
		return n
	}
	// Delegate to the nav so browser-created page buttons share a stable action.
	n = n.With("onclick", dom.Bind(func(value string) {
		if page, err := strconv.Atoi(value); err == nil {
			p.goTo(page)
		}
	}, p.onChange != nil))
	n = n.Add(link("Previous", p.current-1))
	for _, i := range p.windowed() {
		if i == 0 {
			n = n.Add("…")
		} else {
			n = n.Add(link(i, i))
		}
	}
	return n.Add(link("Next", p.current+1))
}
