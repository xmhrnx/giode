package richedit

import (
	"encoding/json"
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/richdoc"
)

func (e *RichEditor) WebNode() dom.Node {
	n := dom.Styled("div", e.style).With("class", "g-editor")
	html := e.HTML()
	if e.readOnly {
		return n.Add(dom.HTML(html))
	}
	sel := e.Selection()
	field := dom.El("div", dom.Attrs{
		"contenteditable": "true", "role": "textbox", "aria-multiline": true, "aria-label": e.placeholder,
		"data-g-rich": fmt.Sprint(sel.Anchor.Block, " ", sel.Anchor.Offset, " ", sel.Head.Block, " ", sel.Head.Offset),
		"oninput":     dom.Bind(e.webInput, true),
		"onselect": dom.Bind(func(raw string) {
			var s richdoc.Selection
			if json.Unmarshal([]byte(raw), &s) == nil && s != e.Selection() {
				e.Select(s)
			}
		}, false),
	}, dom.HTML(html))
	if e.onSubmit != nil && e.submitOn != SubmitNone {
		field = field.With("data-g-submit", int(e.submitOn)).With("onkeydown", func(k string) {
			if k == "Enter" {
				e.onSubmit()
			}
		})
	}
	return n.Add(field)
}

func (e *RichEditor) webInput(raw string) {
	var msg struct {
		HTML      string
		Selection richdoc.Selection
	}
	if json.Unmarshal([]byte(raw), &msg) != nil {
		return
	}
	e.SelectAll()
	e.InsertHTML(msg.HTML)
	e.Select(msg.Selection)
}
