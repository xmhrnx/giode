package datepicker

import (
	"fmt"
	"time"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/datetime"
)

func dateValue(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.DateOnly)
}

func (c *DateCalendar) webDate(label string, value time.Time, required bool, choose func(time.Time)) dom.Node {
	change := func(raw string) {
		if raw == "" {
			choose(time.Time{})
			return
		}
		zone := c.zone
		if zone == nil {
			zone = time.Local
		}
		if d, err := time.ParseInLocation(time.DateOnly, raw, zone); err == nil && c.enabled(d) {
			choose(d)
		}
	}
	return dom.Styled("input", c.st).With("type", "date").With("aria-label", label).With("value", dateValue(value)).With("min", dateValue(c.min)).With("max", dateValue(c.max)).With("onchange", dom.Bind(change, required || c.disabled != nil))
}

// Inline calendars keep the configured calendar system, disabled days,
// first weekday and locale. DatePicker fields use the browser's picker.
func (c *DateCalendar) WebNode() dom.Node {
	loc, cal := c.loc(), c.calendar()
	first := loc.FirstWeekday()
	n := dom.Styled("div", c.st).With("class", "g-dates")
	nav := dom.El("div", dom.Attrs{"class": "g-group"},
		dom.Button("‹", func() { c.ShowMonth(c.monthOffset(-1)) }).With("aria-label", "Previous month"),
		dom.Button("›", func() { c.ShowMonth(c.monthOffset(1)) }).With("aria-label", "Next month"))
	n = n.Add(nav)
	for index := 0; index < c.months; index++ {
		from, to := c.monthOffset(index), c.monthOffset(index+1)
		table := dom.El("table", nil, dom.El("caption", nil, loc.Format(from, datetime.MonthYear)))
		header := dom.El("tr", nil)
		for col := range 7 {
			wd := time.Weekday((int(first) + col) % 7)
			header = header.Add(dom.El("th", dom.Attrs{"scope": "col"}, loc.WeekdayName(wd, datetime.Narrow)))
		}
		body := dom.El("tbody", nil)
		for week := datetime.StartOfWeek(from, first); week.Before(to); week = datetime.AddDays(week, 7) {
			tr := dom.El("tr", nil)
			for column := range 7 {
				day := datetime.AddDays(week, column)
				cell := dom.El("td", nil)
				if !day.Before(from) && day.Before(to) {
					selected := c.day(c.selected).Equal(day)
					if c.rangeMode {
						selected = day.Equal(c.start) || !c.end.IsZero() && !day.Before(c.start) && !day.After(c.end)
					}
					label := loc.Digits(itoa(cal.FromTime(day).Day))
					button := dom.Button(label, func() { c.pick(day) }).With("disabled", !c.enabled(day)).With("aria-label", loc.Format(day, datetime.DateLong)).With("aria-pressed", selected).With("data-date", dateValue(day))
					cell = cell.Add(button)
				}
				tr = tr.Add(cell)
			}
			body = body.Add(tr)
		}
		n = n.Add(table.Add(dom.El("thead", nil, header), body))
	}
	return n
}

func webField(n dom.Node, field dom.Node) dom.Node {
	for _, key := range []string{"required", "readonly", "aria-invalid", "aria-label"} {
		if value, ok := field.Attrs[key]; ok && value != "" {
			n = n.With(key, value)
		}
	}
	return n
}

func (p *DatePicker) WebNode() dom.Node {
	return webField(p.cal.webDate("Date", p.value, p.onChange != nil, func(d time.Time) { p.set(d, true) }).With("style", dom.CSS(p.st, false)), p.field.WebNode())
}

func (r *DateRangePicker) WebNode() dom.Node {
	field := func(p *DatePicker, label string) dom.Node {
		return webField(r.cal.webDate(label, p.value, r.onChange != nil, func(d time.Time) { p.set(d, false); r.changed() }), p.field.WebNode())
	}
	return dom.Styled("div", r.st, field(r.start, "Start"), field(r.end, "End")).With("class", "g-group")
}

func (p *TimePicker) WebNode() dom.Node {
	value := ""
	if p.has {
		value = fmt.Sprintf("%02d:%02d", p.value.Hour, p.value.Minute)
	}
	return dom.Styled("input", p.st).With("type", "time").With("aria-label", "Time").With("step", max(1, int(p.step.Seconds()))).With("value", value).With("onchange", dom.Bind(func(v string) {
		d, err := time.Parse("15:04", v[:min(len(v), 5)])
		p.set(TimeOfDay{Hour: d.Hour(), Minute: d.Minute()}, err == nil, true)
	}, p.onChange != nil))
}

func (f *DateTimeField) WebNode() dom.Node {
	const format = "2006-01-02T15:04"
	val := ""
	if d, ok := f.Value(); ok {
		val = d.Format(format)
	}
	return dom.El("input", dom.Attrs{"type": "datetime-local", "aria-label": "Date and time", "value": val, "onchange": dom.Bind(func(raw string) {
		z := f.zone
		if z == nil {
			z = time.Local
		}
		d, err := time.ParseInLocation(format, raw, z)
		if err == nil || raw == "" {
			f.SetValue(d)
			f.changed()
		}
	}, f.onChange != nil)})
}
