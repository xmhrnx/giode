package palette

import (
	"strings"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (p *Palette) WebNode() dom.Node {
	if !p.open {
		return dom.El("div", dom.Attrs{"hidden": true})
	}
	n := dom.El("dialog", dom.Attrs{"open": true, "data-g-filter": true, "aria-label": "Commands"}, dom.El("input", dom.Attrs{"type": "search", "aria-label": "Search commands"}), dom.Button("Close", nil).With("data-g-close", true).With("onclick", dom.Bind(func() { p.open = false }, false)))
	for _, cmd := range p.commands {
		n = n.Add(dom.Button([]any{cmd.Icon, cmd.Title, " ", cmd.Shortcut}, nil).With("disabled", cmd.Disabled).With("data-option", strings.Join(append([]string{cmd.Title, cmd.Group}, cmd.Keywords...), " ")).With("onclick", dom.Bind(func() { p.run(cmd.ID) }, cmd.Run != nil)))
	}
	return n
}
