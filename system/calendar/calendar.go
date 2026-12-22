// Package calendar reads and creates portable iCalendar calendars.
package calendar

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/emersion/go-ical"
	"github.com/google/uuid"
	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/system/files"
)

type Event struct {
	ID, Title, Location, Description string
	Start, End                       time.Time
}

func Read(r io.Reader) ([]Event, error) {
	cal, err := ical.NewDecoder(r).Decode()
	if err != nil {
		return nil, err
	}
	var out []Event
	for _, ev := range cal.Events() {
		start, err := ev.DateTimeStart(time.Local)
		if err != nil {
			return nil, err
		}
		end, err := ev.DateTimeEnd(time.Local)
		if err != nil {
			return nil, err
		}
		text := func(key string) string { s, _ := ev.Props.Text(key); return s }
		out = append(out, Event{text("UID"), text("SUMMARY"), text("LOCATION"), text("DESCRIPTION"), start, end})
	}
	return out, nil
}
func Write(w io.Writer, events ...Event) error {
	cal := ical.NewCalendar()
	cal.Props.SetText("VERSION", "2.0")
	cal.Props.SetText("PRODID", "-//Giode//Calendar//EN")
	for _, e := range events {
		if e.Start.IsZero() || !e.End.After(e.Start) {
			return errors.New("calendar: invalid times")
		}
		if e.ID == "" {
			e.ID = uuid.NewString()
		}
		ev := ical.NewEvent()
		ev.Props.SetText("UID", e.ID)
		ev.Props.SetText("SUMMARY", e.Title)
		ev.Props.SetText("DESCRIPTION", e.Description)
		ev.Props.SetText("LOCATION", e.Location)
		ev.Props.SetDateTime("DTSTART", e.Start.UTC())
		ev.Props.SetDateTime("DTEND", e.End.UTC())
		ev.Props.SetDateTime("DTSTAMP", time.Now().UTC())
		cal.Children = append(cal.Children, ev.Component)
	}
	return ical.NewEncoder(w).Encode(cal)
}
func Open(ctx context.Context, a *app.App) ([]Event, error) {
	f, err := files.Open(ctx, a, files.Filter{Extensions: []string{"ics"}})
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Read(f)
}
func Create(ctx context.Context, a *app.App, event Event) error {
	f, err := files.Save(ctx, a, "event.ics")
	if err != nil {
		return err
	}
	return errors.Join(Write(f, event), f.Close())
}
