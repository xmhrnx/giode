package app

import (
	"github.com/xmhrnx/giode/v2/internal/platform/giopatch"
	"github.com/xmhrnx/giode/v2/ui/fonts"
)

func init() { giopatch.SetDecorationFonts(fonts.Collection) }
