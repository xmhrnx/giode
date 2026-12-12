package properties

import (
	"math"
	"testing"
)

func TestThemePairs(t *testing.T) {
	resetTheme(t)
	seen := make(map[Color]bool)
	for _, theme := range Themes() {
		t.Run(string(theme), func(t *testing.T) {
			SetMode(ModeDark)
			before := ThemeVersion()
			SetTheme(theme)
			if ThemeVersion() != before+1 || CurrentMode() != ModeDark {
				t.Fatal("preset should change both palettes in one update and keep the mode")
			}
			for _, mode := range []Mode{ModeLight, ModeDark} {
				t.Run(string(mode), func(t *testing.T) {
					SetMode(mode)
					p := theme.Palette(mode)
					if seen[p.Primary] || CalcColor("theme.primary") != CalcColor(p.Primary) {
						t.Fatalf("duplicate or inactive primary %q", p.Primary)
					}
					seen[p.Primary] = true
					for _, bg := range []Color{p.Background, p.Surface} {
						for _, fg := range []Color{p.Text, p.Muted, p.Primary, p.Secondary, p.Accent,
							p.Info, p.Success, p.Warning, p.Danger} {
							checkContrast(t, fg, bg)
						}
					}
					checkContrast(t, p.OnPrimary, p.Primary)
					checkContrast(t, "theme.titletext", "theme.titlebar")
					if CalcColor("theme.frameborder") != CalcColor(p.Border) {
						t.Error("frame border did not follow the palette")
					}
				})
			}
		})
	}
}

func checkContrast(t *testing.T, foreground, background Color) {
	t.Helper()
	linear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	luminance := func(token Color) float64 {
		c := CalcColor(token)
		if c.A != 255 {
			t.Fatalf("%s is not opaque", token)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	a, b := luminance(foreground), luminance(background)
	if ratio := (max(a, b) + .05) / (min(a, b) + .05); ratio < 4.5 {
		t.Errorf("%s on %s has contrast %.2f, want 4.5 or higher", foreground, background, ratio)
	}
}

func TestThemeOverrides(t *testing.T) {
	resetTheme(t)
	SetTheme(ThemeForest)
	SetMode(ModeDark)
	p := ThemeForest.Palette(ModeDark)
	p.Chart[0] = "#abcdef"
	p.TitleBar, p.TitleText, p.FrameBorder = "#132513", "#fffcef", "#678967"
	SetPalette(ModeDark, p)
	p.Chart[0] = "#111111"
	if CalcColor("theme.chart1") != Hex("#abcdef") || ThemeForest.Palette(ModeDark).Chart[0] == "#abcdef" {
		t.Error("editing the chart colors leaked across palettes")
	}
	for token, want := range map[string]Color{
		"theme.titleBar": p.TitleBar, "theme.titletext": p.TitleText, "theme.frameBorder": p.FrameBorder,
	} {
		if CalcColor(token) != CalcColor(want) {
			t.Errorf("%s ignored override %s", token, want)
		}
	}
	SetHighContrast(true)
	defer SetHighContrast(false)
	if CalcColor("theme.titlebar") != CalcColor("theme.surface") {
		t.Error("high contrast did not take precedence over the frame override")
	}
}
