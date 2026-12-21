// Package webdom holds the HTML representation shared by built-in and web elements.
package webdom

import (
	"fmt"
	"html"
	"maps"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"gioui.org/layout"
)

// HTML is trusted markup, for example the output of a Markdown renderer.
type HTML string

type Node struct {
	Tag      string
	Attrs    map[string]any
	Children []any
}

// A web element can be returned anywhere a Giode element is accepted.
func (n Node) Layout(layout.Context) layout.Dimensions { return layout.Dimensions{} }

var Startup []func()

type Provider interface{ WebNode() Node }

type Document struct {
	Title       string
	Body        string
	Interactive bool
	Startup     bool
	Actions     map[string]map[string]any `json:"-"`
}

type writer struct {
	strings.Builder
	actions map[string]map[string]any
	scope   string
	counts  map[string]int
}

var name = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9_.:-]*$")
var empty = strings.Fields("area base br col embed hr img input link meta param source track wbr")
var events = strings.Fields("onclick oninput onchange onsubmit onblur onfocus onkeydown")

func Render(title string, view any) (Document, error) {
	w := writer{counts: map[string]int{"": 0}, actions: make(map[string]map[string]any)}
	if err := w.child(view); err != nil {
		return Document{}, err
	}
	return Document{Title: title, Body: w.String(), Interactive: len(w.actions) > 0, Actions: w.actions}, nil
}

func (w *writer) child(value any) error {
	switch v := value.(type) {
	case nil:
		return nil
	case HTML:
		w.WriteString(string(v))
	case Provider:
		return w.node(v.WebNode())
	case Node:
		return w.node(v)
	case interface {
		Layout(layout.Context) layout.Dimensions
	}:
		return fmt.Errorf("no HTML representation for %T; use a web-specific component or the canvas renderer", v)
	default:
		r := reflect.ValueOf(value)
		if r.Kind() == reflect.Slice || r.Kind() == reflect.Array {
			for i := 0; i < r.Len(); i++ {
				if err := w.child(r.Index(i).Interface()); err != nil {
					return err
				}
			}
			return nil
		}
		w.WriteString(html.EscapeString(fmt.Sprint(v)))
	}
	return nil
}

func (w *writer) node(n Node) error {
	tag := strings.ToLower(n.Tag)
	if !name.MatchString(tag) || slices.Contains([]string{"script", "style", "base", "object", "embed", "meta", "link"}, tag) {
		return fmt.Errorf("invalid HTML element %q", tag)
	}
	if _, island := n.Attrs["data-island"]; island {
		id, ok := n.Attrs["id"].(string)
		if !ok || !name.MatchString(id) {
			return fmt.Errorf("island needs a stable id starting with a letter")
		}
		if _, exists := w.counts[id]; exists {
			return fmt.Errorf("duplicate island %q", id)
		}
		previous := w.scope
		defer func() { w.scope = previous }()
		w.scope = id
		w.counts[id] = 0
	}
	w.WriteString("<" + tag)
	var handlers map[string]any
	for _, attr := range slices.Sorted(maps.Keys(n.Attrs)) {
		key := strings.ToLower(attr)
		v := n.Attrs[attr]
		if v == nil {
			continue
		}
		if strings.HasPrefix(key, "on") {
			if !slices.Contains(events, key) {
				return fmt.Errorf("unsupported event %q", attr)
			}
			switch v.(type) {
			case func(), func(string), func(bool):
				if reflect.ValueOf(v).IsNil() {
					continue
				}
			default:
				return fmt.Errorf("%s requires a Go callback", attr)
			}
			if handlers == nil {
				handlers = make(map[string]any)
			}
			handlers[key[2:]] = v
			continue
		}
		if !name.MatchString(key) || key == "srcdoc" || strings.HasPrefix(key, "data-giode-") {
			return fmt.Errorf("invalid HTML attribute %q", attr)
		}
		if b, ok := v.(bool); ok && !strings.HasPrefix(key, "aria-") && !strings.HasPrefix(key, "data-") {
			if b {
				w.WriteString(" " + key)
			}
			continue
		}
		s := fmt.Sprint(v)
		switch key {
		case "style":
			s = htmlStyle(v)
			if s == "" {
				continue
			}
		case "href", "src", "action", "formaction", "poster", "xlink:href":
			u, err := url.Parse(strings.TrimSpace(s))
			if err != nil || !slices.Contains([]string{"", "http", "https", "mailto", "tel"}, u.Scheme) {
				return fmt.Errorf("unsafe %s URL", key)
			}
		}
		w.WriteString(" " + key + "=\"" + html.EscapeString(s) + "\"")
	}
	if handlers != nil {
		id := fmt.Sprintf("%s/%d", w.scope, w.counts[w.scope])
		w.counts[w.scope]++
		w.actions[id] = handlers
		w.WriteString(` data-giode-action="` + id + `" data-giode-events="` + strings.Join(slices.Sorted(maps.Keys(handlers)), " ") + `"`)
	}
	w.WriteString(">")
	if slices.Contains(empty, tag) {
		if len(n.Children) != 0 {
			return fmt.Errorf("<%s> cannot have children", tag)
		}
		return nil
	}
	for _, child := range n.Children {
		if err := w.child(child); err != nil {
			return err
		}
	}
	w.WriteString("</" + tag + ">")
	return nil
}
