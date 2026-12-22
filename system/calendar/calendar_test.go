package calendar

import (
	"bytes"
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	e := Event{Title: "Meeting, daily", ID: "1", Start: time.Unix(86400, 0), End: time.Unix(90000, 0)}
	var buf bytes.Buffer
	if err := Write(&buf, e); err != nil {
		t.Fatal(err)
	}
	out, err := Read(&buf)
	if err != nil || len(out) != 1 || out[0].Title != e.Title || !out[0].Start.Equal(e.Start) {
		t.Fatal(out, err)
	}
}
