package text

import (
	"strconv"

	"gioui.org/layout"

	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
)

func (t *TextElement) FlexWeight(axis layout.Axis) int {
	if t.st == nil {
		return 0
	}
	return base.WeightOf(*t.st, axis)
}

func (t *TextElement) FlexPercent(axis layout.Axis) int {
	if t.st == nil {
		return 0
	}
	return base.PercentOf(*t.st, axis)
}

func (t *TextElement) ZIndex() int {
	if t.st == nil {
		return 0
	}
	return int(t.st.ZIndex)
}

// InlineText returns the text content, for diagnostics.
func (t *TextElement) InlineText() string {
	return t.str
}

// Describe names the text for diagnostics.
func (t *TextElement) Describe() string {
	return "Text " + strconv.Quote(t.str)
}

// HasPercent reports whether the element needs its parent's full size.
func (t *TextElement) HasPercent(axis layout.Axis) bool { return t.st != nil && t.st.HasPercent(axis) }
