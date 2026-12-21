package webdom

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

type Attrs = map[string]any

func El(tag string, attrs Attrs, children ...any) Node { return Node{tag, attrs, children} }
func Styled(tag string, st styles.Styles, children ...any) Node {
	return El(tag, Attrs{"style": CSS(st, false)}, children...)
}

func Button(label any, click func()) Node {
	return El("button", Attrs{"type": "button", "onclick": click}, label)
}

func (n Node) With(key string, value any) Node {
	if n.Attrs == nil {
		n.Attrs = Attrs{}
	}
	n.Attrs[key] = value
	return n
}

func (n Node) Add(children ...any) Node { n.Children = append(n.Children, children...); return n }

// Bind keeps the Go value in sync when another control needs Go, without
// requiring a runtime just to edit an otherwise native browser control.
type binding struct{ handler any }

func Bind(handler any, required bool) any {
	if required {
		return handler
	}
	return binding{handler}
}

// IDs are assigned per render, so linked controls have the same names at
// build time and when the browser runs the view again.
type ID struct{ unique byte }

func NewID() *ID { return new(ID) }

type Native interface {
	Layout(layout.Context) layout.Dimensions
}
type alternate struct {
	Native
	render func() Node
}

func (a alternate) WebNode() Node                          { return a.render() }
func Alternative(native Native, render func() Node) Native { return alternate{native, render} }

func encodeImage(img image.Image) pngURL {
	if img == nil {
		return ""
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return ""
	}
	return pngURL("data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes()))
}

func Image(img image.Image, alt string, st styles.Styles) Node {
	src := encodeImage(img)
	if src == "" {
		return Styled("span", st, alt)
	}
	return Styled("img", st).With("alt", alt).With("src", src)
}

type pngURL string

func Dialog(open *bool, title string, st styles.Styles, body func() Node) Node {
	if open == nil || !*open {
		return El("div", Attrs{"hidden": true})
	}
	return Styled("dialog", st, Button("×", nil).With("aria-label", "Close").With("data-g-close", true).With("onclick", Bind(func() { *open = false }, false)), body()).With("open", true).With("aria-label", title)
}

func HTMLDocument(body string) any {
	return sandboxDoc(body)
}

type sandboxDoc string

func Suggestions(input Node, options []string) Node {
	if len(options) == 0 {
		return input
	}
	id := NewID()
	list := El("datalist", Attrs{"id": id})
	for _, opt := range options {
		list = list.Add(El("option", Attrs{"value": opt}))
	}
	return El("span", nil, input.With("list", id), list)
}

func Choices(st styles.Styles, labels []any, selected int, required bool, change func(int)) Node {
	group := NewID()
	n := Styled("div", st).With("role", "radiogroup").With("class", "g-group g-choices")
	for i, label := range labels {
		field := El("input", Attrs{"type": "radio", "name": group, "checked": selected == i, "onchange": Bind(func() { change(i) }, required)})
		n = n.Add(El("label", nil, field, label))
	}
	return n
}

func Panels(st styles.Styles, labels, panels []any, selected int, required bool, change func(int)) Node {
	nav := El("div", Attrs{"class": "g-group"})
	body := El("div", nil)
	for i, label := range labels {
		id := NewID()
		btn := Button(label, nil).With("data-g-tab", i).With("aria-controls", id).With("aria-pressed", i == selected).With("onclick", Bind(func() { change(i) }, required))
		nav = nav.Add(btn)
		body = body.Add(El("section", Attrs{"id": id, "hidden": i != selected}, panels[i]))
	}
	return Styled("div", st, nav, body).With("data-g-tabs", true)
}

// Page bounds prerender work for very large virtual data sources. Smaller
// lists rely on content-visibility to skip layout outside the viewport.
func Page(start *int, count int) (int, int, any) {
	const size = 200
	if count <= size {
		return 0, count, nil
	}
	first := min(*start, ((count-1)/size)*size)
	last := min(count, first+size)
	nav := El("nav", Attrs{"class": "g-group", "aria-label": "Rows"},
		Button("Previous", func() { *start = max(0, first-size) }).With("disabled", first == 0),
		fmt.Sprintf("%d–%d of %d", first+1, last, count),
		Button("Next", func() { *start = last }).With("disabled", last == count))
	return first, last, nav
}
