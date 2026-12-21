package text

import (
	"fmt"

	"github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// WebNode describes the element for HTML rendering.
func (t *TextElement) WebNode() webdom.Node {
	n := webdom.Node{Tag: "span", Children: []any{t.str}}
	if t.st != nil {
		n.Attrs = map[string]any{"style": webdom.CSS(*t.st, false)}
	}
	return n
}

func (r *RichTextElement) WebNode() webdom.Node {
	n := webdom.Styled("span", r.st)
	if r.floatStart != nil {
		n.Tag = "div"
		n = n.With("style", webdom.CSS(r.st, false)+";display:flow-root").Add(webdom.El("div", webdom.Attrs{"style": fmt.Sprintf("float:inline-start;margin-inline-end:%gpx", float64(r.st.Gap))}, r.floatStart))
	}
	for _, s := range r.spans {
		child := webdom.Styled("span", styles.Styles{Color: s.st.Color, Background: s.st.Background, FontSize: s.st.FontSize, FontWeight: s.st.FontWeight, FontStyle: s.st.FontStyle, FontFamily: s.st.FontFamily, TextDecoration: s.st.TextDecoration}, s.text, s.el)
		if s.el != nil {
			child.Children = []any{s.el}
			child = child.With("style", "display:inline-block;vertical-align:baseline")
			if s.text != "" {
				child = child.With("aria-label", s.text)
			}
		}
		if s.url != "" {
			child.Tag = "a"
			child = child.With("href", s.url)
			if r.onLink != nil {
				child = child.With("onclick", func() { r.onLink(s.url) })
			}
		}
		n = n.Add(child)
	}
	return n
}

func (a *selectionAreaEl) WebNode() webdom.Node {
	return webdom.El("div", webdom.Attrs{"style": "user-select:text"}, a.child)
}
