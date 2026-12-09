package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestToGOX(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		input  string
		wanted string
	}{
		{
			name:   "button and handler",
			input:  `add := giode.Button("Add").OnClick(func() { count++ })`,
			wanted: `add := <button onClick={func() { count++ }}>Add</button>`,
		},
		{
			name: "stack preserves evaluation and spread",
			input: "return giode.Stack(style(),\n" +
				"\tgiode.Text(label, giode.Styles{FontSize: 18}),\n\trows()...,\n)",
			wanted: "return <stack style={style()}>\n" +
				"\t       <text props={label} style={giode.Styles{FontSize: 18}} />\n" +
				"\t       {...rows()}\n       </stack>",
		},
		{
			name:   "grouped constructors and chained setters",
			input:  `field := giode.Input.Text("Name").Required(true).OnChange(update)`,
			wanted: `field := <giode.Input.Text props={"Name"} />.Required(true).OnChange(update)`,
		},
		{
			name:   "handlers stay ordered",
			input:  `field := giode.Input.Text("Name").OnChange(update).OnSubmit(save)`,
			wanted: `field := <giode.Input.Text props={"Name"} onChange={update} onSubmit={save} />`,
		},
		{
			name:   "repeat setter remains valid",
			input:  `add := giode.Button("Add").OnClick(old).OnClick(new)`,
			wanted: `add := <button onClick={old}>Add</button>.OnClick(new)`,
		},
		{
			name:   "literal and dynamic text keep their values",
			input:  `a, b, c := giode.Text("  "), giode.Text("Say <hi>"), giode.Text(label())`,
			wanted: `a, b, c := <text props={"  "} />, <text props={"Say <hi>"} />, <text props={label()} />`,
		},
		{
			name:   "empty style uses default for container",
			input:  `giode.Row(giode.Styles{}, items...)`,
			wanted: `<row>{...items}</row>`,
		},
		{
			name:   "variadic styles use exact Go arguments",
			input:  `giode.Button(label, styles...)`,
			wanted: `<giode.Button props={label, styles...} />`,
		},
		{
			name: "works after a fragment import",
			input: "import \"example.org/widget\"\n" +
				"btn := giode.Button(widget.Label())",
			wanted: "import \"example.org/widget\"\n" +
				"btn := <button props={widget.Label()} />",
		},
		{
			name: "handles several code groups",
			input: "type Screen struct { visible bool }\n\n" +
				"icon := giode.Icon(\"home\")",
			wanted: "type Screen struct { visible bool }\n\n" +
				"icon := <icon>home</icon>",
		},
		{
			name:   "Go comments inside expressions survive",
			input:  "giode.Button(\"Go\").OnClick(func() {\n\t// Keep the state updated.\n\tadvance()\n})",
			wanted: "<button onClick={func() {\n\t// Keep the state updated.\n\tadvance()\n}}>Go</button>",
		},
		{
			name:   "ellipses remain sample placeholders",
			input:  `giode.Button("Go").OnClick(func() { ... })`,
			wanted: `<button onClick={func() { ... }}>Go</button>`,
		},
		{
			name:   "shadowed names are ordinary Go",
			input:  "giode := fake()\ngiode.Button(\"Go\")",
			wanted: "giode := fake()\ngiode.Button(\"Go\")",
		},
		{
			name:   "unrelated calls remain Go",
			input:  "giode.SetLocale(\"fr\")\nfmt.Println(\"giode.Button()\")",
			wanted: "giode.SetLocale(\"fr\")\nfmt.Println(\"giode.Button()\")",
		},
		{
			name: "unused facade import is removed",
			input: "package main\n\nimport g \"github.com/xmhrnx/giode/v2\"\n\n" +
				"var view = g.Text(\"Learn GOX\")\n",
			wanted: "package main\n\nvar view = <text>Learn GOX</text>\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := toGOX(tc.input); got != tc.wanted {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.wanted)
			}
		})
	}
}

func TestVariantsOnlyIncludesChangedSources(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := variants(strings.NewReader(`["giode.Text(\"Hello\")", "not a Go sample", "x := 1"]`), &out); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[`giode.Text("Hello")`] != "<text>Hello</text>" {
		t.Errorf("unexpected variants %v", got)
	}
}
