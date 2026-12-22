//go:build cgo && !ios && !android

package shortcut

import "golang.design/x/hotkey"

const alt = hotkey.ModOption
const super = hotkey.ModCmd
