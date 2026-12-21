package ui

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// ActionIcon is an icon button. Supply Label for assistive technology.
func ActionIcon(icon Element, st ...Styles) *IconButtonElement { return IconButton(icon, st...) }

// CloseButton provides a compact dismiss action.
func CloseButton(st ...Styles) *IconButtonElement {
	return IconButton(Text("×", Styles{FontSize: 20}), st...).Variant(IconButtonGhost).Label("Close")
}

// UnstyledButton gives custom content button interactions without a painted frame.
func UnstyledButton(content Element, st ...Styles) *PressableElement {
	return Pressable(func(PressState) Element { return content }, st...)
}

// NavLink shows a navigation action with an optional leading icon.
func NavLink(label string, st ...Styles) *ButtonElement {
	return Button(label, styles.Merge(Styles{Width: -1, Justify: JustifyStart}, st...)).Variant(VariantGhost)
}

// TextInput is a single line editor.
func TextInput(placeholder string, st ...Styles) *InputElement { return Input.Text(placeholder, st...) }

// Textarea is a wrapping multiline editor.
func Textarea(placeholder string, st ...Styles) *InputElement {
	return Input.Text(placeholder, st...).Multiline(true)
}

// PasswordInput masks typed text.
func PasswordInput(placeholder string, st ...Styles) *InputElement {
	return Input.Text(placeholder, st...).Password(true)
}

// Checkbox is a labeled boolean field.
func Checkbox(label string, st ...Styles) *CheckboxElement { return Input.Checkbox(label, st...) }

// Switch is a labeled switch.
func Switch(label string, st ...Styles) *SwitchElement { return Input.Switch(label, st...) }

// Slider edits a value from zero to one.
func Slider(st ...Styles) *SliderElement { return Input.Slider(st...) }

// NumberInput edits a numeric value.
func NumberInput(value float64, st ...Styles) *NumberInputElement { return Input.Number(value, st...) }

// Autocomplete suggests completions as the user types.
func Autocomplete(placeholder string, options []string, st ...Styles) *AutoCompleteElement {
	return Input.AutoComplete(placeholder, options, st...)
}

// Select presents a list of choices.
func Select(st Styles, options ...string) *SelectElement { return Input.Select(st, options...) }

// NativeSelect uses the same accessible choice control as Input.Select.
func NativeSelect(st Styles, options ...string) *SelectElement { return Input.Select(st, options...) }

// SegmentedControl selects one of several adjacent buttons.
func SegmentedControl(options ...string) *SegmentedElement { return Input.Segmented(options...) }

// TagsInput accepts free-form tags and optional suggestions.
func TagsInput(placeholder string, st ...Styles) *MultiSelectElement {
	return MultiSelect(placeholder, st...).Creatable(true)
}

// PillsInput edits a list of removable choices.
func PillsInput(placeholder string, st ...Styles) *MultiSelectElement {
	return MultiSelect(placeholder, st...)
}

// Pill renders a removable label.
func Pill(label string, st ...Styles) *ChipElement { return Chip(label, st...) }

// ColorPicker selects a color, optionally including alpha.
func ColorPicker(value string, st ...Styles) *ColorPickerElement { return Input.Color(value, st...) }

// Loader shows indeterminate activity.
func Loader(st ...Styles) *SpinnerElement { return Spinner(st...) }

// ScrollArea exposes a scrollable viewport.
func ScrollArea(content func() Element, st ...Styles) *ScrollElement { return Scroll(content, st...) }

// Splitter resizes two panes by dragging their shared edge.
func Splitter(first, second func() Element) *SplitPaneElement { return SplitPane(first, second) }

// Tree displays a navigable hierarchy of lazy nodes.
func Tree(roots func() []TreeNode, draw func(TreeNode, TreeRowState) Element, st ...Styles) *TreeViewElement {
	return TreeView(roots, draw, st...)
}

// Modal traps focus while its content is open.
func Modal(open *bool, content func() Element, st ...Styles) *DialogElement {
	return Dialog(open, content, st...)
}

// Spotlight searches and invokes commands.
func Spotlight(commands ...PaletteCommand) *CommandPaletteElement { return CommandPalette(commands...) }

// RichTextEditor edits formatted content with undo and redo.
func RichTextEditor(placeholder string, st ...Styles) *RichEditorElement {
	return RichEditor(placeholder, st...)
}

// NavigationProgress draws a slim progress bar from zero to one.
func NavigationProgress(value float32, st ...Styles) *ProgressElement {
	return Progress(value, styles.Merge(Styles{Height: 3, Width: -1}, st...))
}

// ToggleElement holds the pressed state of a toggle, radio or menu button.
type ToggleElement struct {
	*PressableElement
	active, radio bool
	changed       func(bool)
	clicked       func(ClickEvent)
}

func newToggle(label string, radio bool, draw func(bool) Element, st []Styles) *ToggleElement {
	t := &ToggleElement{radio: radio}
	t.PressableElement = Pressable(func(s PressState) Element {
		bg := "theme.surface"
		if s.Hovered {
			bg = Mix("theme.primary", "theme.surface", .07)
		}
		if t.active {
			bg = Mix("theme.primary", "theme.surface", .14)
		}
		return Row(styles.Merge(Styles{Background: bg, Gap: 8, BorderRadius: 8, Padding: SymmetricInset(10, 7)}, st...), draw(t.active))
	}).Label(label).Semantics(func(n *SemanticNode) {
		n.Selected = t.active
		if radio {
			n.Kind = SemanticRadio
		}
	}).OnClick(func(e ClickEvent) {
		t.Change(!t.active || t.radio)
		if t.clicked != nil {
			t.clicked(e)
		}
	})
	return t
}

// Toggle creates a button that retains its pressed state.
func Toggle(label string, st ...Styles) *ToggleElement {
	return newToggle(label, false, func(active bool) Element {
		color := "theme.text"
		if active {
			color = "theme.primary"
		}
		return Text(label, Styles{Color: color, FontWeight: "medium"})
	}, st)
}

// Radio selects an option. SetChecked synchronizes siblings without firing a callback.
func Radio(label string, st ...Styles) *ToggleElement {
	return newToggle(label, true, func(active bool) Element {
		dot := Canvas(Styles{Width: 18, Height: 18}, func(p *Painter) {
			p.Circle(9, 9, 9, "theme.primary")
			p.Circle(9, 9, 7, "theme.surface")
			if active {
				p.Circle(9, 9, 5, "theme.primary")
			}
		})
		return Row(Styles{Gap: 8}, dot, Text(label))
	}, st)
}

// Burger switches between menu and close glyphs.
func Burger(st ...Styles) *ToggleElement {
	return newToggle("Menu", false, func(active bool) Element {
		return Canvas(Styles{Width: 20, Height: 20}, func(p *Painter) {
			if active {
				p.Line(3, 3, 17, 17, 2, "theme.text")
				p.Line(3, 17, 17, 3, 2, "theme.text")
				return
			}
			for _, y := range []float32{4, 10, 16} {
				p.Line(1, y, 19, y, 2, "theme.text")
			}
		})
	}, st)
}

// OnClick runs after the toggle has applied the click and notified OnChange.
func (t *ToggleElement) OnClick(fn func(ClickEvent)) *ToggleElement {
	t.clicked = fn
	return t
}

func (t *ToggleElement) Checked() bool {
	dom.Observe(t)
	return t.active
}
func (t *ToggleElement) SetChecked(on bool)                    { t.active = on }
func (t *ToggleElement) OnChange(fn func(bool)) *ToggleElement { t.changed = fn; return t }
func (t *ToggleElement) Change(on bool) {
	if t.active == on {
		return
	}
	t.active = on
	if t.changed != nil {
		t.changed(on)
	}
}

// RatingElement holds a keyboard-accessible row of star buttons.
type RatingElement struct {
	buttons  []*ButtonElement
	selected int
	changed  func(int)
	st       Styles
}

// Rating lets users choose a number of stars. Clicking the active star clears it.
func Rating(count int, st ...Styles) *RatingElement {
	r := &RatingElement{st: styles.Merge(Styles{Gap: 2}, st...)}
	for i := range max(1, min(100, count)) {
		b := Button("☆", Styles{FontSize: 22, Padding: UniformInset(4), Color: "theme.primary"}).Variant(VariantGhost)
		r.buttons = append(r.buttons, b.OnClick(func() {
			if r.selected == i+1 {
				r.Change(0)
			} else {
				r.Change(i + 1)
			}
		}))
	}
	return r
}
func (r *RatingElement) Value() int {
	dom.Observe(r)
	return r.selected
}
func (r *RatingElement) SetValue(value int) { r.selected = max(0, min(value, len(r.buttons))) }
func (r *RatingElement) Change(value int) {
	old := r.selected
	r.SetValue(value)
	if old != r.selected && r.changed != nil {
		r.changed(r.selected)
	}
}
func (r *RatingElement) OnChange(fn func(int)) *RatingElement { r.changed = fn; return r }
func (r *RatingElement) Layout(gtx Context) Dimensions {
	items := make([]Element, len(r.buttons))
	for i, b := range r.buttons {
		label := "☆"
		if i < r.selected {
			label = "★"
		}
		items[i] = Accessible(b.Label(label), func(n *SemanticNode) {
			n.Label = fmt.Sprintf("%d of %d", i+1, len(r.buttons))
			n.Selected = i < r.selected
		})
	}
	return Row(r.st, items...).Layout(gtx)
}

// PatternField filters input as it is typed. SetText is silent and ChangeText
// also invokes the change callback.
type PatternField struct {
	field     *InputElement
	normalize func(string) string
	validate  func(string) error
	changed   func(string)
	complete  func(string)
	length    int
	value     string
}

func patternField(placeholder string, st []Styles) *PatternField {
	f := &PatternField{field: TextInput(placeholder, st...)}
	f.field.OnChange(f.ChangeText)
	return f
}
func (f *PatternField) Text() string { return f.field.Text() }
func (f *PatternField) SetText(v string) {
	if f.normalize != nil {
		v = f.normalize(v)
	}
	f.value = v
	if v != f.Text() {
		f.field.SetText(v)
		f.field.SetCaret(utf8.RuneCountInString(v))
	}
	if f.validate != nil {
		message := ""
		if err := f.validate(v); err != nil {
			message = err.Error()
		}
		f.field.Invalid(message)
	}
}
func (f *PatternField) ChangeText(v string) {
	old := f.value
	f.SetText(v)
	if f.value == old {
		return
	}
	if f.changed != nil {
		f.changed(f.Text())
	}
	if f.complete != nil && f.length > 0 && utf8.RuneCountInString(f.Text()) == f.length {
		f.complete(f.Text())
	}
}
func (f *PatternField) OnChange(fn func(string)) *PatternField   { f.changed = fn; return f }
func (f *PatternField) OnComplete(fn func(string)) *PatternField { f.complete = fn; return f }
func (f *PatternField) Label(s string) *PatternField             { f.field.Label(s); return f }
func (f *PatternField) Password(on bool) *PatternField           { f.field.Password(on); return f }
func (f *PatternField) Focus()                                   { f.field.Focus() }
func (f *PatternField) Layout(gtx Context) Dimensions            { return f.field.Layout(gtx) }

// MaskInput uses # for a digit, A for a letter and * for either.
func MaskInput(pattern string, st ...Styles) *PatternField {
	f := patternField(pattern, st)
	f.normalize = func(text string) string {
		var result, literals strings.Builder
		mask := []rune(pattern)
		for _, r := range text {
			if len(mask) == 0 {
				break
			}
			for len(mask) > 0 && !strings.ContainsRune("#A*", mask[0]) {
				literals.WriteRune(mask[0])
				mask = mask[1:]
			}
			if len(mask) == 0 {
				break
			}
			if (mask[0] == '#' || mask[0] == '*') && unicode.IsDigit(r) || (mask[0] == 'A' || mask[0] == '*') && unicode.IsLetter(r) {
				result.WriteString(literals.String())
				literals.Reset()
				result.WriteRune(r)
				mask = mask[1:]
			}
		}
		if len(mask) > 0 && strings.IndexAny(string(mask), "#A*") == -1 {
			result.WriteString(string(mask))
		}
		return result.String()
	}
	return f
}

// PinInput accepts a fixed-length numeric code, including pasted codes.
func PinInput(length int, st ...Styles) *PatternField {
	length = max(1, min(64, length))
	f := MaskInput(strings.Repeat("#", length), styles.Merge(Styles{LetterSpacing: 5, FontFamily: "Go Mono", FontSize: 18}, st...))
	f.length = length
	f.field.Keyboard(KeyboardNumeric)
	return f
}

// PhoneInput accepts a leading plus and at most 15 digits.
func PhoneInput(placeholder string, st ...Styles) *PatternField {
	f := patternField(placeholder, st)
	f.field.Keyboard(KeyboardPhone)
	f.normalize = func(v string) string {
		var b strings.Builder
		n := 0
		for _, r := range v {
			if r == '+' && b.Len() == 0 {
				b.WriteRune(r)
			}
			if r >= '0' && r <= '9' && n < 15 {
				b.WriteRune(r)
				n++
			}
		}
		return b.String()
	}
	return f
}

// JsonInput validates JSON on edit and indents valid documents on blur.
func JsonInput(placeholder string, st ...Styles) *PatternField {
	f := patternField(placeholder, st)
	f.validate = func(s string) error {
		if s == "" || json.Valid([]byte(s)) {
			return nil
		}
		return fmt.Errorf("Invalid JSON")
	}
	f.field.Multiline(true).OnBlur(func() {
		if f.Text() == "" || !json.Valid([]byte(f.Text())) {
			return
		}
		if formatted := prettyJSON(f.Text()); formatted != f.Text() {
			f.ChangeText(formatted)
		}
	})
	return f
}

// ChoiceNode represents a branch in a Cascader or TreeSelect.
type ChoiceNode struct {
	Label, Value string
	Children     []ChoiceNode
	Disabled     bool
}

// PathSelector maintains one chosen path in a hierarchy.
type PathSelector struct {
	nodes   []ChoiceNode
	path    []int
	menus   []*SelectElement
	changed func([]string)
	st      Styles
	tree    *TreeViewElement
	popup   *PopoverElement
	roots   []TreeNode
}

// Cascader expands one choice column per level.
func Cascader(nodes []ChoiceNode, st ...Styles) *PathSelector {
	p := &PathSelector{nodes: nodes, st: styles.Merge(Styles{Gap: 8}, st...)}
	p.rebuild()
	return p
}

// choiceBranch builds child rows only when their parent is expanded.
type choiceBranch struct {
	node     *ChoiceNode
	path     []int
	children []TreeNode
}

func (b *choiceBranch) Key() any          { return b.node }
func (b *choiceBranch) HasChildren() bool { return !b.node.Disabled && len(b.node.Children) > 0 }
func (b *choiceBranch) Children() []TreeNode {
	if b.children == nil && b.HasChildren() {
		b.children = choiceRows(b.node.Children, b.path)
	}
	return b.children
}
func choiceRows(nodes []ChoiceNode, path []int) []TreeNode {
	rows := make([]TreeNode, len(nodes))
	for i := range nodes {
		rows[i] = &choiceBranch{node: &nodes[i], path: append(slices.Clip(path), i)}
	}
	return rows
}

// TreeSelect presents a hierarchy of expandable choices.
func TreeSelect(nodes []ChoiceNode, st ...Styles) *PathSelector {
	p := &PathSelector{nodes: nodes, roots: choiceRows(nodes, nil), st: styles.Merge(Styles{Width: 260, Height: 240}, st...)}
	p.tree = Tree(func() []TreeNode { return p.roots }, func(n TreeNode, _ TreeRowState) Element {
		b := n.(*choiceBranch)
		if b.node.Disabled {
			return Text(b.node.Label, Styles{Color: "theme.muted"})
		}
		return Text(b.node.Label)
	}).OnSelect(func(n TreeNode) {
		b := n.(*choiceBranch)
		if b.node.Disabled {
			return
		}
		p.setPath(b.path)
	}).OnActivate(func(n TreeNode) {
		if !n.(*choiceBranch).node.Disabled {
			p.popup.SetOpen(false)
		}
	})
	trigger := Raw(func(gtx Context) Dimensions {
		label := "Choose…"
		branches := p.nodes
		for _, i := range p.path {
			label = branches[i].Label
			branches = branches[i].Children
		}
		return Paper(Styles{BorderWidth: 1, BorderColor: "theme.border"}, Text(label+"  ▾")).Layout(gtx)
	})
	p.popup = Popover(trigger, Box(p.st, p.tree))
	return p
}
func (p *PathSelector) OnChange(fn func([]string)) *PathSelector { p.changed = fn; return p }
func (p *PathSelector) Value() []string {
	dom.Observe(p)
	var path []string
	nodes := p.nodes
	for _, i := range p.path {
		n := nodes[i]
		v := n.Value
		if v == "" {
			v = n.Label
		}
		path = append(path, v)
		nodes = n.Children
	}
	return path
}
func (p *PathSelector) Choose(level, index int) {
	if level < 0 || level > len(p.path) {
		return
	}
	nodes := p.nodes
	for _, i := range p.path[:level] {
		nodes = nodes[i].Children
	}
	if index < 0 || index >= len(nodes) || nodes[index].Disabled {
		if p.tree == nil {
			p.rebuild()
		}
		return
	}
	if p.tree != nil {
		p.tree.Reveal(&nodes[index])
		return
	}
	p.setPath(append(slices.Clip(p.path[:level]), index))
}
func (p *PathSelector) setPath(path []int) {
	if slices.Equal(p.path, path) {
		return
	}
	p.path = path
	if p.tree == nil {
		p.rebuild()
	}
	if p.changed != nil {
		p.changed(p.Value())
	}
}
func (p *PathSelector) rebuild() {
	p.menus = nil
	nodes := p.nodes
	for level := 0; len(nodes) > 0; level++ {
		labels := make([]string, len(nodes)+1)
		labels[0] = "Choose…"
		for i, n := range nodes {
			labels[i+1] = n.Label
			if n.Disabled {
				labels[i+1] += " (disabled)"
			}
		}
		menu := Select(Styles{}, labels...).OnChange(func(i int) { p.Choose(level, i-1) })
		p.menus = append(p.menus, menu)
		if level >= len(p.path) {
			menu.SetSelected(0)
			break
		}
		menu.SetSelected(p.path[level] + 1)
		nodes = nodes[p.path[level]].Children
	}
}
func (p *PathSelector) Layout(gtx Context) Dimensions {
	if p.popup != nil {
		return p.popup.Layout(gtx)
	}
	items := make([]Element, len(p.menus))
	for i, m := range p.menus {
		items[i] = m
	}
	return Group(p.st, items...).Layout(gtx)
}
