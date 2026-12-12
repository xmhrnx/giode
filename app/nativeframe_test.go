package app

import (
	"image"
	"image/color"
	"runtime"
	"testing"

	"gioui.org/op"

	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// NativeFrame resolves for the platform: theme tokens to the theme's
// colors, the theme appearance to the theme's mode.
func TestNativeFrameStyle(t *testing.T) {
	defer properties.SetMode(properties.CurrentMode())
	a := New(Config{NativeFrame: NativeFrame{Appearance: FrameAppearanceTheme, TitleBar: "#102030", Backdrop: FrameBackdropMica, Corners: FrameCornersSquare}})
	if a.NativeFrame().Backdrop != FrameBackdropMica {
		t.Fatal("Config.NativeFrame isn't the frame's style")
	}
	properties.SetMode(properties.ModeDark)
	s := a.frameStyle(a.NativeFrame(), a.underTitleBar())
	if s.Dark != 2 || !s.HasTitleBar || s.TitleBar != (color.NRGBA{0x10, 0x20, 0x30, 0xff}) || s.HasText || s.Backdrop != 1 || s.Corners != 3 {
		t.Errorf("dark theme: %+v", s)
	}
	properties.SetMode(properties.ModeLight)
	if s := a.frameStyle(a.NativeFrame(), a.underTitleBar()); s.Dark != 1 {
		t.Errorf("light theme: appearance %d, want light", s.Dark)
	}
	a.SetNativeFrame(NativeFrame{Appearance: FrameAppearanceDark, ContentUnderTitleBar: true})
	s = a.frameStyle(a.NativeFrame(), a.underTitleBar())
	if s.Dark != 2 || s.HasTitleBar {
		t.Errorf("after SetNativeFrame: %+v", s)
	}
	// Content under the title bar is a creation-time option on macOS
	// and on Windows versions supporting native caption buttons.
	if s.UnderTitleBar {
		t.Error("ContentUnderTitleBar applied after the window was created")
	}
	b := New(Config{NativeFrame: NativeFrame{ContentUnderTitleBar: true}})
	if got := b.frameStyle(b.NativeFrame(), b.underTitleBar()).UnderTitleBar; got != underTitleBarHere() {
		t.Errorf("ContentUnderTitleBar on %s: %v", runtime.GOOS, got)
	}
}

// A portal window's native frame follows the main window's until it
// gets its own.
func TestPortalNativeFrame(t *testing.T) {
	a := New(Config{NativeFrame: NativeFrame{TitleBar: "#112233"}})
	w := &PortalWindow{a: a, osFrame: true}
	if got := w.NativeFrame().TitleBar; got != "#112233" {
		t.Errorf("following the main window: title bar %q", got)
	}
	a.SetNativeFrame(NativeFrame{TitleBar: "#445566"})
	if got := w.NativeFrame().TitleBar; got != "#445566" {
		t.Errorf("after the main window's changed: title bar %q", got)
	}
	own := NativeFrame{Appearance: FrameAppearanceDark}
	w2 := &PortalWindow{a: a, osFrame: true, nativeFrame: &own}
	if got := w2.NativeFrame(); got.Appearance != FrameAppearanceDark || got.TitleBar != "" {
		t.Errorf("its own frame from PortalOptions: %+v", got)
	}
	w.SetNativeFrame(NativeFrame{Corners: FrameCornersSquare})
	a.SetNativeFrame(NativeFrame{TitleBar: "#778899"})
	if got := w.NativeFrame(); got.Corners != FrameCornersSquare || got.TitleBar != "" {
		t.Errorf("after SetNativeFrame it should keep its own: %+v", got)
	}
	// Without a native view there's nothing to apply to.
	w.updateNativeFrame()
	if w.frame.applied {
		t.Error("applied a frame to a window that doesn't exist yet")
	}
}

// The window's background leaves the system buttons' place clear, and
// the app answers Windows' hit test from the last frame's title bar.
func TestCaptionButtonsHole(t *testing.T) {
	ops := new(op.Ops)
	fillExcept(ops, color.NRGBA{A: 255}, image.Pt(800, 600), image.Rect(662, 0, 800, 32))
	fillExcept(ops, color.NRGBA{A: 255}, image.Pt(800, 600), image.Rectangle{})

	a := New(Config{})
	areas := []elements.CaptionRect{
		{Rect: image.Rect(0, 0, 800, 40), Caption: true},
		{Rect: image.Rect(100, 4, 180, 36), Caption: false}, // a tab
	}
	a.captionAreas.Store(&areas)
	if !a.captionAt(a.NativeHandle(), image.Pt(400, 20)) || a.captionAt(a.NativeHandle(), image.Pt(120, 20)) || a.captionAt(a.NativeHandle(), image.Pt(400, 100)) {
		t.Error("caption hit test: want the bar but its tab and the content")
	}
}

func TestThemedWindowDefaults(t *testing.T) {
	defer properties.SetTheme(properties.ThemeSlate)
	defer properties.SetMode(properties.CurrentMode())
	properties.SetMode(properties.ModeLight)
	a := New(Config{Theme: properties.ThemeOcean})
	if a.cfg.Background != "theme.background" || a.cfg.Frameless || a.underTitleBar() {
		t.Fatal("expected a themed opaque window with a standard OS caption")
	}
	f := a.NativeFrame()
	if f != ThemedFrame() {
		t.Fatalf("frame = %+v", f)
	}
	for _, mode := range []properties.Mode{properties.ModeLight, properties.ModeDark} {
		properties.SetMode(mode)
		s := a.frameStyle(f, false)
		p := properties.ThemeOcean.Palette(mode)
		if s.TitleBar != properties.CalcColor(p.Surface) || s.Text != properties.CalcColor(p.Text) ||
			s.Border != properties.CalcColor(p.Border) || (s.Dark == 2) != (mode == properties.ModeDark) {
			t.Errorf("wrong %s native frame %+v", mode, s)
		}
	}
	properties.SetTheme(properties.ThemeForest)
	if s := a.frameStyle(f, false); s.TitleBar != properties.CalcColor("theme.surface") {
		t.Fatal("live theme change did not reach the window")
	}
}

func TestExplicitWindowStyles(t *testing.T) {
	system := NativeFrame{Appearance: FrameAppearanceSystem}
	a := New(Config{NativeFrame: system, Background: "#123456"})
	if a.NativeFrame() != system || a.cfg.Background != "#123456" {
		t.Fatal("explicit styles replaced by defaults")
	}
	for _, cfg := range []Config{{Transparent: true}, {NativeFrame: NativeFrame{Backdrop: FrameBackdropMica}}} {
		if New(cfg).cfg.Background != "" {
			t.Fatal("the default background covered a transparent window or backdrop")
		}
	}
}
