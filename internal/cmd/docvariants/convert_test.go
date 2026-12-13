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
			name:   "pressable label and handler stay on the opening tag",
			input:  `giode.Pressable(draw, style).Label(label).OnClick(handle)`,
			wanted: `<pressable content={draw} style={style} label={label} onClick={handle} />`,
		},
		{
			name: "stack preserves evaluation and spread",
			input: "return giode.Stack(style(),\n" +
				"\tgiode.Text(label, giode.Styles{FontSize: 18}),\n\trows()...,\n)",
			wanted: "return <stack style={style()}>\n" +
				"\t       <text text={label} style={giode.Styles{FontSize: 18}} />\n" +
				"\t       {...rows()}\n       </stack>",
		},
		{
			name:   "grouped constructors and chained setters",
			input:  `field := giode.Input.Text("Name").Required(true).OnChange(update)`,
			wanted: `field := <input required={true} onChange={update}>Name</input>`,
		},
		{
			name:   "handlers stay ordered",
			input:  `field := giode.Input.Text("Name").OnChange(update).OnSubmit(save)`,
			wanted: `field := <input onChange={update} onSubmit={save}>Name</input>`,
		},
		{
			name:   "named constructor argument and fluent methods",
			input:  "giode.Pagination(20).OnChange(update)",
			wanted: "<pagination total={20} onChange={update} />",
		},
		{
			name:  "menu items and shortcut retain their order",
			input: "giode.Menu().Item(\"Open\", open).Shortcut(\"Mod+O\").Separator().Item(\"Close\", close)",
			wanted: "<menu>\n\t<item label=\"Open\" onClick={open} shortcut=\"Mod+O\" />\n" +
				"\t<separator />\n\t<item label=\"Close\" onClick={close} />\n</menu>",
		},
		{
			name: "configuration comments are retained",
			input: "giode.Input.Number(12).Range(6, 96). // allow values in range\n" +
				"\tStep(1)",
			wanted: "<number value={12} range={6, 96 /* allow values in range */} step={1} />",
		},
		{
			name:  "accordion child remains lazy",
			input: "giode.Accordion().Item(\"One\", func() giode.Element { return giode.Text(\"Hello\") }).SingleOpen(true)",
			wanted: "<accordion singleOpen={true}>\n\t<item title=\"One\">\n\t\t<text>Hello</text>\n" +
				"\t</item>\n</accordion>",
		},
		{
			name:   "select options and zero-argument setter",
			input:  "giode.Input.Select(giode.Styles{}, \"Small\", \"Medium\")",
			wanted: "<select>\n\t<option>Small</option>\n\t<option>Medium</option>\n</select>",
		},
		{
			name:   "incomplete tabs retain zero-value fields",
			input:  "giode.Tabs(giode.Styles{}, giode.Tab{Label: \"Empty\"})",
			wanted: "<tabs>\n\t<tab props={giode.Tab{Label: \"Empty\"}} />\n</tabs>",
		},

		{
			name:   "repeat setter remains valid",
			input:  `add := giode.Button("Add").OnClick(old).OnClick(new)`,
			wanted: `add := giode.Button("Add").OnClick(old).OnClick(new)`,
		},
		{
			name:   "method on a parenthesized widget stays Go",
			input:  `(giode.Button("Go")).Layout(gtx)`,
			wanted: `(giode.Button("Go")).Layout(gtx)`,
		},
		{
			name:   "keep a field receiver in Go and convert the other argument",
			input:  `show(giode.Button("Go").Layout, giode.Text("Ready"))`,
			wanted: `show(giode.Button("Go").Layout, <text>Ready</text>)`,
		},
		{
			name:   "literal and dynamic text keep their values",
			input:  `a, b, c := giode.Text("  "), giode.Text("Say <hi>"), giode.Text(label())`,
			wanted: `a, b, c := <text text="  " />, <text text="Say <hi>" />, <text text={label()} />`,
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
				"btn := <button label={widget.Label()} />",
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
			name:   "initializer does not shadow its own tag",
			input:  "menu := giode.Menu()",
			wanted: "menu := <menu />",
		},
		{
			name:   "preceding declaration keeps the tag qualified",
			input:  "menu := customMenu()\nview := giode.Menu()",
			wanted: "menu := customMenu()\nview := <giode.Menu />",
		},
		{
			name: "framework tag does not call a same-package function",
			input: "func Pagination() giode.Element { return page }\n" +
				"func view() giode.Element { return giode.Pagination(20) }",
			wanted: "func Pagination() giode.Element { return page }\n" +
				"func view() giode.Element { return <giode.Pagination total={20} /> }",
		},
		{
			name:   "function argument keeps aliased tags qualified",
			input:  "func view(input string) giode.Element { return giode.Input.Text(input) }",
			wanted: "func view(input string) giode.Element { return <giode.Input.Text placeholder={input} /> }",
		},
		{
			name:   "out-of-scope declarations do not affect a tag",
			input:  "if visible { menu := special(); show(menu) }\nview := giode.Menu()",
			wanted: "if visible { menu := special(); show(menu) }\nview := <menu />",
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
