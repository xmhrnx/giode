package ui

import (
	"time"

	"github.com/xmhrnx/giode/v2/ui/styles"
)

// Schedule displays events in month, week, day and agenda modes.
func Schedule(events []CalendarEvent) *CalendarViewElement { return CalendarView().SetEvents(events) }

// DayView shows a single day with timed events.
func DayView(events []CalendarEvent) *CalendarViewElement {
	return Schedule(events).Mode(CalendarDay).Modes()
}

// WeekView shows seven days with an hourly scale.
func WeekView(events []CalendarEvent) *CalendarViewElement {
	return Schedule(events).Mode(CalendarWeek).Modes()
}

// MonthView shows events in a month grid.
func MonthView(events []CalendarEvent) *CalendarViewElement {
	return Schedule(events).Mode(CalendarMonth).Modes()
}

// AgendaView shows events in chronological order.
func AgendaView(events []CalendarEvent) *CalendarViewElement {
	return Schedule(events).Mode(CalendarAgenda).Modes()
}

// MobileMonthView shows a month above the selected day's agenda.
func MobileMonthView(events []CalendarEvent, st ...Styles) Element {
	agenda := AgendaView(events).AgendaDays(1).Header(false)
	cal := DatePicker().OnSelect(agenda.Show)
	return Stack(styles.Merge(Styles{Width: -1, Height: -1, Gap: 8}, st...), cal, Box(Styles{Width: -1, FlexGrow: 1}, agenda))
}

// YearView displays twelve month grids. A day click reports the full date.
func YearView(year int, onDayClick func(time.Time), st ...Styles) Element {
	months := make([]Element, 12)
	for i := range months {
		t := time.Date(year, time.Month(i+1), 1, 0, 0, 0, 0, time.Local)
		cal := Calendar().OnSelect(onDayClick)
		cal.ShowMonth(t)
		months[i] = cal
	}
	return SimpleGrid(0, styles.Merge(Styles{GridColumns: "repeat(auto-fill, minmax(280, 1fr))"}, st...), months...)
}

// ScheduleResource gives a team member or room its own event lane.
type ScheduleResource struct {
	Name   string
	Events []CalendarEvent
}

// ResourceViews keeps the date and mode of resource calendars synchronized.
type ResourceViews struct {
	views      []*CalendarViewElement
	names      []string
	st         Styles
	day        time.Time
	mode       CalendarMode
	prev, next *ButtonElement
	modes      *SegmentedElement
}

// ResourcesSchedule switches all lanes between day, week and month mode.
func ResourcesSchedule(resources []ScheduleResource, st ...Styles) *ResourceViews {
	r := resourceViews(resources, CalendarWeek, st)
	r.modes = SegmentedControl("Day", "Week", "Month").OnChange(func(i int) {
		r.mode = []CalendarMode{CalendarDay, CalendarWeek, CalendarMonth}[i]
		for _, v := range r.views {
			v.Mode(r.mode)
		}
	})
	r.modes.SetSelected(1)
	return r
}

// ResourcesDayView compares resource calendars side by side.
func ResourcesDayView(resources []ScheduleResource, st ...Styles) *ResourceViews {
	return resourceViews(resources, CalendarDay, st)
}

// ResourcesWeekView shows one week per resource.
func ResourcesWeekView(resources []ScheduleResource, st ...Styles) *ResourceViews {
	return resourceViews(resources, CalendarWeek, st)
}

// ResourcesMonthView shows one month per resource.
func ResourcesMonthView(resources []ScheduleResource, st ...Styles) *ResourceViews {
	return resourceViews(resources, CalendarMonth, st)
}

func resourceViews(resources []ScheduleResource, mode CalendarMode, st []Styles) *ResourceViews {
	r := &ResourceViews{st: styles.Merge(Styles{Gap: 10, Width: -1}, st...), mode: mode}
	for _, lane := range resources {
		r.names = append(r.names, lane.Name)
		r.views = append(r.views, Schedule(lane.Events).Header(false).Mode(mode))
	}
	r.prev = Button("‹").OnClick(func() { r.move(-1) })
	r.next = Button("›").OnClick(func() { r.move(1) })
	r.Show(time.Now())
	return r
}
func (r *ResourceViews) Show(day time.Time) {
	r.day = day
	for _, v := range r.views {
		v.Show(day)
	}
}
func (r *ResourceViews) move(delta int) {
	switch r.mode {
	case CalendarWeek:
		r.Show(r.day.AddDate(0, 0, 7*delta))
	case CalendarMonth:
		r.Show(r.day.AddDate(0, delta, 1-r.day.Day()))
	default:
		r.Show(r.day.AddDate(0, 0, delta))
	}
}
func (r *ResourceViews) OnEventClick(fn func(int, CalendarEvent)) *ResourceViews {
	for i, v := range r.views {
		v.OnEventClick(func(e CalendarEvent) {
			if fn != nil {
				fn(i, e)
			}
		})
	}
	return r
}
func (r *ResourceViews) Layout(gtx Context) Dimensions {
	controls := []Element{r.prev, Text(r.day.Format("Jan 2, 2006")), r.next}
	if r.modes != nil {
		controls = append(controls, r.modes)
	}
	items := []Element{Group(Styles{}, controls...)}
	var lanes []Element
	for i, v := range r.views {
		lane := Stack(Styles{Gap: 6, Width: -1, Height: 420}, Text(r.names[i], Styles{FontWeight: "semibold"}), Box(Styles{Width: -1, FlexGrow: 1}, v))
		lanes = append(lanes, lane)
	}
	if r.mode == CalendarDay {
		items = append(items, SimpleGrid(max(1, len(lanes)), Styles{}, lanes...))
	} else {
		items = append(items, lanes...)
	}
	return Stack(r.st, items...).Layout(gtx)
}
