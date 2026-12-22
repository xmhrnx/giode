//go:build js && giode_html

package dnd

import "syscall/js"

func init() {
	browserDrag = js.Global().Get("DataTransfer").Truthy()
}
