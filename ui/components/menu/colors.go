package menu

import (
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// The defaults follow the theme (SetMode, SetPalette): a menu is the
// window's background color, with its text, in light and dark mode.
var (
	defaultBackground properties.Color = "theme.background"
	defaultText       properties.Color = "theme.text"
	defaultDisabled   properties.Color = "theme.muted"
	defaultHover      properties.Color = "theme.text/0.08"
	defaultSeparator  properties.Color = "theme.border"
	// defaultBorder and defaultShadow outline the panel; menu.New's
	// styles replace them (BorderColor "transparent" for none).
	defaultBorder = kit.PopupBorder
	defaultShadow = kit.PopupShadow
)
