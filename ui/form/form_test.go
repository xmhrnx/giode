package form

import (
	"errors"
	"image"
	"maps"
	"regexp"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/numberinput"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/fonts"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

func TestRules(t *testing.T) {
	for _, tc := range []struct {
		r    Rule
		v    string
		fail bool
	}{
		{Required(), "", true}, {Required(), "  ", true}, {Required(), "x", false},
		{MinLength(3), "ab", true}, {MinLength(3), "", false}, {MinLength(3), "abc", false},
		{MaxLength(2), "abc", true},
		{Email(), "ada@example.com", false}, {Email(), "ada@", true}, {Email(), "Ada <ada@x.io>", true}, {Email(), "ada@localhost", true},
		{Pattern(regexp.MustCompile(`^\d{5}$`), "5 digits"), "1234", true},
		{Number(1, 10), "11", true}, {Number(1, 10), "x", true}, {Number(1, 10), "2.5", false},
		{Matches(func() string { return "pw" }, "Doesn't match"), "pw", false},
		{Check(func(s string) error { return errors.New("taken") }), "bob", true},
	} {
		if got := tc.r(tc.v) != ""; got != tc.fail {
			t.Errorf("rule on %q: failed %v, want %v", tc.v, got, tc.fail)
		}
	}
	if !isRequired(Required("Enter a name")) || isRequired(MinLength(2)) {
		t.Error("required detection")
	}
}

func TestForm(t *testing.T) {
	fonts.UseGofont()
	name, email := input.New("Name"), input.New("Email")
	email.SetText("ada@example.com")
	agree := "no"
	f := New()
	f.Input("name", "Name", name, Required("Enter your name"), MinLength(2))
	f.Input("email", "Email", email, Required(), Email())
	f.Value("agree", "Terms", func() string { return agree }, func(s string) { agree = s },
		func(v string) string {
			if v != "yes" {
				return "Accept the terms"
			}
			return ""
		})
	var submitted map[string]string
	f.OnSubmit(func(v map[string]string) { submitted = v })

	if f.Dirty() || !f.Field("name").Required() || f.Field("agree").Required() {
		t.Fatal("initial state")
	}
	view := elements.Stack(styles.Styles{}, f.ErrorSummary(), f.Row("name", name), f.Row("email", email))
	frame := func() {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(400, 600)}, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		elements.BeginFrame()
		view.Layout(gtx)
		elements.RunAfterLayout()
		elements.EndFrame()
	}
	frame()
	// Errors stay hidden until a submit attempt.
	if len(f.Errors()) != 0 {
		t.Fatal("errors before submit")
	}
	f.Submit()
	frame()
	if submitted != nil {
		t.Fatal("submitted an invalid form")
	}
	errs := f.Errors()
	if len(errs) != 2 || errs[0].Message != "Enter your name" || errs[1].Name != "agree" {
		t.Fatalf("errors %+v", errs)
	}
	// Fixing a field clears its error as it's typed.
	name.SetText("A")
	frame()
	if f.Field("name").Error() != "At least 2 characters" {
		t.Errorf("live: %q", f.Field("name").Error())
	}
	name.SetText("Ada")
	frame()
	if f.Field("name").Error() != "" {
		t.Error("error stayed after the fix")
	}
	agree = "yes"
	f.Submit()
	if submitted == nil || submitted["name"] != "Ada" || submitted["agree"] != "yes" {
		t.Fatalf("submitted %v", submitted)
	}
	if !f.Dirty() || strings.Join(f.DirtyFields(), ",") != "name,agree" {
		t.Errorf("dirty %v", f.DirtyFields())
	}
	f.MarkClean()
	if f.Dirty() {
		t.Error("dirty after MarkClean")
	}
	name.SetText("Grace")
	f.Reset()
	if name.Text() != "Ada" || f.Dirty() || len(f.Errors()) != 0 {
		t.Errorf("reset: %q dirty %v", name.Text(), f.Dirty())
	}
}

func TestErrorSummaryLinkKeepsFocusTarget(t *testing.T) {
	fonts.UseGofont()
	var value string
	focused := false
	f := New()
	f.Value("email", "Email", func() string { return value }, nil, Required(), Email()).
		Focus(func() { focused = true })
	f.Submit()
	summary := f.ErrorSummary()
	link := func(wantLabel string) *elements.Pressable {
		t.Helper()
		elements.BeginFrame()
		elements.BeginSemantics()
		summary.Layout(layout.Context{
			Ops: new(op.Ops), Constraints: layout.Constraints{Max: image.Pt(400, 600)},
		})
		nodes := elements.EndSemantics()
		elements.EndFrame()
		for _, n := range nodes {
			if n.Kind == elements.SemanticLink && n.Label == wantLabel {
				return n.Target.(*elements.Pressable)
			}
		}
		t.Fatalf("missing summary link %q", wantLabel)
		return nil
	}

	first := link("Email: Required")
	value = "invalid"
	second := link("Email: Enter an email address")
	if first != second {
		t.Fatal("editing the field replaced the summary link's focus target")
	}
	second.Click()
	if !focused {
		t.Error("activating the summary link did not focus the field")
	}
}

func TestControlRows(t *testing.T) {
	f := New()
	name := input.New("Your name")
	plan := dropdown.New(styles.Styles{}, "Free", "Pro")
	terms := checkbox.New("Accept")
	count := numberinput.New(1).Decimals(1)
	f.InputRow("name", "Name", name, Required())
	f.ChoiceRow("plan", "Plan", plan)
	f.CheckRow("terms", "Terms", terms, Required())
	f.NumberRow("count", "Quantity", count)
	var values map[string]string
	f.OnSubmit(func(v map[string]string) { values = v })
	f.Submit()
	if values != nil || len(f.Errors()) != 2 {
		t.Fatal("expected name and terms errors")
	}
	name.SetText("Ada")
	plan.SetSelected(1)
	terms.SetChecked(true)
	count.SetValue(3.5)
	f.Submit()
	want := map[string]string{"name": "Ada", "plan": "Pro", "terms": "true", "count": "3.5"}
	if !maps.Equal(values, want) || !f.Dirty() {
		t.Fatalf("submitted %v, want %v", values, want)
	}
	f.MarkClean()
	plan.SetOptions("Pro", "Free")
	plan.SetSelected(1)
	count.SetValue(0)
	terms.SetChecked(false)
	f.Reset()
	if f.Dirty() || !maps.Equal(f.Values(), want) {
		t.Fatalf("reset to %v, want %v", f.Values(), want)
	}
}
