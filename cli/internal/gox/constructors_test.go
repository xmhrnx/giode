package gox

import (
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestConstructorProperties(t *testing.T) {
	tests := []struct{ expression, call string }{
		{`<NaTiVe.bUtToN onClick={save}>Save</native.button>`, `gox_native.Button("Save").OnClick(save)`},
		{`<native.Select onChange={selectItem}><option>Today</option><option>{tomorrow}</option></native.Select>`, `gox_native.Select([]string{"Today", gox_fmt.Sprint(tomorrow)}).OnChange(selectItem)`},
		{`<native.ios.SegmentedControl><option>Day</option></native.ios.SegmentedControl>`, `gox_native_ios.SegmentedControl([]string{"Day"})`},
		{`<native.android.FloatingActionButton onClick={add}>+</native.android.FloatingActionButton>`, `gox_native_android.FloatingActionButton("+").OnClick(add)`},
		{`<native.View widget={myWidget} onMount={mounted} onUnmount={dispose}/>`, `gox_native.New(myWidget).OnMount(mounted).OnUnmount(dispose)`},
		{`<native.Map longitude={lng} latitude={lat} onError={fail}/>`, `gox_native.Map(lat, lng).OnError(fail)`},
		{`<native.Switch checked={on} onChange={toggle}/>`, `gox_native.Switch().Checked(on).OnChange(toggle)`},
		{`<pAgInAtIoN onChange={changed} total={20}/>`, `gox_giode.Pagination(20).OnChange(changed)`},
		{
			`<lazyGrid count={count} minCellWidth={120} item={tile} style={{Gap: 8}} cellHeight={96} onReachEnd={more}/>`,
			`gox_giode.LazyGrid(count, 120, tile, gox_giode.Styles{Gap: 8}).CellHeight(96).OnReachEnd(more)`,
		},
		{`<menuBar><menu label="File"><item label="New" onClick={create}/></menu></menuBar>`, `gox_giode.MenuBar().Entry("File", gox_giode.Menu().Item("New", create))`},
		{`<accordion/>`, `gox_giode.Accordion()`},
		{`<cArD><title>Hello</title></CaRd>`, `gox_giode.Card(gox_giode.Styles{}, gox_giode.Title(2, "Hello"))`},
		{`<rangeSlider onChange={changed} />`, `gox_giode.RangeSlider(0, 1).OnChange(changed)`},
		{`<collapse open={ok}><backgroundImage img={img}/></collapse>`, `gox_giode.Collapsible(ok, gox_giode.BackdropImage(img, gox_giode.Styles{}))`},
		{`<segmentedControl><option>One</option><option>Two</option></segmentedControl>`, `gox_giode.SegmentedControl("One", "Two")`},
		{`<tagsInput><option value="a">Alpha</option></tagsInput>`, `gox_giode.TagsInput("").Options([]gox_giode.ComboOption{gox_giode.ComboOption{Value: "a", Label: "Alpha"}}...)`},
		{`<carousel><slide>One</slide></carousel>`, `gox_giode.Carousel(gox_giode.Styles{}, gox_giode.Stack(gox_giode.Styles{}, gox_giode.Text("One")))`},
		{`<popover><button>Open</button><text>Details</text></popover>`, `gox_giode.Popover(gox_giode.Button("Open"), gox_giode.Text("Details"))`},
		{`<modal open={&open}><text>A</text><text>B</text></modal>`, `gox_giode.Modal(&open, func() gox_giode.Element { return gox_giode.Stack(gox_giode.Styles{}, gox_giode.Text("A"), gox_giode.Text("B")) })`},
		{`<splitter><text>A</text><text>B</text></splitter>`, `gox_giode.Splitter(func() gox_giode.Element { return gox_giode.Text("A") }, func() gox_giode.Element { return gox_giode.Text("B") })`},
		{`<monthPickerInput onChange={changed} />`, `gox_giode.MonthPickerInput().OnChange(changed)`},
		{`<resourcesSchedule resources={lanes} onEventClick={pick}/>`, `gox_giode.ResourcesSchedule(lanes).OnEventClick(pick)`},
		{`<barChart series={items} onSelect={pick}/>`, `gox_giode.BarChart(items).OnSelect(pick)`},
		{`<fileButton app={app} onChange={read}>Import</fileButton>`, `gox_giode.FileButton(app, "Import").OnChange(read)`},
		{`<input label="Search" placeholder="City"/>`, `gox_giode.Input.Text("City").Label("Search")`},
		{`<autoComplete options={cities} placeholder="City"/>`, `gox_giode.Input.AutoComplete("City", cities)`},
		{`<input.select options={cities}/>`, `gox_giode.Input.Select(gox_giode.Styles{}, cities...)`},
		{`<button label="Save" onClick={save}/>`, `gox_giode.Button("Save").OnClick(save)`},
		{`<canvas draw={paint}/>`, `gox_giode.Canvas(gox_giode.Styles{}, paint)`},
		{`<dialog open={&open}><button>Close</button></dialog>`, `gox_giode.Dialog(&open, func() gox_giode.Element { return gox_giode.Button("Close") })`},
		{`<tableCell>{value}</tableCell>`, `gox_giode.TableCell(gox_giode.Styles{}, value)`},
		{`<chart kind={kind} style={{Height: 200}}/>`, `gox_giode.Chart(kind).Style(gox_giode.Styles{Height: 200})`},
		{`<tabs props={style, a, b}/>`, `gox_giode.Tabs(style, a, b)`},
	}
	for _, tc := range tests {
		got, err := Generate(filepath.Join(t.TempDir(), "view.gox"), []byte("package sample\nvar view = "+tc.expression+"\n"), nil)
		if err != nil {
			t.Fatalf("%s: %v", tc.expression, err)
		}
		stripped := regexp.MustCompile(`/\*line [^*]*\*/`).ReplaceAll(got, nil)
		pretty, err := format.Source(stripped)
		if err != nil || !strings.Contains(strings.Join(strings.Fields(string(pretty)), " "), tc.call) {
			t.Errorf("%s: expected %s in %s", tc.expression, tc.call, pretty)
		}
	}
}

func TestConstructorScope(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "components.gox"), []byte(`package sample
func Other() any { return <text>abc</text> }
func Pagination() any { return 1 }
`), 0600); err != nil {
		t.Fatal(err)
	}
	src := `package sample
import ui "github.com/xmhrnx/giode/v2"
var mine = <pagination/>
var builtin = <UI.PAGINATION total={20}/>
`
	got, err := Generate(filepath.Join(dir, "view.gox"), []byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "Pagination()") || !strings.Contains(string(got), "ui.Pagination(") || strings.Contains(string(got), "gox_giode") {
		t.Fatal(string(got))
	}
}

func TestConstructorPropertyErrors(t *testing.T) {
	for _, tc := range []struct{ expr, message string }{
		{`<pagination/>`, "needs total"},
		{`<pagination total={}/>`, "total needs a value"},
		{`<pagination props={2} total={3}/>`, "cannot combine positional"},
		{`<badge text="a">b</badge>`, "unexpected children"},
	} {
		_, err := Generate(filepath.Join(t.TempDir(), "view.gox"), []byte("package sample\nvar x = "+tc.expr+"\n"), nil)
		if err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: want %q, got %v", tc.expr, tc.message, err)
		}
	}
}

func TestLocalConstructorBindings(t *testing.T) {
	dir := t.TempDir()
	src := `package sample
import ui "github.com/xmhrnx/giode/v2"
type controls struct { Pagination func() int }
func custom(ui controls, Accordion func() int) {
	_ = <ui.Pagination/>
	_ = <Accordion/>
}
func nested() {
	_ = <button onClick={func(){ ui := controls{}; _ = <ui.Pagination/> }}>Go</button>
}
var normal = <ui.pagination total={4}/>
`
	got, err := Generate(filepath.Join(dir, "view.gox"), []byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, find := range []string{"ui.Pagination()", "Accordion()", "ui.Pagination("} {
		if !strings.Contains(string(got), find) {
			t.Errorf("missing %s in output: %s", find, got)
		}
	}
}

func TestForeignConstructorQualifier(t *testing.T) {
	const src = `package sample
import giode "example.com/foreign"
var widget = <giode.Pagination props={4}/>
`
	got, err := Generate(filepath.Join(t.TempDir(), "view.gox"), []byte(src), nil)
	if err != nil || strings.Contains(string(got), giodePath) || !strings.Contains(string(got), "giode.Pagination(") {
		t.Fatalf("%v: %s", err, got)
	}
}

func TestContentCallbacks(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{`<splitPane><text>Left</text><text>Right</text></splitPane>`, `gox_giode.SplitPane(func() gox_giode.Element { return gox_giode.Text("Left") }, func() gox_giode.Element { return gox_giode.Text("Right") })`},
		{`<pressable>{item}</pressable>`, `gox_giode.Pressable(func(gox_giode.PressState) gox_giode.Element { return item })`},
		{`<draggable payload={row}>{item}</draggable>`, `gox_giode.Draggable(row, func(gox_giode.DragState) gox_giode.Element { return item })`},
		{`<dropTarget>{item}</dropTarget>`, `gox_giode.DropTarget(func(gox_giode.DropState) gox_giode.Element { return item })`},
	} {
		got := compactChildCalls(t, "var widget = "+tc.expr)
		if !strings.Contains(got, tc.want) {
			t.Errorf("expected %s in %s", tc.want, got)
		}
	}
}

func TestUserInputNamespace(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input.go"), []byte("package demo\nvar Input struct { Checkbox func() int }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Generate(filepath.Join(dir, "view.gox"), []byte("package demo\nvar check = <Input.Checkbox/>\n"), nil)
	if err != nil || strings.Contains(string(got), giodeName) || !strings.Contains(string(got), "Input.Checkbox()") {
		t.Fatalf("%v: %s", err, got)
	}
}

func TestWebViewImport(t *testing.T) {
	for _, tc := range []struct{ imports, tag, call string }{
		{"", `<WeBViEw url="https://example.org" onNavigate={nav} onLoad={loaded}/>`,
			`gox_webview.New().URL("https://example.org").OnNavigate(nav).OnLoad(loaded)`},
		{`import browser "github.com/xmhrnx/giode/v2/ui/components/webview"`,
			`<webview key="a" html={page} controller={ctl} onError={fail}/>`,
			`browser.New().Key("a").HTML(page).Controller(ctl).OnError(fail)`},
		{"", `<webview style={{FlexGrow: 1}} />`, `gox_webview.New(gox_giode.Styles{FlexGrow: 1})`},
	} {
		src := "package sample\n" + tc.imports + "\nvar x = " + tc.tag + "\n"
		out, err := Generate(filepath.Join(t.TempDir(), "view.gox"), []byte(src), nil)
		if err != nil {
			t.Fatal(err)
		}
		clean := regexp.MustCompile(`/\*line [^*]*\*/`).ReplaceAll(out, nil)
		pretty, err := format.Source(clean)
		if err != nil || strings.Count(string(out), webviewPath) != 1 || !strings.Contains(string(pretty), tc.call) {
			t.Fatalf("want %s, got %s (%v)", tc.call, out, err)
		}
		if !strings.Contains(tc.tag, "style") && strings.Contains(string(out), giodeName) {
			t.Fatalf("unused framework import: %s", out)
		}
	}
}

func TestOptionalNativeImports(t *testing.T) {
	for _, tc := range []struct {
		src         string
		want, avoid []string
	}{
		{`var save = <native.Button>Save</native.Button>`, []string{nativePath, `gox_native.Button(`}, []string{`"github.com/xmhrnx/giode/v2"`, webviewPath}},
		{`import sys "github.com/xmhrnx/giode/v2/native"
var save = <sys.Button>Save</sys.Button>
var text = <native.TextInput placeholder="Name"/>`, []string{"sys.Button(", "sys.TextInput("}, []string{"gox_native"}},
		{`var row = <row><webview url={url}/><native.windows.Calendar fallback={<native.Calendar/>}/></row>`, []string{webviewPath, nativePath + "/windows", "gox_native.Calendar("}, nil},
		{`var save = <button>Save</button>`, []string{"gox_giode.Button("}, []string{nativePath, webviewPath}},
	} {
		out, err := Generate(filepath.Join(t.TempDir(), "view.gox"), []byte("package sample\n"+tc.src+"\n"), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range tc.want {
			if !strings.Contains(string(out), s) {
				t.Errorf("missing %q in %s", s, out)
			}
		}
		for _, s := range tc.avoid {
			if strings.Contains(string(out), s) {
				t.Errorf("unexpected %q in %s", s, out)
			}
		}
	}
}
