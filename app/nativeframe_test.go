package app

import (
	"image/color"
	"runtime"
	"testing"

	"github.com/xmhrnx/giode/ui/styles/properties"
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
	s := a.frameStyle(a.NativeFrame())
	if s.Dark != 2 || !s.HasTitleBar || s.TitleBar != (color.NRGBA{0x10, 0x20, 0x30, 0xff}) || s.HasText || s.Backdrop != 1 || s.Corners != 3 {
		t.Errorf("dark theme: %+v", s)
	}
	properties.SetMode(properties.ModeLight)
	if s := a.frameStyle(a.NativeFrame()); s.Dark != 1 {
		t.Errorf("light theme: appearance %d, want light", s.Dark)
	}
	a.SetNativeFrame(NativeFrame{Appearance: FrameAppearanceDark, ContentUnderTitleBar: true})
	s = a.frameStyle(a.NativeFrame())
	if s.Dark != 2 || s.HasTitleBar {
		t.Errorf("after SetNativeFrame: %+v", s)
	}
	// Content under the title bar is read when the window is created,
	// and only macOS has it.
	if s.UnderTitleBar {
		t.Error("ContentUnderTitleBar applied after the window was created")
	}
	b := New(Config{NativeFrame: NativeFrame{ContentUnderTitleBar: true}})
	if got := b.frameStyle(b.NativeFrame()).UnderTitleBar; got != (runtime.GOOS == "darwin") {
		t.Errorf("ContentUnderTitleBar on %s: %v", runtime.GOOS, got)
	}
}
