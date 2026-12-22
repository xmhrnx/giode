//go:build cgo && !ios && !android

package shortcut

import "golang.design/x/hotkey"

const alt = hotkey.Mod1
const super = hotkey.Mod4
