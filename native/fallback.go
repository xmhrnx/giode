package native

import (
	"strconv"
	"time"

	"github.com/xmhrnx/giode/v2/ui"
)

// Keep stateful replacements mounted while a view function rebuilds its
// description. Event closures resolve the latest handler through the slot.
func (s *slot) replacement(p propertiesState) ui.Element {
	st := ui.Styles{Width: -1, Height: -1}
	old := s.fallback
	if p.Label != s.last.Label || p.Placeholder != s.last.Placeholder {
		old = nil
	}
	switch p.Kind {
	case "button", "floating":
		return ui.Button(p.Label, st).Disabled(p.Disabled).OnClick(func() { s.deliver("") })
	case "text", "search", "textarea", "password":
		input, ok := old.(*ui.InputElement)
		if !ok {
			input = ui.TextInput(p.Placeholder, st).OnChange(s.deliver)
			if p.Kind == "password" {
				input.Password(true)
			}
			if p.Kind == "textarea" {
				input.Multiline(true)
			}
		}
		if input.Text() != p.Value {
			input.SetText(p.Value)
		}
		return input
	case "checkbox", "switch":
		on := p.Value == "true"
		change := func(v bool) { s.deliver(strconv.FormatBool(v)) }
		if p.Kind == "switch" {
			e, ok := old.(*ui.SwitchElement)
			if !ok {
				e = ui.Switch(p.Label, st).OnChange(change)
			}
			e.SetChecked(on)
			return e
		}
		e, ok := old.(*ui.CheckboxElement)
		if !ok {
			e = ui.Checkbox(p.Label, st).OnChange(change)
		}
		e.SetChecked(on)
		return e
	case "slider", "progress":
		v, _ := fraction(p.Value)
		if p.Kind == "progress" {
			return ui.Progress(v, st)
		}
		e, ok := old.(*ui.SliderElement)
		if !ok {
			e = ui.Slider(st).OnChange(func(value float32) { s.deliver(strconv.FormatFloat(float64(value), 'f', -1, 32)) })
		}
		e.SetValue(v)
		return e
	case "select", "segments":
		i, _ := strconv.Atoi(p.Value)
		change := func(index int) { s.deliver(strconv.Itoa(index)) }
		if p.Kind == "segments" {
			e := ui.SegmentedControl(p.Options...).OnChange(change)
			e.SetSelected(i)
			return e
		}
		e := ui.Select(st, p.Options...).OnChange(change)
		e.SetSelected(i)
		return e
	case "date", "calendar":
		v, _ := date(p.Value)
		change := func(day time.Time) { s.deliver(day.Format(time.DateOnly)) }
		if p.Kind == "calendar" {
			e := ui.Calendar(st).OnSelect(change)
			if !v.IsZero() {
				e.SetSelected(v)
			}
			return e
		}
		e := ui.DateInput(st).OnChange(change)
		if !v.IsZero() {
			e.SetValue(v)
		}
		return e
	case "time":
		e := ui.TimeInput(st).OnChange(func(t ui.TimeOfDay, ok bool) {
			if ok {
				s.deliver(t.On(time.Time{}).Format("15:04"))
			} else {
				s.deliver("")
			}
		})
		if v, err := time.Parse("15:04", p.Value); err == nil {
			e.SetValue(ui.TimeOfDay{Hour: v.Hour(), Minute: v.Minute()})
		}
		return e
	}
	return nil
}
