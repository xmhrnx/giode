package ui

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/components/appshell"
	"github.com/xmhrnx/giode/v2/ui/components/chart"
	"github.com/xmhrnx/giode/v2/ui/components/combobox"
	"github.com/xmhrnx/giode/v2/ui/components/datagrid"
	"github.com/xmhrnx/giode/v2/ui/components/datepicker"
	"github.com/xmhrnx/giode/v2/ui/components/emojipicker"
	"github.com/xmhrnx/giode/v2/ui/components/icon"
	"github.com/xmhrnx/giode/v2/ui/components/lazylist"
	"github.com/xmhrnx/giode/v2/ui/components/licenses"
	"github.com/xmhrnx/giode/v2/ui/components/palette"
	"github.com/xmhrnx/giode/v2/ui/components/richedit"
	"github.com/xmhrnx/giode/v2/ui/components/tabs"
	"github.com/xmhrnx/giode/v2/ui/components/transition"
	"github.com/xmhrnx/giode/v2/ui/components/treeview"
	"github.com/xmhrnx/giode/v2/ui/components/virtuallist"
	"github.com/xmhrnx/giode/v2/ui/components/webview"
)

func TestHTMLCatalog(t *testing.T) {
	st := Styles{}
	body := func() Element { return Text("Content") }
	open := true
	rows := func() int { return 3 }
	item := func(i int) Element { return body() }
	key := func(i int) any { return i }
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var easing transition.Easing
	var transitionKind transition.Kind
	mark := NewLandmark("main")
	source := datagrid.NewSliceSource([]string{"Cell"}, func(s string, _ string) any { return s })
	for _, tc := range []struct {
		name string
		view Element
		want string
	}{
		{"accordion", Accordion().Item("Section", body), "<details"},
		{"appshell", appshell.New(appshell.Config{Header: appshell.Header(24, body()), Main: body()}), "<header"},
		{"autocomplete", Autocomplete("Name", []string{"Alice"}), "<datalist"},
		{"avatar", Avatar("Ada Lovelace"), "AL"},
		{"badge", Badge("new"), "new"},
		{"button", Button("Hello"), "<button"},
		{"calendarview", CalendarView(), "<time"},
		{"chart", chart.New(chart.Bar).SetSeries(chart.Series{Values: []float64{2, 3}}), "<rect"},
		{"checkbox", Checkbox("Yes"), "checkbox"},
		{"chip", Chip("Chip"), "Chip"},
		{"colorpicker", ColorPicker("#ffffff"), "color"},
		{"combobox", combobox.New("Filter").Strings("Blue"), "<datalist"},
		{"mentions", combobox.NewMentions(Input.Text("User")), "User"},
		{"multiselect", combobox.NewMulti("Tag").Strings("Red"), "Red"},
		{"copybutton", CopyButton(func() string { return "copy" }), "data-g-copy"},
		{"datagrid", DataGrid(source, []datagrid.Column{{Key: "key", Title: "Name"}}), "Cell"},
		{"datepicker", datepicker.New(), "date"},
		{"range", datepicker.NewRange(), "End"},
		{"time", datepicker.NewTime(), "time"},
		{"datetime", datepicker.NewDateTime(), "datetime-local"},
		{"calendar", DatePicker(), "date"},
		{"dialog", Dialog(&open, body), "<dialog"},
		{"doctabs", DocTabs(), "g-group"},
		{"drawer", Drawer(&open, 0, 200, body), "g-drawer"},
		{"dropdown", Select(st, "Green"), "<select"},
		{"emojipicker", emojipicker.New(), "Search emoji"},
		{"icon", icon.SVG("M0 0L10 10Z"), "<path"},
		{"iconbutton", IconButton(body()), "<button"},
		{"image", Image(img), "data:image/png"},
		{"input", TextInput("Name"), "<input"},
		{"keyboard", KeyboardInput(body()), "Content"},
		{"lazylist", lazylist.New(rows, key, item), "listitem"},
		{"licenses", licenses.New([]byte("[]")), "<section"},
		{"markdown", Markdown("# Header\n\n> Quoted\n\n**Bold**"), "Quoted"},
		{"menu", Menu(), "g-menu"},
		{"menubar", MenuBar(), "<nav"},
		{"numberinput", NumberInput(42), "number"},
		{"pagination", Pagination(10), "Pagination"},
		{"palette", palette.New(), "hidden"},
		{"progress", Progress(.4), "<progress"},
		{"richedit", richedit.New("Editor").SetText("Hi"), "Hi"},
		{"scroll", Scroll(body), "Content"},
		{"segmented", SegmentedControl("A", "B"), "radio"},
		{"sheet", Sheet(&open, body), "Content"},
		{"skiplink", SkipLink("Skip", mark), "#main"},
		{"slider", Slider(), "range"},
		{"spinner", Spinner(), "g-spinner"},
		{"splitpane", SplitPane(body, body), "g-split"},
		{"swipeable", Swipeable(body, nil, nil), "g-swipe"},
		{"tabs", Tabs(st, tabs.Tab{Label: "Tab", View: body}), "Content"},
		{"terminal", Terminal(), "<pre"},
		{"title", H1("Heading"), "<h1"},
		{"titlebar", TitleBar(nil, "Window"), "Window"},
		{"toaster", Toaster(), "aria-live"},
		{"toggle", Switch("Switch"), "switch"},
		{"tooltip", Tooltip(body(), "Hint"), "Hint"},
		{"transition", transition.New(body(), transitionKind, time.Second, easing), "Content"},
		{"tree", treeview.New(func() []treeview.Node { return nil }, nil), "<ul"},
		{"virtual", virtuallist.New(rows, 32, item), "listitem"},
		{"lazygrid", virtuallist.NewGrid(rows, 120, item), "grid-template-columns"},
		{"webview", webview.New().HTML("<p>Hi</p>"), "sandbox"},
		{"zoom", Zoomable(body), "Content"},
		{"code", CodeHighlight("package main"), "package"},
		{"qr", QRCode("Hello"), "data:image/png"},
		{"ring", RingProgress(.6), "data:image/png"},
		{"popover", Popover(Button("Open"), body()), "<details"},
		{"tree select", TreeSelect([]ChoiceNode{{Label: "Choice"}}), "Choice"},
		{"tabs stepper", Stepper(st, body(), body()), "Content"},
		{"toggle button", Toggle("Press"), "Press"},
		{"rating", Rating(5), "radio"},
		{"range slider", RangeSlider(.1, .8), "Maximum"},
		{"mask", MaskInput("##"), "<input"},
		{"month", MonthPicker(), "month"},
		{"color input", ColorInput("#808080", nil), "color"},
		{"spoiler", Spoiler(12, body()), "Show more"},
		{"resource schedule", ResourcesSchedule(nil), "g-resources"},
		{"skeleton", Skeleton(), "g-skeleton"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := webdom.Render("", tc.view)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(doc.Body, tc.want) {
				t.Errorf("expected %q in %.250s", tc.want, doc.Body)
			}
		})
	}
}

func TestHTMLNativeControls(t *testing.T) {
	value := TextInput("Value")
	controls := []Element{Checkbox("A"), Switch("B"), Select(Styles{}, "a", "b"), Slider(), NumberInput(4), value, Textarea("Description"), ColorPicker("#fff"), SegmentedControl("A", "B"), Toggle("Flag"), Accordion().Item("Details", func() Element { return Text("Body") }), DatePickerInput()}
	doc, err := webdom.Render("", controls)
	if err != nil || doc.Interactive {
		t.Fatalf("native page requires Go, err %v: %.1200s", err, doc.Body)
	}
	var saved string
	controls = append(controls, Button("Save").OnClick(func() { saved = value.Text() }))
	doc, err = webdom.Render("", controls)
	if err != nil || !doc.Interactive {
		t.Fatalf("missing interactive runtime, err %v", err)
	}
	for _, handlers := range doc.Actions {
		if fn, ok := handlers["input"].(func(string)); ok {
			fn("updated")
		}
	}
	for _, handlers := range doc.Actions {
		if fn, ok := handlers["click"].(func()); ok {
			fn()
		}
	}
	if saved != "updated" {
		t.Fatalf("got %q", saved)
	}
}

func TestHTMLBoundedList(t *testing.T) {
	var rendered []int
	l := virtuallist.NewGrid(func() int { return 1000000 }, 150, func(i int) Element { rendered = append(rendered, i); return Text("row") })
	doc, err := webdom.Render("", l)
	if err != nil || len(rendered) != 4 || !strings.Contains(doc.Body, "data-g-window") {
		t.Fatal(err, len(rendered))
	}
	var scroll func(string)
	for _, events := range doc.Actions {
		if fn, ok := events["scroll"].(func(string)); ok {
			scroll = fn
		}
	}
	if scroll == nil {
		t.Fatal("missing viewport listener")
	}
	// The browser reports a 450x300 viewport. Three columns fit at 150px.
	scroll("0 450 300 49999800")
	if _, err = webdom.Render("", l); err != nil {
		t.Fatal(err)
	}
	scroll("15000 450 300 49999800")
	rendered = nil
	doc, err = webdom.Render("", l)
	if err != nil || len(rendered) != 6 || rendered[0] != 300 || rendered[5] != 305 || !strings.Contains(doc.Body, "height:15000px") {
		t.Fatal(err, rendered)
	}
}

// Before Go starts the browser coalesces edits. The last value must be enough
// to restore each control, even when several pages or toggles were clicked.
func TestHTMLPassiveControls(t *testing.T) {
	flag, pager := Toggle("Flag"), Pagination(20)
	doc, err := webdom.Render("", []Element{flag, pager})
	if err != nil || doc.Interactive || len(doc.Actions) != 2 {
		t.Fatalf("expected two passive controls, got %d actions, interactive %v, err %v", len(doc.Actions), doc.Interactive, err)
	}
	for _, handlers := range doc.Actions {
		switch apply := handlers["click"].(type) {
		case func(bool):
			apply(false)
		case func(string):
			apply("12")
		default:
			t.Fatalf("unexpected binding %T", apply)
		}
	}
	if flag.Checked() || pager.Current() != 12 {
		t.Fatalf("flag %v, page %d", flag.Checked(), pager.Current())
	}
}
