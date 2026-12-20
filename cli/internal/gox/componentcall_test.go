package gox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComponentArguments(t *testing.T) {
	const declarations = `
func Chip(label, theme string) any { return nil }
func Card(title string, st giode.Styles, children ...giode.Element) any { return nil }
func One(child giode.Element, onClick func()) any { return nil }
func Tags(children []string) any { return nil }
func Panel(children []giode.Element, active bool) any { return nil }
type StatusProps struct { Label string; Tone string; Style giode.Styles }
func Status(p StatusProps) any { return nil }
type LinkProps struct { Theme string; Children string; OnClick func() }
func Link(p *LinkProps) any { return nil }
type BannerOptions struct { Children string; Theme string }
func Banner(o BannerOptions) any { return nil }
func Pair(a string, b giode.Element) any { return nil }
func List(st giode.Styles, children ...giode.Element) any { return nil }
`
	for _, tc := range []struct{ expr, want string }{
		{`<Chip theme="theme.success">{Tr("End-to-end encrypted")}</Chip>`, `Chip(Tr("End-to-end encrypted"), "theme.success")`},
		{`<cHiP theme="green">Secure</CHIP>`, `Chip("Secure", "green")`},
		{`<button children="Save"/>`, `gox_giode.Button("Save")`},
		{`<Banner theme="green">Ready</Banner>`, `Banner(BannerOptions{Children: "Ready", Theme: "green"})`},
		{`<List>{a}{b}</List>`, `List(gox_giode.Styles{}, a, b)`},
		{`<Pair>{title}{content}</Pair>`, `Pair(title, content)`},
		{`<Status>New</Status>`, `Status(StatusProps{Label: "New"})`},
		{`<Status style={{Gap: 8}}>New</Status>`, `Status(StatusProps{Label: "New", Style: gox_giode.Styles{Gap: 8}})`},
		{`<Link/>`, `Link(&LinkProps{})`},
		{`<Chip theme="green"></Chip>`, `Chip("", "green")`},
		{`<Chip theme="green" label="Secure"/>`, `Chip("Secure", "green")`},
		{`<Chip children="Secure" theme="green"/>`, `Chip("Secure", "green")`},
		{`<Chip theme="green">Total {n}</Chip>`, `Chip(gox_fmt.Sprintf("Total %v", n), "green")`},
		{`<Chip props={"Secure", "green"} onClick={save}/>`, `Chip("Secure", "green").OnClick(save)`},
		{`<One onClick={save}><text>Secure</text></One>`, `One(gox_giode.Text("Secure"), save)`},
		{`<Card children={rows} title="x"/>`, `Card("x", gox_giode.Styles{}, rows...)`},
		{`<Panel active><text>First</text>{...rows}</Panel>`, `Panel(append(append([]gox_giode.Element{}, gox_giode.Text("First")), rows...), true)`},
		{`<Tags>First{"!"}{name}</Tags>`, `Tags([]string{"First!", name})`},
		{`<Link onClick={save} theme="green">Secure</Link>`, `Link(&LinkProps{Theme: "green", Children: "Secure", OnClick: save})`},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			got := compactChildCalls(t, "var widget = "+tc.expr+"\n"+declarations)
			if !strings.Contains(got, tc.want) {
				t.Errorf("expected %s in %s", tc.want, got)
			}
		})
	}
}

func TestComponentErrors(t *testing.T) {
	const prefix = `package sample
func Chip(label, theme string) any { return nil }
func RowItem(children giode.Element, n int) any { return nil }
var x = `
	for _, tc := range []struct{ expr, want string }{
		{`<Chip props={"A"} theme="green"/>`, "cannot combine positional"},
		{`<Chip theme="green" label="a">b</Chip>`, "children"},
		{`<Chip theme="green" children="a">b</Chip>`, "children"},
		{`<Chip theme="green"><text>Bad</text></Chip>`, "takes text"},
		{`<Chip theme={}/>`, "needs a value"},
		{`<Chip label="A"/>`, "needs theme"},
		{`<RowItem n={1}><text>A</text><text>B</text></RowItem>`, "one child"},
		{`<RowItem><text>A</text></RowItem>`, "needs n"},
	} {
		_, err := Generate(filepath.Join(t.TempDir(), "view.gox"), []byte(prefix+tc.expr), nil)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", tc.expr, tc.want, err)
		}
	}
}

func TestComponentScope(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "chip.go"), []byte(`package sample
func Chip(label, theme string) string {return label+theme}
`), 0600)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Generate(filepath.Join(dir, "view.gox"), []byte(`package sample
var title = <chip theme="green">Secure</chip>
func view(Chip func() string) string { return <Chip/> }
`), nil)
	if err != nil || strings.Contains(string(got), "import") || !strings.Contains(string(got), "Chip()") {
		t.Fatalf("%s: %v", got, err)
	}
}

func TestComponentDeclarations(t *testing.T) {
	for _, tc := range []struct {
		name, declarations, want string
	}{
		{"receiver", `
type screen struct{}
func (*screen) Banner(theme, children string) string { return children }
func (s *screen) view() string { return <s.bANNER theme="green">Secure</s.Banner> }`,
			`s.Banner("green", "Secure")`},
		{"interface", `
type renderer interface { Title(text string, size int) string }
func view(r renderer) string { return <r.Title size={3}>News</r.Title> }`,
			`r.Title("News", 3)`},
		{"nested fields", `
type panel struct { Render func(label string, count int) string }
type app struct { Menu panel }
func view(a app) string { return <a.menu.reNDer count={4}>Files</a.Menu.Render> }`,
			`a.Menu.Render("Files", 4)`},
		{"alias", `
func Caption(children, color string) string { return children }
func view() string { A := Caption; B := A; return <B color="red">Hi</B> }`,
			`B("Hi", "red")`},
		{"named callback", `
type Template func(label string, selected bool) string
func view(tpl Template) string { return <tpl selected>Profile</tpl> }`,
			`tpl("Profile", true)`},
		{"named struct", `
type Options struct { Heading string; Size int }
func Hero(o Options) string { return o.Heading }
var a = <Hero size={3}>News</Hero>`, `Hero(Options{Heading: "News", Size: 3})`},
		{"whole struct", `
type User struct { Name string }
func Profile(user User) string { return user.Name }
var a = <Profile user={current}/>`, `Profile(current)`},
		{"button override", `
func Button(caption string, priority int) string { return caption }
var a = <bUtToN priority={3}>News</button>`, `Button("News", 3)`},
		{"typed collection", `
type Action struct{}
func Actions(children []Action) any { return children }
var a = <Actions>{first}{last}</Actions>`, `Actions([]Action{first, last})`},
		{"lazy child", `
func Lazy(title string, content func() giode.Element) any { return nil }
var a = <Lazy title="News"><text>Read</text></Lazy>`,
			`Lazy("News", func() gox_giode.Element { return gox_giode.Text("Read") })`},
		{"multiple slots", `
func Columns(left giode.Element, gap int, right func() giode.Element) any {return nil}
var a = <Columns gap={4}>{first}{last}</Columns>`,
			`Columns(first, 4, func() gox_giode.Element { return last })`},
		{"number", `
func Counter(value int, active bool) any { return value }
var a = <Counter active>{12}</Counter>`, `Counter(12, true)`},
		{"contextual child", `var a = <Accordion><item title="Files" children={body}/></Accordion>`,
			`.Item("Files", func() gox_giode.Element { return body })`},
		{"literal list child", `var a = <stack children={<text>Read</text>}/>`,
			`gox_giode.Stack(gox_giode.Styles{}, gox_giode.Text("Read"))`},
		{"container", `var a = <Table children={rows}/>`, `gox_giode.Table(gox_giode.Styles{}, rows...)`},
		{"builder", `var a = <Accordion><item title="Files" children={<text>Read</text>}/></Accordion>`,
			`.Item("Files", func() gox_giode.Element { return gox_giode.Text("Read") })`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := compactChildCalls(t, tc.declarations); !strings.Contains(got, tc.want) {
				t.Fatalf("expected %s in %s", tc.want, got)
			}
		})
	}
}
