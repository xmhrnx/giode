package gox

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Compile the source as users do. Exercise setter return types, argument
// evaluation, lazy bodies and the case where a setter depends on added items.
func TestDeclarativeProperties(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":       "module sample\n\ngo 1.22\n\nrequire github.com/xmhrnx/giode/v2 v2.0.0\nreplace github.com/xmhrnx/giode/v2 => ./giode\n",
		"giode/go.mod": "module github.com/xmhrnx/giode/v2\n\ngo 1.22\n",
		"giode/widget.go": fakeGiode + `
 type PaginationElement struct {el; Page,Total int; Changed func(int)}
 func Pagination(total int, st ...Styles) *PaginationElement {return &PaginationElement{Total:total}}
 func(p *PaginationElement) SetCurrent(page int){p.Page=page}
 func(p *PaginationElement) OnChange(fn func(int))*PaginationElement{p.Changed=fn;return p}
 type AccordionElement struct {el; Views []func() Element; Open []bool; Single bool}
 func Accordion(...Styles)*AccordionElement{return &AccordionElement{}}
 func(a *AccordionElement) Item(title string, view func() Element)*AccordionElement{a.Views=append(a.Views,view);a.Open=append(a.Open,false);return a}
 func(a *AccordionElement) SetExpanded(i int,b bool){a.Open[i]=b}
 func(a *AccordionElement) SingleOpen(b bool)*AccordionElement{a.Single=b;return a}
 `,
		"design/chip.gox": `package design
import "github.com/xmhrnx/giode/v2"
type Options struct { Heading string; Emphasis bool }
type Palette struct{}
type Control struct { Label string; Press func() }
func (*Palette) Button(label string) *Control { return &Control{Label: label} }
func (c *Control) OnClick(press func()) { c.Press = press }
func New() *Palette { return &Palette{} }
func (*Palette) Header(o Options) Options { return o }
func (*Palette) Section(title string, body func() giode.Element) func() giode.Element { return body }
func Tr(s string) string { return "translated " + s }
func Chip(label, theme string) string { return label + ":" + theme }
type CardProps struct { Title string; Children []giode.Element; OnClick func() }
func Card(props CardProps) CardProps { return props }
func Row(title string, st giode.Styles, children ...giode.Element) giode.Element {
	return <stack style={st}>{...children}</stack>
}
`,
		"design_test.gox": `package sample
import (
 "testing"
 design "sample/design"
 "github.com/xmhrnx/giode/v2"
)
type widgets struct { Render func(label string, disabled bool) string }
func TestMethodProps(t *testing.T) {
 palette := design.New()
 clicked := 0
 button := <palette.Button onClick={func(){clicked++}}>Open</palette.Button>
 button.Press()
 if clicked != 1 || button.Label != "Open" { t.Fatal(button, clicked) }
 h := <palette.Header emphasis>News</palette.Header>
 if h.Heading != "News" || !h.Emphasis { t.Fatal(h) }
 h2 := <palette.Header o={h} />
 if h != h2 { t.Fatal(h2) }
 sections := 0
 draw := func() giode.Element { sections++; return <text>Read</text> }
 body := <palette.Section title="News">{draw()}</palette.Section>
 if sections != 0 || body() == nil || sections != 1 {t.Fatal(sections)}
 w := widgets{Render: func(s string, b bool) string { if b {return "disabled "+s}; return s }}
 if s := <w.Render disabled>More</w.Render>; s != "disabled More" { t.Fatal(s) }
 Render := w.Render
 if s := <Render disabled={false} children="Open" />; s != "Open" { t.Fatal(s) }
 {
  Render := func(level int, text string) string { if level == 2 {return text}; return "" }
  if s := <Render level={2}>Second scope</Render>; s != "Second scope" { t.Fatal(s) }
 }
}
func TestCustomProps(t *testing.T) {
 calls := 0
 var rows = []giode.Element{<text>Second</text>}
 chip := <dEsIgN.cHiP theme="theme.success">{design.Tr("End-to-end encrypted")}</design.chip>
 if chip != "translated End-to-end encrypted:theme.success" { t.Fatal(chip) }
 Chip := design.Chip
 short := <Chip theme="theme.success">{design.Tr("End-to-end encrypted")}</Chip>
 if short != chip { t.Fatal(short) }
 card := <design.Card onClick={func(){ calls++ }} title={chip}>
    <design.Row style={{Gap: 8}} title="Example"><text>First</text></design.Row>
    {...rows}
 </design.Card>
 card.OnClick()
 if calls != 1 || len(card.Children) != 2 || card.Title != chip { t.Fatal(calls,card) }
}
`,
		"bare.gox": `package sample
 import app "github.com/xmhrnx/giode/v2"
 var bare = <pagination total={2} />
 `,
		"props_test.gox": `package sample
 import (
 "testing"
 ui "github.com/xmhrnx/giode/v2"
 )
 type control struct{ v int }
 func custom()*control{return &control{}}
 func(c *control) Extend(a,b int)*control{return &control{a+b}}
 func(c *control) OnAnything(f func(int)){f(c.v)}
 func(c *control) End()*control{c.v++;return c}
 func TestProps(t *testing.T){
 calls,seen:=0,0
 total:=func()int{calls++;return 20}
 pager:=<ui.pagination total={total()} setCurrent={2} OnChange={func(p int){seen=p}} />
 pager.Changed(3)
 if calls!=1||pager.Total!=20||pager.Page!=2||seen!=3 {t.Fatal(pager,calls,seen)}
 var built int
 acc:=<accordion setExpanded={1,true} singleOpen>
     <item title="First"><text>A</text></item>
     <item title="Second" content={func()ui.Element {built++;return <text>B</text>}}/>
 </accordion>
 if built!=0||!acc.Open[1]||!acc.Single {t.Fatal(built,acc)}
 acc.Views[1]()
 if built!=1{t.Fatal(built)}
 if c:=<custom extend={3,4} end={} onAnything={func(v int){seen=v}} />;c.v!=8||seen!=8{t.Fatal(c)}
 }
 `,
	}
	for name, src := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if filepath.Ext(name) == Ext {
			out, err := Format(path, []byte(src))
			if err != nil {
				t.Fatal(err)
			}
			second, err := Format(path, out)
			if err != nil || string(out) != string(second) {
				t.Fatalf("unstable formatting: %s, %v", second, err)
			}
			src = string(out)
		}
		if err := os.WriteFile(path, []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	overlay, err := Overlay(dir, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-buildvcs=false", "-overlay", overlay, ".")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
