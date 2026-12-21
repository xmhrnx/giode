package ui

import (
	"fmt"
	"time"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/datetime"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// Calendar is an inline, keyboard-navigable day grid.
func Calendar(st ...Styles) *DateCalendarElement { return DateCalendar(st...) }

// DatePicker selects a day or range inline.
func DatePicker(st ...Styles) *DateCalendarElement { return DateCalendar(st...) }

// DatePickerInput opens a day picker from a field.
func DatePickerInput(st ...Styles) *DatePickerElement { return Input.Date(st...) }

// DateInput accepts typed dates as well as calendar selections.
func DateInput(st ...Styles) *DatePickerElement { return Input.Date(st...) }

// MaskedDateInput edits an ISO date in year, month, day order.
func MaskedDateInput(st ...Styles) *PatternField {
	f := MaskInput("####-##-##", st...)
	f.validate = func(s string) error {
		if len(s) < 10 {
			return nil
		}
		if _, err := time.Parse(time.DateOnly, s); err != nil {
			return fmt.Errorf("Invalid date")
		}
		return nil
	}
	return f
}

// TimeInput edits hours and minutes.
func TimeInput(st ...Styles) *TimePickerElement { return Input.Time(st...) }

// TimePicker offers times in configurable steps.
func TimePicker(st ...Styles) *TimePickerElement { return Input.Time(st...) }

// DateTimePicker combines a date field and time picker.
func DateTimePicker() *DateTimeFieldElement { return Input.DateTime() }

// TimeValue formats a clock time with a Go time layout. Empty uses 24-hour time.
func TimeValue(value TimeOfDay, format string, st ...Styles) *TextElement {
	if format == "" {
		format = "15:04"
	}
	return Text(value.On(time.Time{}).Format(format), st...)
}

// TimeGrid presents a fixed selection of time slots.
func TimeGrid(slots []TimeOfDay, onChange func(TimeOfDay), st ...Styles) Element {
	buttons := make([]*ButtonElement, len(slots))
	items := make([]Element, len(slots))
	for i, v := range slots {
		buttons[i] = Button(v.On(time.Time{}).Format("15:04")).Variant(VariantGhost).OnClick(func() {
			for _, b := range buttons {
				b.Variant(VariantGhost)
			}
			buttons[i].Variant(VariantContained)
			if onChange != nil {
				onChange(v)
			}
		})
		items[i] = buttons[i]
	}
	return SimpleGrid(3, styles.Merge(Styles{Gap: 4}, st...), items...)
}

// InlineDateTimePicker keeps its calendar visible while the time is edited.
func InlineDateTimePicker(value time.Time, onChange func(time.Time), st ...Styles) Element {
	cal := Calendar().Zone(value.Location())
	cal.SetSelected(value)
	clock := TimeInput()
	clock.SetValue(TimeOfDay{Hour: value.Hour(), Minute: value.Minute()})
	emit := func() {
		v, ok := clock.Value()
		if ok && onChange != nil && !cal.Selected().IsZero() {
			onChange(v.On(cal.Selected()))
		}
	}
	cal.OnSelect(func(time.Time) { emit() })
	clock.OnChange(func(TimeOfDay, bool) { emit() })
	return Stack(styles.Merge(Styles{Gap: 8}, st...), cal, clock)
}

type periodUnit int

const (
	periodDay periodUnit = iota
	periodWeek
	periodMonth
	periodQuarter
	periodYear
)

// PeriodPickerElement selects the first local day of a calendar period.
// Week selections start on Monday. Navigation preserves the selected value.
type PeriodPickerElement struct {
	unit         periodUnit
	at, selected time.Time
	prev, next   *ButtonElement
	items        []*ButtonElement
	changed      func(time.Time)
	popup        *PopoverElement
	st           Styles
}

func periodPicker(kind periodUnit, input bool, st []Styles) *PeriodPickerElement {
	p := &PeriodPickerElement{unit: kind, st: styles.Merge(Styles{Width: 304, Gap: 8}, st...)}
	p.prev = Button("‹").Variant(VariantGhost).OnClick(func() { p.Move(-1) })
	p.next = Button("›").Variant(VariantGhost).OnClick(func() { p.Move(1) })
	p.Show(time.Now())
	if input {
		trigger := Raw(func(gtx Context) Dimensions {
			label := "Choose period"
			if !p.selected.IsZero() {
				label = p.label(p.selected, true)
			}
			return Paper(Styles{BorderWidth: 1, BorderColor: "theme.border", Padding: SymmetricInset(10, 8)}, Text(label+"  ▾")).Layout(gtx)
		})
		p.popup = Popover(trigger, Raw(p.layoutGrid))
	}
	return p
}

// MiniCalendar shows seven consecutive dates in one row.
func MiniCalendar(st ...Styles) *PeriodPickerElement { return periodPicker(periodDay, false, st) }

// WeekPicker lists the Monday-based weeks that intersect a month.
func WeekPicker(st ...Styles) *PeriodPickerElement { return periodPicker(periodWeek, false, st) }

// WeekPickerInput opens a week grid from a field.
func WeekPickerInput(st ...Styles) *PeriodPickerElement { return periodPicker(periodWeek, true, st) }

// MonthPicker selects a month inline.
func MonthPicker(st ...Styles) *PeriodPickerElement { return periodPicker(periodMonth, false, st) }

// MonthPickerInput opens a month grid from a field.
func MonthPickerInput(st ...Styles) *PeriodPickerElement { return periodPicker(periodMonth, true, st) }

// QuarterPicker selects a quarter inline.
func QuarterPicker(st ...Styles) *PeriodPickerElement { return periodPicker(periodQuarter, false, st) }

// QuarterPickerInput opens a quarter grid from a field.
func QuarterPickerInput(st ...Styles) *PeriodPickerElement {
	return periodPicker(periodQuarter, true, st)
}

// YearPicker selects a year inline.
func YearPicker(st ...Styles) *PeriodPickerElement { return periodPicker(periodYear, false, st) }

// YearPickerInput opens a year grid from a field.
func YearPickerInput(st ...Styles) *PeriodPickerElement { return periodPicker(periodYear, true, st) }

func (p *PeriodPickerElement) start(t time.Time) time.Time {
	y, m, _ := t.Date()
	switch p.unit {
	case periodDay:
		return datetime.StartOfDay(t)
	case periodWeek:
		return datetime.StartOfWeek(t, time.Monday)
	case periodQuarter:
		m = (m-1)/3*3 + 1
	case periodYear:
		m = 1
	}
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}
func (p *PeriodPickerElement) label(t time.Time, full bool) string {
	switch p.unit {
	case periodDay:
		if full {
			return t.Format(time.DateOnly)
		}
		return t.Format("2")
	case periodWeek:
		return t.Format("2 Jan") + " – " + t.AddDate(0, 0, 6).Format("2 Jan 2006")
	case periodMonth:
		if full {
			return t.Format("January 2006")
		}
		return t.Format("Jan")
	case periodQuarter:
		s := fmt.Sprintf("Q%d", (t.Month()-1)/3+1)
		if full {
			s += t.Format(" 2006")
		}
		return s
	default:
		return t.Format("2006")
	}
}
func (p *PeriodPickerElement) Show(day time.Time) {
	y, m, _ := day.Date()
	p.at = time.Date(y, m, 1, 0, 0, 0, 0, day.Location())
	var dates []time.Time
	switch p.unit {
	case periodDay:
		p.at = datetime.StartOfDay(day)
		for i := range 7 {
			dates = append(dates, p.at.AddDate(0, 0, i))
		}
	case periodWeek:
		for t := p.start(p.at); t.Before(p.at.AddDate(0, 1, 0)); t = t.AddDate(0, 0, 7) {
			dates = append(dates, t)
		}
	default:
		p.at = time.Date(y, 1, 1, 0, 0, 0, 0, day.Location())
		n, step := 12, 1
		if p.unit == periodQuarter {
			n, step = 4, 3
		}
		if p.unit == periodYear {
			step = 12
			p.at = p.at.AddDate(-((y - 1) % 12), 0, 0)
		}
		for i := range n {
			dates = append(dates, p.at.AddDate(0, step*i, 0))
		}
	}
	p.items = nil
	for _, date := range dates {
		variant := VariantGhost
		if !p.selected.IsZero() && datetime.SameDay(p.selected, date) {
			variant = VariantContained
		}
		b := Button(p.label(date, false), Styles{Padding: SymmetricInset(4, 8), Width: -1}).Variant(variant)
		p.items = append(p.items, b.OnClick(func() { p.Choose(date) }))
	}
}
func (p *PeriodPickerElement) Move(delta int) {
	y, m, d := delta, 0, 0
	switch p.unit {
	case periodDay:
		y, d = 0, 7*delta
	case periodWeek:
		y, m = 0, delta
	case periodYear:
		y = 12 * delta
	}
	p.Show(p.at.AddDate(y, m, d))
}
func (p *PeriodPickerElement) SetValue(v time.Time) {
	if v.IsZero() {
		p.selected = v
		p.Show(p.at)
		return
	}
	p.selected = p.start(v)
	p.Show(v)
}
func (p *PeriodPickerElement) Choose(v time.Time) {
	p.SetValue(v)
	if p.popup != nil {
		p.popup.SetOpen(false)
	}
	if p.changed != nil {
		p.changed(p.selected)
	}
}
func (p *PeriodPickerElement) Value() time.Time {
	dom.Observe(p)
	return p.selected
}
func (p *PeriodPickerElement) OnChange(fn func(time.Time)) *PeriodPickerElement {
	p.changed = fn
	return p
}
func (p *PeriodPickerElement) Layout(gtx Context) Dimensions {
	if p.popup != nil {
		return p.popup.Layout(gtx)
	}
	return p.layoutGrid(gtx)
}
func (p *PeriodPickerElement) layoutGrid(gtx Context) Dimensions {
	title := p.at.Format("2006")
	cols := 3
	switch p.unit {
	case periodDay:
		title = p.at.Format("January 2006")
		cols = 7
	case periodWeek:
		title = p.at.Format("January 2006")
		cols = 1
	case periodQuarter:
		cols = 2
	case periodYear:
		title += " – " + p.at.AddDate(11, 0, 0).Format("2006")
	}
	items := make([]Element, len(p.items))
	for i, b := range p.items {
		items[i] = b
	}
	return Stack(p.st, Row(Styles{Width: -1, Justify: JustifySpaceBetween}, p.prev, Text(title, Styles{FontWeight: "semibold"}), p.next), SimpleGrid(cols, Styles{Gap: 4}, items...)).Layout(gtx)
}
