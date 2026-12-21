package glyph

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (g glyphEl) WebNode() dom.Node {
	glyphs := []string{"⌄", "⌃", "‹", "›", "✓", "×", "−", "+", "□", "❐", "⧉", "›", "‹", "▦", "◷", "⛶", "⊡"}
	label := ""
	if g.g >= 0 && int(g.g) < len(glyphs) {
		label = glyphs[g.g]
	}
	return dom.Styled("span", g.st, label).With("aria-hidden", true)
}

func (e sizedEl) WebNode() dom.Node {
	return dom.El("span", dom.Attrs{"style": fmt.Sprintf("display:inline-block;width:%dpx;height:%dpx", e.w, e.h)}, e.child)
}

func (e offsetEl) WebNode() dom.Node {
	return dom.El("span", dom.Attrs{"style": fmt.Sprintf("display:inline-block;transform:translate(%dpx,%dpx)", e.off.X, e.off.Y)}, e.child)
}
