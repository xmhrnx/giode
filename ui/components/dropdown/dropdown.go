// Package dropdown provides a stateful dropdown.
package dropdown

import (
	"image"

	"gioui.org/widget"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// The defaults follow the theme (SetMode, SetPalette), as an Input
// field does.
var (
	defaultBackground properties.Color = "theme.background"
	defaultText       properties.Color = "theme.text"
	defaultBorder     properties.Color = "theme.border"
	defaultHover      properties.Color = "theme.text/0.08"
)

// Select is a stateful dropdown. Create it once with New and lay it
// out every frame.
type Select struct {
	// Contextual gives it a context menu (Context).
	elements.Contextual

	options   []string
	selected  int
	open      bool
	field     widget.Clickable
	itemClick []*widget.Clickable
	onChange  func(index int)
	st        styles.Styles
	// hover overrides the option hover background when set.
	hover properties.Color
	// listSt styles the open list over the field's styles (ListStyles).
	listSt styles.Styles

	sheetMode SheetMode
	sheet     sheetState
	// outside is the target of presses outside the open list.
	outside struct{}
	// list scrolls the options when they don't fit beside the field;
	// reveal scrolls the selected one into view once the list opens.
	list *scroll.Scroll
	// at is the field's window position, tracked as containers place it.
	at     image.Point
	reveal bool
}

// New returns a Select with the given styles and options: Background
// is the dropdown background, Color the text, BorderColor the field
// border, BorderRadius the corners.
func New(st styles.Styles, options ...string) *Select {
	s := &Select{options: options, st: st}
	for range options {
		s.itemClick = append(s.itemClick, new(widget.Clickable))
	}
	return s
}

// ListStyles styles the open list of options apart from the field:
// its Background, Color, BorderColor, BorderWidth, BorderRadius and
// BoxShadow, over the field's. It returns s for chaining.
func (s *Select) ListStyles(st styles.Styles) *Select {
	s.listSt = st
	return s
}

// HoverColor sets the background of the option under the pointer. It
// returns s for chaining.
func (s *Select) HoverColor(c properties.Color) *Select {
	s.hover = c
	return s
}

// Selected returns the index of the selected option.
func (s *Select) Selected() int {
	dom.Observe(s)
	return s.selected
}

// Value returns the selected option's text.
func (s *Select) Value() string {
	dom.Observe(s)
	if s.selected >= len(s.options) {
		return ""
	}
	return s.options[s.selected]
}

// SetSelected changes the selection without invoking OnChange.
func (s *Select) SetSelected(i int) {
	if i >= 0 && i < len(s.options) {
		s.selected = i
	}
}

// Options returns the selectable options.
func (s *Select) Options() []string {
	return s.options
}

// SetOptions replaces the options. The selection stays on the same text
// when it's still among them, and otherwise moves to the first option;
// OnChange isn't called. An open list shows the new options.
func (s *Select) SetOptions(options ...string) {
	cur := s.Value()
	s.options = options
	for len(s.itemClick) < len(options) {
		s.itemClick = append(s.itemClick, new(widget.Clickable))
	}
	s.selected = 0
	for i, o := range options {
		if o == cur {
			s.selected = i
			break
		}
	}
}

// Choose selects option i and invokes OnChange, as picking it from the
// list would. Out-of-range indexes are ignored.
func (s *Select) Choose(i int) {
	if i < 0 || i >= len(s.options) {
		return
	}
	s.selected = i
	s.open = false
	if s.onChange != nil {
		s.onChange(i)
	}
}

// OnChange sets the handler invoked when the selection changes. It
// returns s for chaining.
func (s *Select) OnChange(fn func(index int)) *Select {
	s.onChange = fn
	return s
}

// Opened reports whether the dropdown is open.
func (s *Select) Opened() bool {
	dom.Observe(s)
	return s.open
}
