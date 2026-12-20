package gox

import (
	"fmt"
	"strings"
	"testing"
)

func TestStyleValues(t *testing.T) {
	src := `package p

var x = <box style={{
	Padding: 16, Margin: "8 16", BorderRadii: "8 8 0 0", BorderRadius: 12,
	Width: "50%", Height: "fill", MinWidth: 200, Align: "center", Justify: "space-between",
	Wrap: "wrap", Position: "absolute", Overflow: "hidden",
	BoxShadow: "0 8 24 #0000002a", GridColumn: "2 / span 3", GridRow: "span 2",
	Transition: "200ms ease-out", Transform: "rotate(45) scale(1.2) translate(4, 8)",
	AspectRatio: "16/9", BackgroundGradient: "90, #fff, #000", Opacity: 0.5,
	Background: "theme.surface", Gap: gap, FontWeight: "bold",
}}/>
var y = <box style={{Padding: 0, Margin: "4"}}/>
var z = <box style={{Padding: pad}}/>
`
	out, err := Generate("x.gox", []byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{
		`gox_props "github.com/xmhrnx/giode/v2/ui/styles/properties"`,
		"Padding: gox_props.UniformInset(16)",
		"Margin: gox_props.Inset{Top: 8, Right: 16, Bottom: 8, Left: 16}",
		"BorderRadii: gox_props.Corners{TopLeft: 8, TopRight: 8, BottomRight: 0, BottomLeft: 0}",
		"BorderRadius: 12",
		"WidthPct: 50",
		"Height: -1",
		"MinWidth: 200",
		`Align: "center"`,
		`Justify: "space-between"`,
		`Wrap: "wrap"`,
		`Position: "absolute"`,
		`Overflow: "hidden"`,
		`BoxShadow: gox_props.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: "#0000002a"}`,
		"GridColumn: gox_props.Cell(2, 3)",
		"GridRow: gox_props.Span(2)",
		`Transition: gox_props.Transition{Duration: 200000000, Easing: "ease-out"}`,
		"Transform: gox_props.Transform{Rotate: 45, Scale: 1.2, TranslateX: 4, TranslateY: 8}",
		"AspectRatio: 1.7777777777777777",
		`BackgroundGradient: gox_props.Linear(90, "#fff", "#000")`,
		"Opacity: 0.5",
		`Background: "theme.surface"`, `.WithValue("Padding" /*line x.gox:13:29*/, pad)`,
		`.WithValue("Gap" /*line x.gox:10:34*/, gap)`,
		`FontWeight: "bold"`,
		"Padding: gox_props.NoInset",
		"Margin: gox_props.UniformInset(4)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
}

func TestStyleErrors(t *testing.T) {
	for _, c := range []struct{ style, want string }{
		{`Align: "middle"`, `x.gox:3:29: Align: "middle" isn't one of "start", "center", "end", "stretch" or "baseline"`},
		{`Paddng: 4`, "styles have no Paddng; did you mean Padding?"},
		{`align: "middle"`, "Align: "},
		{`Gap: "big"`, "Gap: takes a whole number"},
		{`Gap: 1.5`, "Gap: takes a whole number"},
		{`Width: "half"`, `Width: takes a whole number, "fill" or a percentage`},
		{`Padding: "1 2 3 4 5"`, "Padding: takes a number, or"},
		{`Transition: "200ms bouncy"`, `"bouncy" isn't one of`},
		{`Position: 3`, `Position: takes "static"`},
		{`Gap`, "Name: value pairs"},
	} {
		src := "package p\n\nvar x = <box style={{" + c.style + "}}/>\n"
		_, err := Generate("x.gox", []byte(src), nil)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.style, err, c.want)
		}
	}
}

func TestVisible(t *testing.T) {
	src := `package p

var a = <stack>
	<text>Always</text>
	<visible if={loggedIn}>
		<text>Hello {name}</text>
		<divider/>
	</visible>
</stack>
var b = <visible if={ok}><text>Yes</text></visible>
`
	out, err := Generate("x.gox", []byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{
		"func() []gox_giode.Element {",
		"loggedIn {",
		"return []gox_giode.Element{",
		"return nil",
		"}()...)",
		"func() gox_giode.Element {",
		`return gox_giode.Box(gox_giode.Styles{Display: "none"})`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	for _, c := range []struct{ src, want string }{
		{"<visible><text>a</text></visible>", "<visible> needs if={...}"},
		{"<visible if={a} style={{Gap: 1}}><text>a</text></visible>", "<visible> takes only if={...}"},
		{"<stack if={a}/>", "only <visible> takes if={...}"},
		{"<visible if={a}><text>a</text><text>b</text></visible>", "<visible> on its own takes one element"},
		{"<text><visible if={a}>x</visible></text>", "<text> takes text and {expressions}"},
	} {
		_, err := Generate("x.gox", []byte("package p\n\nvar x = "+c.src+"\n"), nil)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.src, err, c.want)
		}
	}
}

func TestStringStyles(t *testing.T) {
	src := `package p
var left = <box width="37.5%" height="12dp" gap="8" align="center" opacity="75%" padding="4dp 6dp"
  style={{fontSize:"14sp", borderWidth:"1", aspectRatio:"1.5", ScrollBar:"6 auto-hide thumbColor=theme.primary"}}
  onHover={{width:"50%", background:"theme.surface"}} />
var right = <native.Button width={width} style={{padding:space}} onClick={save}>Save</native.Button>
var merged = <text style={shared} width="100%">Name</text>
var image = <box backgroundImage="logo" />
var hidden = <box width="0%" />
var chart = <chart kind={kind} height={height} width="75%" />
`
	formatted, err := Format("view.gox", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Generate("view.gox", formatted, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"WidthPct: 37.5", "Height: 12", "Gap: 8", `Align: "center"`, "Opacity: 0.75", "FontSize: 14", "BorderWidth: 1", "AspectRatio: 1.5",
		`ScrollBar: gox_props.ScrollBar{Width: 6, AutoHide: true, ThumbColor: "theme.primary"}`, ".OnHover(", "WidthPct: 50", `.WithValue("Width"`, `.WithValue("Padding"`, ".With(gox_giode.Styles{", `.WithValue("BackgroundImage", "logo")`, "WidthPct: -1", "WidthPct: 75", ".Height("} {
		if !strings.Contains(string(got), want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func TestInvalidStringStyles(t *testing.T) {
	for _, expr := range []string{`<row width="50%x"/>`, `<box style={{width:"-5%"}}/>`, `<box style={{width:"30%"}} width="80%"/>`, `<text fontSize="tiny"/>`, `<stack gap="12%"/>`, `<box scrollBar="unknown=4"/>`} {
		if _, err := Generate("style.gox", []byte("package p\nvar v = "+expr+"\n"), nil); err == nil {
			t.Errorf("accepted %s", expr)
		}
	}
}

// Compile all schema fields in both GOX forms. This catches new fields
// that would otherwise be left as calls to a nonexistent component setter.
func TestStringStyleCoverage(t *testing.T) {
	samples := map[string]string{
		"int": "8", "float": "0.5", "size": "33.5%", "string": "auto", "ratio": "16/9", "color": "#fff",
		"inset": "4dp 8dp", "corners": "4 8", "span": "span 2", "shadow": "0 1 2 #000",
		"transition": "150ms ease", "transform": "scale(1.2)", "gradient": "90, #fff, #000",
		"image": "logo", "scrollbar": "auto",
	}
	var src strings.Builder
	src.WriteString("package sample\n")
	for _, f := range builtinSchema().Fields {
		value := samples[f.Kind]
		if f.Kind == "enum" {
			value = f.Values[0].Value
		}
		if value == "" {
			t.Fatalf("missing string example for %s", f.Name)
		}
		name := strings.ToLower(f.Name[:1]) + f.Name[1:]
		fmt.Fprintf(&src, "var _ = <box %s=%q/>\n", name, value)
		fmt.Fprintf(&src, "var _ = <box style={{%s: %q}}/>\n", f.Name, value)
		fmt.Fprintf(&src, "var v%s = %q\nvar _ = <box %s={v%s}/>\n", f.Name, value, name, f.Name)
	}
	out, err := Generate("styles.gox", []byte(src.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range builtinSchema().Fields {
		if strings.Contains(string(out), "})."+f.Name+"(") {
			t.Errorf("%s emitted as a method", f.Name)
		}
	}
}
