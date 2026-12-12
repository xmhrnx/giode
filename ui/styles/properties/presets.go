package properties

import (
	"maps"
	"slices"
)

// Theme names a built-in pair of light and dark palettes.
type Theme string

const (
	ThemeSlate    Theme = "slate"
	ThemeOcean    Theme = "ocean"
	ThemeForest   Theme = "forest"
	ThemeEmber    Theme = "ember"
	ThemeRose     Theme = "rose"
	ThemeIris     Theme = "iris"
	ThemeSand     Theme = "sand"
	ThemeGraphite Theme = "graphite"
)

// Themes lists the presets in display order, starting with the default.
func Themes() []Theme {
	return []Theme{ThemeSlate, ThemeOcean, ThemeForest, ThemeEmber, ThemeRose, ThemeIris, ThemeSand, ThemeGraphite}
}

type swatch struct {
	primary, secondary, background, surface Color
	text, border, muted, accent             Color
}

var presets = map[Theme]struct{ light, dark swatch }{
	ThemeOcean: {
		light: swatch{"#006281", "#004f75", "#f5fcff", "#e0f2fa", "#0b293b", "#b0cedf", "#425e70", "#6440a7"},
		dark:  swatch{"#62d8f7", "#9fcbe0", "#071a26", "#112e40", "#e6f8ff", "#31576d", "#a2c6d7", "#c5acff"},
	},
	ThemeForest: {
		light: swatch{"#116441", "#24583e", "#f7fcf8", "#e5f3e9", "#132e22", "#b2cebc", "#456052", "#8e4608"},
		dark:  swatch{"#65deab", "#a4d6bb", "#0a1c16", "#163529", "#eafff2", "#365d4d", "#a3c7b7", "#f8c072"},
	},
	ThemeEmber: {
		light: swatch{"#ac390e", "#793b24", "#fffaf7", "#ffebe0", "#341e17", "#e4bda8", "#734e41", "#08645e"},
		dark:  swatch{"#ff9b69", "#f6bd9d", "#251511", "#3d241b", "#fff1e8", "#734533", "#dbb4a2", "#71dccc"},
	},
	ThemeRose: {
		light: swatch{"#a4144e", "#803054", "#fff8fb", "#fce7f1", "#371729", "#e8b9ce", "#74455c", "#6941aa"},
		dark:  swatch{"#ff94be", "#e6b0c9", "#23121e", "#3c1d30", "#ffedf5", "#673c54", "#e0afc7", "#c7a8ff"},
	},
	ThemeIris: {
		light: swatch{"#6035bc", "#4e4380", "#fbfaff", "#eeeaff", "#251d43", "#cbc2ea", "#584f76", "#006761"},
		dark:  swatch{"#bea6ff", "#c7bce9", "#17132a", "#292341", "#f5f1ff", "#4f456c", "#bcb3db", "#6ce2cf"},
	},
	ThemeSand: {
		light: swatch{"#805411", "#65532c", "#fffdf5", "#f5efd9", "#302b1f", "#d7c9a5", "#665940", "#35644d"},
		dark:  swatch{"#f6cc70", "#d7c395", "#201c14", "#342d20", "#fff6df", "#605337", "#cbbb99", "#8fd4ac"},
	},
	ThemeGraphite: {
		light: swatch{"#252525", "#404040", "#fafafa", "#eeeeee", "#171717", "#c6c6c6", "#555555", "#374151"},
		dark:  swatch{"#ededed", "#d0d0d0", "#111111", "#242424", "#fafafa", "#484848", "#bababa", "#cbd5e1"},
	},
}

func (p Palette) clone() Palette {
	p.Chart = slices.Clone(p.Chart)
	p.Custom = maps.Clone(p.Custom)
	return p
}

// Palette returns an independent copy for customization with SetPalette.
// The zero value and unknown names use Slate.
func (t Theme) Palette(mode Mode) Palette {
	pair, ok := presets[t]
	p, colors := DefaultLightPalette, pair.light
	if mode == ModeDark {
		p, colors = DefaultDarkPalette, pair.dark
	}
	p = p.clone()
	if ok {
		p.Primary, p.Secondary = colors.primary, colors.secondary
		p.Background, p.Surface = colors.background, colors.surface
		p.Text, p.Border = colors.text, colors.border
		p.Muted, p.Accent = colors.muted, colors.accent
		if mode == ModeDark {
			p.OnPrimary = colors.background
		}
	}
	return p
}

// SetTheme installs both palettes together, preserves the current mode
// and requests one redraw. Apply individual palette overrides afterwards.
func SetTheme(t Theme) {
	light, dark := t.Palette(ModeLight), t.Palette(ModeDark)
	themeMu.Lock()
	lightPalette, darkPalette = light, dark
	themeMu.Unlock()
	notifyTheme()
}
