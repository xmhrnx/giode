# Dates and schedules

Choose a day with `DatePicker`, edit a date with `DateInput`, or choose a whole period with a week, month, quarter or year picker. See [date fields](datepicker.md) for ranges, locales and time zones.

## Reporting period

This example uses Go's `time` package. The picker reports midnight at the start of the chosen period, preserving the location. Weeks begin on Monday.

```gox tab="GOX"
var start time.Time
quarter := <quarterPickerInput
	setValue={time.Now()}
	onChange={func(day time.Time) { start = day }}
/>
start = quarter.Value()
```
```go tab="Go"
var start time.Time
quarter := giode.QuarterPickerInput().OnChange(func(day time.Time) { start = day })
quarter.SetValue(time.Now())
start = quarter.Value()
```

Use `Show(date)` to browse without changing the selection and `Move(1)` to advance one page. `SetValue(time.Time{})` clears the selection. `Choose(day)` selects a period, closes the panel and fires `OnChange`. Day grids use `OnSelect`.

## Room schedules

```gox tab="GOX"
now := time.Now()
events := []giode.CalendarEvent{{Title: "Review", Start: now, End: now.Add(time.Hour)}}
rooms := []giode.ScheduleResource{{Name: "Studio", Events: events}, {Name: "Hall"}}
schedule := <resourcesSchedule resources={rooms} />
```
```go tab="Go"
now := time.Now()
events := []giode.CalendarEvent{{Title: "Review", Start: now, End: now.Add(time.Hour)}}
rooms := []giode.ScheduleResource{{Name: "Studio", Events: events}, {Name: "Hall"}}
schedule := giode.ResourcesSchedule(rooms)
```

`OnEventClick(func(index int, event giode.CalendarEvent))` identifies the resource by its position in the slice. Wrap long lists of rooms in a scroll area. `YearView` provides date navigation. For event editing and range queries, use [CalendarView](calendar.md).

## Constructor reference

Use the names below after `giode.` in Go or as case-insensitive GOX tags. The arguments follow Go order. In GOX use named properties, put content between the tags and supply `style` only when needed.

### Dates and times

| Constructor | Purpose |
| --- | --- |
| `Calendar(st ...Styles)` | Is an inline, keyboard-navigable day grid. |
| `DatePicker(st ...Styles)` | Selects a day or range inline. |
| `DatePickerInput(st ...Styles)` | Opens a day picker from a field. |
| `DateInput(st ...Styles)` | Accepts typed dates as well as calendar selections. |
| `MaskedDateInput(st ...Styles)` | Edits an ISO date in year, month, day order. |
| `TimeInput(st ...Styles)` | Edits hours and minutes. |
| `TimePicker(st ...Styles)` | Offers times in configurable steps. |
| `TimeValue(value TimeOfDay, format string, st ...Styles)` | Formats a clock time with a Go time layout. Empty uses 24-hour time. |
| `TimeGrid(slots []TimeOfDay, onChange func(TimeOfDay), st ...Styles)` | Presents a fixed selection of time slots. |
| `DateTimePicker()` | Combines a date field and time picker. |
| `InlineDateTimePicker(value time.Time, onChange func(time.Time), st ...Styles)` | Keeps its calendar visible while the time is edited. |

### Calendar periods

| Constructor | Purpose |
| --- | --- |
| `MiniCalendar(st ...Styles)` | Shows seven consecutive dates in one row. |
| `WeekPicker(st ...Styles)` | Lists the Monday-based weeks that intersect a month. |
| `WeekPickerInput(st ...Styles)` | Open a week grid from a field. |
| `MonthPicker(st ...Styles)` | Select a month inline. |
| `MonthPickerInput(st ...Styles)` | Open a month grid from a field. |
| `QuarterPicker(st ...Styles)` | Select a quarter inline. |
| `QuarterPickerInput(st ...Styles)` | Open a quarter grid from a field. |
| `YearPicker(st ...Styles)` | Select a year inline. |
| `YearPickerInput(st ...Styles)` | Open a year grid from a field. |

### Schedule views

| Constructor | Purpose |
| --- | --- |
| `Schedule(events []CalendarEvent)` | Displays events in month, week, day and agenda modes. |
| `DayView(events []CalendarEvent)` | A single day with timed events. |
| `WeekView(events []CalendarEvent)` | Seven days with an hourly scale. |
| `MonthView(events []CalendarEvent)` | Events in a month grid. |
| `AgendaView(events []CalendarEvent)` | Events in chronological order. |
| `MobileMonthView(events []CalendarEvent, st ...Styles)` | Shows a month above the selected day's agenda. |
| `YearView(year int, onDayClick func(time.Time), st ...Styles)` | Displays twelve month grids. A day click reports the full date. |

### Resources

| Constructor | Purpose |
| --- | --- |
| `ResourcesSchedule(resources []ScheduleResource, st ...Styles)` | Switch all lanes between day, week and month mode. |
| `ResourcesDayView(resources []ScheduleResource, st ...Styles)` | Compare resource calendars side by side. |
| `ResourcesWeekView(resources []ScheduleResource, st ...Styles)` | One week per resource. |
| `ResourcesMonthView(resources []ScheduleResource, st ...Styles)` | One month per resource. |
