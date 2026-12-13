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
