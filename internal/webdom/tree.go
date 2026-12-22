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

// DragStart separates writing to the browser's short-lived DataTransfer
// from the application's ordinary queued start callback.
type DragStart struct {
	Export func() (string, []string)
	Start  func()
}

// Drop receives a list index and, for external files, page-local paths.
// The return value indicates whether the target consumed the drop.
type Drop func(index string, paths []string) bool

type Provider interface{ WebNode() Node }

type Document struct {
	Title       string
	Head        string
	Body        string
	Interactive bool
	drawings    []Native
	Actions     map[string]map[string]any
}

type writer struct {
	head     strings.Builder
	metadata bool
	strings.Builder
	actions     map[string]map[string]any
	scope       string
	ids         map[*ID]string
	interactive bool
	drawings    []Native
	observed    map[any]bool
	reactive    bool
	counts      map[string]int
}

var name = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9_.:-]*$")
var empty = strings.Fields("area base br col embed hr img input link meta param source track wbr")
var events = strings.Fields("onclick oninput onpinch onlongpress onselect onchange onsubmit onblur onfocus onkeydown onkeyup ondblclick oncontextmenu onscroll ontoggle onload onerror ondragstart ondrop ondragend onresize onpointerdown onpointerup onpointermove onanimationend")

func Render(title string, view any) (Document, error) {
	return render(title, view, nil)
}

func render(title string, view any, observed map[any]bool) (Document, error) {
	w := writer{observed: observed, ids: make(map[*ID]string), counts: map[string]int{"": 0}, actions: make(map[string]map[string]any)}
	if err := w.child(view); err != nil {
		return Document{}, err
	}
	return Document{Title: title, Head: w.head.String(), Body: w.String(), Interactive: w.interactive, Actions: w.actions, drawings: w.drawings}, nil
}

func (w *writer) child(value any) error {
	switch v := value.(type) {
	case nil:
		return nil
	case HTML:
		if w.metadata {
			return fmt.Errorf("web.head requires structured metadata")
		}
		w.WriteString(string(v))
	case Provider:
		if reflect.ValueOf(v).Kind() == reflect.Pointer {
			if reflect.ValueOf(v).IsNil() {
				return nil
			}
			if !w.reactive && w.observed[v] {
				w.reactive = true
				defer func() { w.reactive = false }()
			}
		}
		return w.node(v.WebNode())
	case Node:
		return w.node(v)
	case Native:
		if w.observed == nil {
			return fmt.Errorf("no HTML representation for %T; custom Gio layouts require a running app", v)
		}
		// Only a custom Layout needs Gio drawing. Its parent, siblings
		// and the rest of the application remain ordinary HTML.
		i := len(w.drawings)
		w.drawings = append(w.drawings, v)
		return w.node(El("canvas", Attrs{"data-g-raw": i}))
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
		if w.metadata {
			return fmt.Errorf("web.head only accepts meta and link elements")
		}
		w.WriteString(html.EscapeString(fmt.Sprint(v)))
	}
	return nil
}

func (w *writer) node(n Node) error {
	tag := strings.ToLower(n.Tag)
	// Collect metadata separately so a live DOM patch only sees the body.
	if tag == "head" && !w.metadata {
		if len(n.Attrs) != 0 {
			return fmt.Errorf("web.head does not take attributes")
		}
		h := writer{metadata: true, ids: w.ids}
		for _, child := range n.Children {
			if err := h.child(child); err != nil {
				return err
			}
		}
		w.head.WriteString(h.String())
		return nil
	}
	if w.metadata {
		if tag != "link" && tag != "meta" {
			return fmt.Errorf("web.head only accepts meta and link elements")
		}
		for attr := range n.Attrs {
			key := strings.ToLower(attr)
			if strings.HasPrefix(key, "on") || key == "http-equiv" || key == "charset" || key == "data-island" {
				return fmt.Errorf("unsupported head attribute %q", attr)
			}
		}
	} else if !name.MatchString(tag) || slices.Contains([]string{"script", "style", "base", "object", "embed", "meta", "link"}, tag) {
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
	var live []string
	for _, attr := range slices.Sorted(maps.Keys(n.Attrs)) {
		key := strings.ToLower(attr)
		v := n.Attrs[attr]
		if v == nil {
			continue
		}
		if strings.HasPrefix(key, "on") {
			passive, bound := v.(binding)
			if bound {
				v = passive.handler
			}
			if !slices.Contains(events, key) {
				return fmt.Errorf("unsupported event %q", attr)
			}
			switch v.(type) {
			case DragStart:
			case func(), func(string), func(bool), Drop:
				if reflect.ValueOf(v).IsNil() {
					continue
				}
			default:
				return fmt.Errorf("%s requires a Go callback", attr)
			}
			if !bound || w.reactive {
				w.interactive = true
				live = append(live, key[2:])
			}
			if handlers == nil {
				handlers = make(map[string]any)
			}
			handlers[key[2:]] = v
			continue
		}
		if doc, ok := v.(sandboxDoc); ok && tag == "iframe" && key == "src" && n.Attrs["sandbox"] == "" {
			w.WriteString(` srcdoc="` + html.EscapeString(string(doc)) + `"`)
			continue
		}
		if !name.MatchString(key) || key == "srcdoc" || strings.HasPrefix(key, "data-giode-") {
			return fmt.Errorf("invalid HTML attribute %q", attr)
		}
		if id, ok := v.(*ID); ok {
			if w.ids[id] == "" {
				w.ids[id] = fmt.Sprintf("giode-%d", len(w.ids)+1)
			}
			v = w.ids[id]
			if key == "href" {
				v = "#" + w.ids[id]
			}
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
			if _, ok := v.(pngURL); ok && key == "src" {
				break
			}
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
		if len(live) > 0 {
			w.WriteString(` data-giode-live="` + strings.Join(live, " ") + `"`)
		}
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
