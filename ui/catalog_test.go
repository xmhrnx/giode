package ui

import (
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestPatternFields(t *testing.T) {
	for _, tc := range []struct {
		field       *PatternField
		input, want string
	}{
		{MaskInput("AA-##"), "αβ-345", "αβ-34"},
		{MaskedDateInput(), "20240229", "2024-02-29"},
		{PhoneInput(""), "+1 (212) 555+1234", "+12125551234"},
		{PhoneInput(""), "1234567890123456", "123456789012345"},
	} {
		tc.field.ChangeText(tc.input)
		if got := tc.field.Text(); got != tc.want {
			t.Errorf("input %q produced %q, want %q", tc.input, got, tc.want)
		}
	}
	var changes, completions []string
	pin := PinInput(4).OnChange(func(s string) { changes = append(changes, s) }).OnComplete(func(s string) { completions = append(completions, s) })
	pin.SetText("1")
	pin.ChangeText("1a2")
	pin.ChangeText("12345")
	pin.ChangeText("1234a")
	if !slices.Equal(changes, []string{"12", "1234"}) || !slices.Equal(completions, []string{"1234"}) {
		t.Fatalf("changes %v, completions %v", changes, completions)
	}
	if f := MaskedDateInput(); f.validate("2023-02-29") == nil || f.validate("2024-02-29") != nil {
		t.Error("invalid leap year validation")
	}
}

func TestChoicePaths(t *testing.T) {
	nodes := []ChoiceNode{{Label: "Home", Value: "h", Children: []ChoiceNode{{Label: "Kitchen"}, {Label: "Office", Disabled: true}}}, {Label: "City"}}
	for _, p := range []*PathSelector{Cascader(nodes), TreeSelect(nodes)} {
		count := 0
		p.OnChange(func([]string) { count++ })
		p.Choose(0, 0)
		p.Choose(1, 0)
		p.Choose(1, 1)
		p.Choose(1, 10)
		if got := p.Value(); !slices.Equal(got, []string{"h", "Kitchen"}) {
			t.Errorf("path %v", got)
		}
		p.Choose(0, 1)
		if got := p.Value(); !slices.Equal(got, []string{"City"}) || count != 3 {
			t.Errorf("after switching root %v, fired %d", got, count)
		}
	}
}

func TestTrackAndPageChanges(t *testing.T) {
	var changes [][2]float32
	r := RangeSlider(.8, .2).OnChange(func(a, b float32) { changes = append(changes, [2]float32{a, b}) })
	r.size = image.Pt(100, 20)
	r.pick(image.Pt(90, 10), true)
	r.pick(image.Pt(-10, 10), false)
	if lo, hi := r.Range(); lo != .2 || hi != .2 || len(changes) != 2 {
		t.Errorf("range %v, %v, events %v", lo, hi, changes)
	}
	r.SetRange(2, -1)
	if lo, hi := r.Range(); lo != 0 || hi != 1 || len(changes) != 2 {
		t.Error("programmatic range must clamp and be silent")
	}
	dial := AngleSlider()
	dial.size = image.Pt(100, 100)
	dial.pick(image.Pt(100, 50), true)
	if dial.Value() != 90 {
		t.Errorf("clockwise angle %v", dial.Value())
	}
	steps := Stepper(Styles{}, Text("A"), Text("B"))
	steps.Previous()
	if steps.Current() != 0 {
		t.Error("stepper wrapped")
	}
	steps.Loop(true).Previous()
	if steps.Current() != 1 {
		t.Error("looping did not wrap")
	}
	steps.Next()
	if steps.Current() != 0 {
		t.Error("next did not wrap")
	}
}

func TestPeriodsAndResourceNavigation(t *testing.T) {
	zone := time.FixedZone("local", 3600)
	selected := time.Date(2025, 1, 1, 16, 40, 0, 0, zone)
	for _, tc := range []struct {
		p    *PeriodPickerElement
		want string
	}{
		{WeekPickerInput(), "2024-12-30"}, {MonthPicker(), "2025-01-01"}, {QuarterPicker(), "2025-01-01"}, {YearPickerInput(), "2025-01-01"}, {MiniCalendar(), "2025-01-01"},
	} {
		var date time.Time
		tc.p.OnChange(func(v time.Time) { date = v })
		tc.p.Choose(selected)
		if date.Location() != zone || date.Hour() != 0 || date.Format(time.DateOnly) != tc.want {
			t.Errorf("got %v, want %s", date, tc.want)
		}
		tc.p.Move(1)
		if tc.p.Value() != date {
			t.Error("navigating changed selection")
		}
	}
	r := ResourcesMonthView([]ScheduleResource{{Name: "Room"}})
	r.Show(selected.AddDate(0, 0, 30))
	r.move(1)
	if r.day.Format(time.DateOnly) != "2025-02-01" {
		t.Errorf("skipped February: %v", r.day)
	}
}

func TestChartDataAndLayout(t *testing.T) {
	if formattedNumber(-1200034.5, 2) != "-1,200,034.50" {
		t.Error("thousands grouping or sign")
	}
	nodes := []ChartNode{{Children: []ChartNode{{Value: 2}, {Value: 3}}}, {Value: math.NaN()}, {Value: -1}, {Value: math.Inf(1)}}
	parts, total, depth := partitions(nodes, 0)
	if len(parts) != 1 || total != 5 || depth != 2 {
		t.Fatalf("partitions %v weight %v depth %v", parts, total, depth)
	}
	values := []float64{1, 2, 3}
	for _, view := range []Element{
		DonutChart([]string{"A", "B", "C"}, values), GaugeChart(.5, 0, 1),
		RadarChart([]string{"A", "B", "C"}, []ChartSeries{{Values: values}}),
		Treemap(nodes), SunburstChart(nodes), WaffleChart(values), RadialBarChart(nil),
		SankeyChart([]Flow{{From: "A", To: "B", Value: 2}}), BulletChart(1, 2, 3),
		CandlestickChart([]Candle{{High: 4, Low: 1, Open: 2, Close: 3}}),
		QRCode("test"), JsonViewer("{\"arr\":[1,true]}"), Diff("a\nb", "a\nc"), CodeHighlight("var a = 1"),
	} {
		for _, size := range []image.Point{image.Pt(80, 44), image.Pt(420, 260)} {
			Frame(layout.Context{Now: time.Now(), Ops: new(op.Ops), Constraints: layout.Constraints{Max: size}, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}, view)
		}
	}
}

func TestPopoverButtonAndDismiss(t *testing.T) {
	clicks := 0
	b := Button("Open").OnClick(func() { clicks++ })
	p := Popover(b, Text("Details"))
	var router input.Router
	frame := func() {
		gtx := layout.Context{Now: time.Now(), Ops: new(op.Ops), Source: router.Source(), Constraints: layout.Constraints{Max: image.Pt(400, 300)}, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		Frame(gtx, p)
		router.Frame(gtx.Ops)
	}
	frame()
	b.Click()
	frame()
	if !p.Opened() || clicks != 1 {
		t.Fatalf("open %v, button clicks %d", p.Opened(), clicks)
	}
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(380, 270)})
	frame()
	if p.Opened() {
		t.Fatal("press outside left the panel open")
	}
}

func TestRangeKeyboard(t *testing.T) {
	var router input.Router
	slider := RangeSlider(.2, .8)
	frame := func() {
		gtx := layout.Context{Now: time.Now(), Ops: new(op.Ops), Source: router.Source(), Constraints: layout.Exact(image.Pt(200, 32)), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		Frame(gtx, slider)
		router.Frame(gtx.Ops)
	}
	frame()
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(50, 15)}, pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(50, 15)})
	frame()
	frame()
	for _, k := range []key.Name{key.NameHome, key.NameSpace, key.NameEnd} {
		router.Queue(key.Event{Name: k, State: key.Press}, key.Event{Name: k, State: key.Release})
		frame()
	}
	if a, b := slider.Range(); a != 0 || b != 1 {
		t.Fatalf("keyboard range %v – %v", a, b)
	}
}

func TestToggleClickPreservesChange(t *testing.T) {
	for _, control := range []*ToggleElement{Toggle("Active"), Radio("Select"), Burger()} {
		var events []string
		control.OnChange(func(bool) { events = append(events, "change") })
		control.OnClick(func(ClickEvent) { events = append(events, "click") })
		control.Click()
		if !control.Checked() || !slices.Equal(events, []string{"change", "click"}) {
			t.Fatalf("expected a checked control and both handlers, got %v", events)
		}
	}
}
