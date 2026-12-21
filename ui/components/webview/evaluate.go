package webview

import (
	"errors"
	"strings"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

type scriptDriver interface {
	evaluate(script string, done func(string, error)) error
}

// ErrHidden indicates that the mounted browser is outside the visible area
// or covered by a popup.
var ErrHidden = errors.New("webview: browser is hidden")

// Evaluate runs app-supplied JavaScript in the current page of a visible
// browser. The script must return a string. Call from the Giode UI goroutine.
// When submission succeeds, done receives the result or execution error on
// the UI goroutine. A view closed while the script is running reports ErrDetached.
// Available with WebKitGTK, WebView2, WKWebView and same-origin browser frames where the page permits evaluation.
func (c *Controller) Evaluate(script string, done func(string, error)) error {
	s := c.slot
	if s == nil || s.driver == nil {
		return ErrDetached
	}
	if s.bounds.Empty() {
		return ErrHidden
	}
	driver, ok := s.driver.(scriptDriver)
	if !ok {
		return platform.ErrNotSupported
	}
	if done == nil || strings.IndexByte(script, 0) >= 0 {
		return errors.New("webview: evaluate requires a callback and a script without NUL bytes")
	}
	return driver.evaluate(script, func(value string, err error) {
		s.host.Post(func() {
			if c.slot != s {
				done("", ErrDetached)
				return
			}
			done(value, err)
		})
	})
}
