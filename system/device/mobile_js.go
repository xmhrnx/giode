package device

import (
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

func init() {
	mobileBrowser = func() bool {
		g := js.Global()
		return browser.Has(g, "matchMedia") && g.Call("matchMedia", "(pointer: coarse)").Get("matches").Bool()
	}
}
