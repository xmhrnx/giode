// Package web provides HTML elements, browser APIs and interactive Go islands.
package web

import "github.com/xmhrnx/giode/v2/internal/webdom"

// Element is an HTML element that also satisfies giode.Element.
type Element = webdom.Node

// TrustedHTML bypasses escaping. Only use it with trusted, sanitized markup.
type TrustedHTML = webdom.HTML

// Tag creates an HTML element. Strings and attribute values are escaped.
// GOX writes Tag("a", ...) as <web.a href="/">Home</web.a>.
func Tag(name string, attrs map[string]any, children ...any) Element {
	return Element{Tag: name, Attrs: attrs, Children: children}
}

// Head adds static meta and link elements to the generated document.
// Return it alongside the view's body elements. In GOX use <web.head>.
func Head(elements ...Element) Element { return Tag("head", nil, elements) }

// Island marks an independently updated region. IDs must be unique and stable.
func Island(id string, children ...any) Element {
	return Tag("div", map[string]any{"id": id, "data-island": true}, children...)
}

// Run renders a web-only entry point. Shared apps can use App.Run directly.
func Run[E any](title string, view func() E) error {
	return webdom.Run(title, func() any { return view() })
}

// Render returns escaped HTML for static rendering on a server or at build time.
func Render(root any) (string, error) {
	doc, err := webdom.Render("", root)
	if err != nil {
		return "", err
	}
	return doc.Body, nil
}

// OnReady registers browser-only startup work before Run. The HTML build
// loads the Go runtime immediately for pages that request this hook.
func OnReady(fn func()) { webdom.Startup = append(webdom.Startup, fn) }

// Invalidate requests a DOM update after asynchronous work.
func Invalidate() { webdom.Invalidate() }

// PrerenderData decodes the JSON data supplied by the project's optional
// prerender module into dst. It returns ErrUnavailable in the browser, on
// native targets and when the build supplied no data.
func PrerenderData(dst any) error { return prerenderData(dst) }
