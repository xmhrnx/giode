package web

import (
	"errors"
	"strconv"
	"strings"
)

// Origin is the scheme, host and optional port of the current page.
func Origin() string            { return read("location", "origin") }
func Host() string              { return read("location", "host") }
func Protocol() string          { return read("location", "protocol") }
func Referrer() string          { return read("document", "referrer") }
func ReadyState() string        { return read("document", "readyState") }
func Visibility() string        { return read("document", "visibilityState") }
func UserAgent() string         { return read("navigator", "userAgent") }
func SecureContext() bool       { return read("window", "isSecureContext") == "true" }
func CookiesEnabled() bool      { return read("navigator", "cookieEnabled") == "true" }
func Go(delta int) error        { return call("history", "go", delta) }
func HistoryLength() int        { n, _ := strconv.Atoi(read("history", "length")); return n }
func Print() error              { return call("window", "print") }
func Stop() error               { return call("window", "stop") }
func ScrollTo(x, y int) error   { return call("window", "scrollTo", x, y) }
func ScrollBy(dx, dy int) error { return call("window", "scrollBy", dx, dy) }
func ScrollPosition() (x, y float64) {
	x, _ = strconv.ParseFloat(read("window", "scrollX"), 64)
	y, _ = strconv.ParseFloat(read("window", "scrollY"), 64)
	return
}

// Viewport returns the viewport dimensions in CSS pixels.
func Viewport() (width, height int) {
	width, _ = strconv.Atoi(read("window", "innerWidth"))
	height, _ = strconv.Atoi(read("window", "innerHeight"))
	return
}
func PixelRatio() float64 {
	r, _ := strconv.ParseFloat(read("window", "devicePixelRatio"), 64)
	return r
}
func Matches(query string) bool {
	v, _, _ := browser("window", "matchMedia", query)
	return v == "true"
}
func DarkMode() bool        { return Matches("(prefers-color-scheme: dark)") }
func ReducedMotion() bool   { return Matches("(prefers-reduced-motion: reduce)") }
func HasFocus() bool        { v, _, _ := browser("document", "hasFocus"); return v == "true" }
func TextSelection() string { v, _, _ := browser("window", "getSelection"); return v }

// Focus and ScrollIntoView resolve a literal element ID, without a CSS selector.
func Focus(id string) error          { return element(id, "focus") }
func ScrollIntoView(id string) error { return element(id, "scrollIntoView") }
func Blur(id string) error           { return element(id, "blur") }

// Keys lists the keys in the order the browser exposes them.
func (s Storage) Keys() ([]string, error) {
	raw, _, err := browser(s.name, "", "length")
	if err != nil {
		return nil, err
	}
	count, err := strconv.Atoi(raw)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, count)
	for i := 0; i < count; i++ {
		k, found, err := browser(s.name, "key", i)
		if err != nil {
			return nil, err
		}
		if found {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

// Event is a snapshot, safe to keep after the browser listener returns.
type Event struct {
	Type, TargetID, Key, Value      string
	X, Y                            float64
	Ctrl, Alt, Shift, Meta, Checked bool
}

// Listen observes a window or document event. Call the returned function to
// unsubscribe. Call this in OnReady or a user handler, never during prerender.
func Listen(name string, fn func(Event)) (func(), error) {
	if fn == nil || strings.TrimSpace(name) == "" {
		return nil, errors.New("web: event and listener required")
	}
	return listen(name, fn)
}

// Async operations return an immediate error when the API cannot be called.
// Once started, the browser reports the result through done. A nil completion
// function is allowed for operations that do not return data.
func WriteClipboard(text string, done func(error)) error {
	return task("clipboard", "writeText", done, text)
}
func ReadClipboard(done func(string, error)) error {
	if done == nil {
		return errors.New("web: clipboard result handler required")
	}
	return promise("clipboard", "readText", done)
}
func RequestFullscreen(id string, done func(error)) error {
	return task("element", "requestFullscreen", done, id)
}
func ExitFullscreen(done func(error)) error { return task("document", "exitFullscreen", done) }
func Fullscreen() bool                      { _, ok, _ := browser("document", "", "fullscreenElement"); return ok }
func Share(title, text, link string, done func(error)) error {
	return task("navigator", "share", done, map[string]any{"title": title, "text": text, "url": link})
}
func task(object, method string, done func(error), args ...any) error {
	return promise(object, method, func(_ string, err error) {
		if done != nil {
			done(err)
		}
	}, args...)
}

// Download asks the browser to save a copy of data under the suggested name.
func Download(name, mediaType string, data []byte) error {
	if name == "" || strings.ContainsAny(name, "/\\\x00") {
		return errors.New("web: expected a file name")
	}
	return download(name, mediaType, data)
}
