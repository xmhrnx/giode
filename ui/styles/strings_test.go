package styles

import (
	"image"
	"reflect"
	"testing"
	"time"

	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func TestEveryStyleAcceptsStrings(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	RegisterStyleImage("logo", img)
	defer RegisterStyleImage("logo", nil)
	samples := map[string]string{
		"size": "120dp", "int": "12", "float": "0.5", "ratio": "16/9", "string": "auto", "color": "theme.primary",
		"inset": "4 8dp 12 16", "corners": "8 4", "gradient": "90deg, #222, rgba(0, 0, 0, 0.5)",
		"shadow": "1 2 3 4 theme.primary", "span": "2 / span 3", "transition": "200ms ease-out",
		"transform": "rotate(30deg) scale(1.5) translate(-2dp, 5dp)", "image": "logo",
		"scrollbar": "8 auto-hide thumbColor=theme.primary radius=4 inset=2",
	}
	fields := fieldsByName()
	if len(fields) != reflect.TypeFor[Styles]().NumField() {
		t.Fatal("missing style metadata")
	}
	for _, field := range fields {
		t.Run(field.Name, func(t *testing.T) {
			raw := samples[field.Kind]
			if field.Kind == "enum" {
				raw = field.Values[0].Value
			}
			if raw == "" {
				t.Fatalf("no example for %s", field.Kind)
			}
			var st Styles
			if err := st.SetValue(field.Name, raw); err != nil {
				t.Fatal(err)
			}
			if reflect.ValueOf(st).FieldByName(field.Name).IsZero() {
				t.Errorf("lost %s=%q", field.Name, raw)
			}
		})
	}
}

func TestParseStyles(t *testing.T) {
	st, err := ParseStyles(map[string]string{
		"width": "37.5%", "Height": "fill", "gap": "08", "Opacity": "50%", "borderRadius": "6dp",
		"padding": "4 8 12", "Margin": "0", "transition": "250ms ease-out", "fontSize": "13.5sp", "fontWeight": "700",
		"backgroundGradient": "linear-gradient(90deg, theme.primary, rgba(0, 0, 0, .5))",
		"gridColumn":         "2 / span 3", "boxShadow": "0 4 8 #123",
		"transform": "translate(4, 8) scale(1.5)", "ScrollBar": "6 auto-hide trackColor=transparent",
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.WidthPct != 37.5 || st.Height != -1 || st.Gap != 8 || st.Opacity != .5 || st.BorderRadius != 6 || st.FontSize != 13.5 || st.FontWeight != "700" {
		t.Fatal(st)
	}
	if st.Padding != (properties.Inset{Top: 4, Right: 8, Bottom: 12, Left: 8}) || st.Margin != properties.NoInset {
		t.Fatal(st)
	}
	if st.Transition.Duration != 250*time.Millisecond || st.Transition.Easing != "ease-out" || st.GridColumn != properties.Cell(2, 3) {
		t.Fatal(st)
	}
	if st.Transform.TranslateY != 8 || st.Transform.Scale != 1.5 || st.BoxShadow.Blur != 8 || len(st.BackgroundGradient.Stops) != 2 {
		t.Fatal(st)
	}
	if st.ScrollBar.Width != 6 || !st.ScrollBar.AutoHide || st.ScrollBar.TrackColor != "transparent" {
		t.Fatal(st)
	}
	if st.With(Styles{Width: 24}).WidthPct != 0 || (Styles{Width: 24}).With(st).Width != 0 {
		t.Fatal("fixed and percent widths conflicted")
	}
}

func TestValueErrorsAndTypedValues(t *testing.T) {
	st := Styles{Width: 80}
	for name, value := range map[string]string{"gap": "large", "width": "NaN%", "Height": "-2%", "align": "middle", "Padding": "3px x", "maxLines": "3dp", "unknown": "5", "Transform": "rotate(4) rotate(5)", "ScrollBar": "bad=true", "Transition": "1s wrong", "BackgroundImage": "missing"} {
		if err := st.SetValue(name, value); err == nil {
			t.Errorf("accepted %s=%q", name, value)
		}
	}
	if st != (Styles{Width: 80}) {
		t.Fatal("invalid values changed the style")
	}
	type size string
	st = st.WithValue("width", size("25%")).WithValue("padding", properties.UniformInset(6)).WithValue("gap", int32(3))
	if st.Width != 0 || st.WidthPct != 25 || st.Padding.Top != 6 || st.Gap != 3 {
		t.Fatal(st)
	}
	st = st.WithValue("Width", 120)
	if st.WidthPct != 0 || st.Width != 120 {
		t.Fatal(st)
	}
}
