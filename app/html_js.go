//go:build js && wasm && giode_html

package app

import (
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

func init() {
	htmlInvalidate = webdom.Invalidate
	htmlTitle = func(s string) {
		if d := js.Global().Get("document"); d.Truthy() {
			d.Set("title", s)
		}
	}
	htmlRun = func(a *App, view func() elements.Element) error {
		if a.cfg.OnStartup != nil {
			webdom.Startup = append(webdom.Startup, a.cfg.OnStartup)
		}
		return webdom.Run(a.Title(), func() any { return view() })
	}
}
