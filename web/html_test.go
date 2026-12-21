package web_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/form"
	"github.com/xmhrnx/giode/v2/web"
)

func TestStaticHTML(t *testing.T) {
	view := ui.Stack(ui.Styles{Gap: 8, WidthPct: 50},
		web.Tag("h1", nil, "<script>&"),
		ui.Text("hello"), ui.Button("Static"))
	out, err := web.Render(view)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"width:50%", "flex-direction:column", "gap:8px", "<h1>&lt;script&gt;&amp;</h1>", "<button"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "data-giode-action") {
		t.Error("static view has actions")
	}
}

func TestValidationAndPassword(t *testing.T) {
	f := form.New()
	editor := ui.Input.Text("Name")
	password := ui.Input.Text("Password").Password(true)
	password.SetText("secret")
	view := ui.Stack(ui.Styles{}, f.ErrorSummary(), f.InputRow("name", "Name", editor, form.Required()), password)
	f.Submit()
	s, err := web.Render(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s, "secret") || !strings.Contains(s, "Name: Required") {
		t.Fatal(s)
	}
	editor.SetText("Ada")
	s, err = web.Render(view)
	if err != nil || strings.Contains(s, "Required") || !strings.Contains(s, `value="Ada"`) {
		t.Fatal(s, err)
	}
}

func TestRejectUnsafeMarkup(t *testing.T) {
	for _, v := range []any{
		web.Tag("script", nil, "bad"), web.Tag("a", map[string]any{"href": "JaVaScRiPt:bad()"}),
		web.Tag("img", map[string]any{"onerror": "bad()"}), web.Tag("iframe", map[string]any{"srcdoc": "bad"}),
		web.Tag("a", map[string]any{"x\"": "bad"}), web.Island(""), []web.Element{web.Island("x"), web.Island("x")},
	} {
		if s, err := web.Render(v); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestBrowserUnavailable(t *testing.T) {
	if web.Available() {
		t.Skip("browser")
	}
	if _, _, err := web.LocalStorage.Get("a"); !errors.Is(err, web.ErrUnavailable) {
		t.Error(err)
	}
	if err := web.SetCookie(http.Cookie{Name: "test", HttpOnly: true}); err == nil {
		t.Fatal("accepted HttpOnly")
	}
	if err := web.Navigate("javascript:bad()"); err == nil || errors.Is(err, web.ErrUnavailable) {
		t.Fatal("unsafe navigation")
	}
}

func TestBrowserAPIsOutsideBrowser(t *testing.T) {
	if web.Available() {
		t.Skip("browser")
	}
	if web.Fullscreen() || web.HasFocus() || web.DarkMode() || web.ReducedMotion() {
		t.Fatal("browser settings available during prerender")
	}
	if width, height := web.Viewport(); width != 0 || height != 0 {
		t.Fatal("invalid viewport")
	}
	_, keysErr := web.SessionStorage.Keys()
	_, listenErr := web.Listen("resize", func(web.Event) {})
	for _, err := range []error{keysErr, listenErr, web.Blur("input"), web.Focus("input"), web.ScrollIntoView("input"), web.ScrollBy(1, 2), web.Print(), web.ReadClipboard(func(string, error) {}), web.WriteClipboard("", nil), web.RequestFullscreen("", nil), web.Share("x", "", "", nil), web.Download("test", "text/plain", nil)} {
		if !errors.Is(err, web.ErrUnavailable) {
			t.Errorf("got %v, want ErrUnavailable", err)
		}
	}
	if web.Download("../file", "", nil) == nil || web.ReadClipboard(nil) == nil {
		t.Fatal("missing validation")
	}
}

func TestPrerenderDataUnavailable(t *testing.T) {
	var dst any
	if err := web.PrerenderData(&dst); !errors.Is(err, web.ErrUnavailable) {
		t.Fatalf("expected no build data on native targets, got %v", err)
	}
}
