package calendarview

import (
	"time"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (v *CalendarView) WebNode() dom.Node {
	from, to := v.Range()
	n := dom.El("section", dom.Attrs{"class": "g-calendar"})
	if v.showHeader {
		n = n.Add(dom.El("header", dom.Attrs{"class": "g-group"}, dom.Button("Previous", func() { v.step(-1) }), v.title(from, to), dom.Button("Next", func() { v.step(1) })))
	}
	events := v.visible(from, to)
	for day := from; day.Before(to); day = day.AddDate(0, 0, 1) {
		end := day.AddDate(0, 0, 1)
		date := day.Format(time.DateOnly)
		var label any = dom.El("time", dom.Attrs{"datetime": date}, day.Format("Mon 2 Jan"))
		if v.onDay != nil {
			label = dom.Button(label, func() { v.onDay(day) })
		}
		row := dom.El("section", nil, dom.El("h3", nil, label))
		for _, ev := range events {
			if !ev.Start.Before(end) || (!ev.End.After(day) && ev.Start.Before(day)) {
				continue
			}
			text := ev.Title
			if !ev.AllDay {
				text = ev.Start.In(v.zone).Format("15:04") + " " + text
			}
			var item any = text
			if v.onClick != nil {
				item = dom.Button(text, func() { v.onClick(*ev) })
			}
			row = row.Add(dom.El("div", nil, item))
		}
		if v.onCreate != nil {
			row = row.Add(dom.Button("Add event", func() { v.onCreate(day, end, true) }))
		}
		n = n.Add(row)
	}
	return n
}
