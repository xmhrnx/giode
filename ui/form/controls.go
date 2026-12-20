package form

import (
	"slices"
	"strconv"

	"github.com/xmhrnx/giode/v2/ui/elements"
)

// Choice is a select or segmented control with a single selected option.
type Choice interface {
	elements.Element
	Options() []string
	Selected() int
	SetSelected(int)
}

// ChoiceRow submits the selected option's text. Reset also works after
// reordering the options as long as the original option is still present.
func (f *Form) ChoiceRow(name, label string, control Choice, rules ...Rule) elements.Element {
	get := func() string {
		options, i := control.Options(), control.Selected()
		if i < 0 || i >= len(options) {
			return ""
		}
		return options[i]
	}
	set := func(value string) {
		if i := slices.Index(control.Options(), value); i >= 0 {
			control.SetSelected(i)
		}
	}
	return f.Value(name, label, get, set, rules...).Row(control)
}

// Checkable is a checkbox, radio button, switch or toggle.
type Checkable interface {
	elements.Element
	Checked() bool
	SetChecked(bool)
}

// CheckRow submits "true" when checked and "" otherwise, so Required
// can enforce acceptance.
func (f *Form) CheckRow(name, label string, control Checkable, rules ...Rule) elements.Element {
	get := func() string {
		if control.Checked() {
			return "true"
		}
		return ""
	}
	set := func(value string) { control.SetChecked(value == "true") }
	return f.Value(name, label, get, set, rules...).Row(control)
}

// TextControl is a text-based control such as an autocomplete or PIN editor.
type TextControl interface {
	elements.Element
	Text() string
	SetText(string)
}

// TextRow binds a text-based control. Use InputRow for a standard text
// input to also configure blur validation, accessibility and focus.
func (f *Form) TextRow(name, label string, control TextControl, rules ...Rule) elements.Element {
	return f.Value(name, label, control.Text, control.SetText, rules...).Row(control)
}

// NumberControl is a numeric editor that reads and writes a float64.
type NumberControl interface {
	elements.Element
	Value() float64
	SetValue(float64)
}

// NumberRow serializes the editor value as a decimal for the form's rules.
func (f *Form) NumberRow(name, label string, control NumberControl, rules ...Rule) elements.Element {
	get := func() string { return strconv.FormatFloat(control.Value(), 'f', -1, 64) }
	set := func(s string) {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			control.SetValue(v)
		}
	}
	return f.Value(name, label, get, set, rules...).Row(control)
}
