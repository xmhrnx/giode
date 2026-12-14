package main

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Go signatures for the named GOX arguments used in docs. The CLI's
// constructors catalog defines the same argument names and order.
var namedSignatures = map[string]string{
	"Accessible":      "child:element fn",
	"AccessibleGroup": "node child:element",
	"Aside":           "width child:content style?",
	"Footer":          "height child:content style?",
	"Header":          "height child:content style?",
	"Main":            "child:content style?",
	"Memo":            "key view:build ...deps",
	"Navbar":          "width child:content style?",
	"NewRouter":       "...routes",
	"NoWindowDrag":    "child:element",
	"Section":         "view:content style?",
	"WindowDragArea":  "child:content",

	"Accordion":          "style?",
	"AppShell":           "config style?",
	"Avatar":             "text:name style?",
	"Badge":              "text:text style?",
	"Box":                "style! ...children",
	"Button":             "text:label style?",
	"ByPlatform":         "views",
	"CalendarView":       "",
	"Canvas":             "style! draw",
	"Chart":              "kind",
	"Chip":               "text:label style?",
	"Combobox":           "text:placeholder style?",
	"CommandPalette":     "...commands",
	"CopyButton":         "text style?",
	"DataGrid":           "source columns style?",
	"DateCalendar":       "style?",
	"Dialog":             "open view:content style?",
	"Divider":            "style?",
	"DocTabs":            "style?",
	"Draggable":          "payload content",
	"Drawer":             "open side width view:content style?",
	"DropListItem":       "index child:element",
	"DropTarget":         "content",
	"EmojiPicker":        "",
	"Grid":               "style! ...children",
	"H1":                 "text:text style?",
	"H2":                 "text:text style?",
	"H3":                 "text:text style?",
	"H4":                 "text:text style?",
	"H5":                 "text:text style?",
	"H6":                 "text:text style?",
	"Icon":               "text:name style?",
	"IconButton":         "child:icon style?",
	"IconIconVG":         "data style?",
	"IconImage":          "image style?",
	"IconSVG":            "text:pathData style?",
	"IconSVGCustom":      "pathData viewBox style?",
	"IconSVGEvenOdd":     "text:pathData style?",
	"IconSVGStroke":      "pathData width style?",
	"Image":              "image style?",
	"Input.AutoComplete": "placeholder options style?",
	"Input.Checkbox":     "text:label style?",
	"Input.Color":        "text:value style?",
	"Input.Date":         "style?",
	"Input.DateRange":    "style?",
	"Input.DateTime":     "",
	"Input.Number":       "value style?",
	"Input.Segmented":    "...options",
	"Input.Select":       "style! ...options",
	"Input.Slider":       "style?",
	"Input.Switch":       "text:label style?",
	"Input.Text":         "text:placeholder style?",
	"Input.Time":         "style?",
	"KeyboardInput":      "child:content",
	"LazyGrid":           "count minCellWidth item style?",
	"LazyList":           "count key item style?",
	"LicensesView":       "data style?",
	"Link":               "text:text url style?",
	"Markdown":           "text:source ...options",
	"Mentions":           "field",
	"Menu":               "style?",
	"MenuBar":            "",
	"MultiSelect":        "text:placeholder style?",
	"NewLandmark":        "text:name",
	"OnlyOn":             "platform view:build",
	"Pagination":         "total style?",
	"Pressable":          "content style?",
	"Progress":           "value style?",
	"Raw":                "fn",
	"Responsive":         "...breakpoints",
	"RichEditor":         "text:placeholder style?",
	"RichText":           "style! ...spans",
	"Row":                "style! ...children",
	"Scroll":             "view:content style?",
	"SelectionArea":      "key child:child",
	"Sheet":              "open view:content style?",
	"SkipLink":           "label target style?",
	"Span":               "text:text style?",
	"SpanElement":        "child:element text:text",
	"Sparkline":          "values style?",
	"Spinner":            "style?",
	"SplitPane":          "first second",
	"Stack":              "style! ...children",
	"Swipeable":          "view:content leading trailing",
	"Table":              "style! ...rows",
	"TableCell":          "style! child:content",
	"TableHeader":        "style! ...cells",
	"TableRow":           "style! ...cells",
	"Tabs":               "style! ...tabs",
	"Terminal":           "",
	"Text":               "text:text style?",
	"TitleBar":           "window title style?",
	"TitleBarFlex":       "child:element min",
	"Toaster":            "style?",
	"Tooltip":            "child:trigger content style?",
	"Transition":         "child:child kind duration easing",
	"TreeView":           "roots draw style?",
	"VirtualList":        "count itemHeight item style?",
	"Zoomable":           "view:content",
}

func constructorParameterNames(name string) map[string]bool {
	names := make(map[string]bool)
	for _, field := range strings.Fields(namedSignatures[name]) {
		if _, value, annotated := strings.Cut(field, ":"); annotated {
			field = value
		}
		field = strings.TrimPrefix(field, "...")
		names[strings.TrimRight(field, "!?")] = true
	}
	return names
}

func shortTag(name string) string {
	if member, ok := strings.CutPrefix(name, "Input."); ok {
		if member == "Text" {
			return "input"
		}
		name = member
	}
	first, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToLower(first)) + name[size:]
}

func (s snippet) namedConstructor(name string, args []ast.Expr, spread bool, indent string) ([]string, string, bool) {
	signature, known := namedSignatures[name]
	if !known {
		return nil, "", false
	}
	fields := strings.Fields(signature)
	var attrs []string
	var body string
	for _, field := range fields {
		switch field {
		case "style!", "style?":
			if len(args) == 0 {
				if field == "style?" {
					continue
				}
				return nil, "", false
			}
			if spread && len(args) == 1 {
				return nil, "", false
			}
			if field != "style!" || !s.isEmptyStyle(args[0]) {
				attrs = append(attrs, s.namedAttr("style", args[0]))
			}
			args = args[1:]
			continue
		}
		if tail, variadic := strings.CutPrefix(field, "..."); variadic {
			if len(args) == 0 {
				return attrs, body, true
			}
			return s.namedVariadic(name, tail, args, attrs, body, spread, indent)
		}
		if len(args) == 0 || spread && len(args) == 1 {
			return nil, "", false
		}
		kind, attr, annotated := strings.Cut(field, ":")
		if !annotated {
			var nodes []childTag
			switch {
			case name == "Input.AutoComplete" && field == "options":
				for _, option := range s.sliceValues(args[0], "", "string") {
					nodes = append(nodes, s.optionTag(option))
				}
			case name == "DataGrid" && field == "columns":
				for _, column := range s.sliceValues(args[0], "giode", "DataGridColumn") {
					tag, ok := s.recordTag(column, "DataGridColumn", "column", indent)
					if !ok {
						nodes = nil
						break
					}
					nodes = append(nodes, tag)
				}
			}
			if len(nodes) > 0 && body == "" {
				body = nestedMarkup(nodes, indent)
			} else {
				attrs = append(attrs, s.namedAttr(field, args[0]))
			}
		} else {
			switch kind {
			case "text":
				if label, ok := literalLabel(args[0]); ok && body == "" && !strings.Contains(signature, "child:") {
					// An empty label is supplied explicitly if the tag
					// would otherwise omit a required constructor slot.
					if label != "" {
						body = label
						break
					}
				}
				attrs = append(attrs, s.namedAttr(attr, args[0]))
			case "child":
				if body == "" {
					body = s.children(args[:1], indent, false)
				} else {
					attrs = append(attrs, s.namedAttr(attr, args[0]))
				}
			case "view":
				if view := s.returnedView(args[0]); body == "" && view != nil {
					body = s.children([]ast.Expr{view}, indent, false)
				} else {
					attrs = append(attrs, s.namedAttr(attr, args[0]))
				}
			}
		}
		args = args[1:]
	}
	return attrs, body, len(args) == 0 && !spread
}

func (s snippet) namedVariadic(name, field string, args []ast.Expr, attrs []string, body string, spread bool, indent string) ([]string, string, bool) {
	if body == "" && (field == "children" || field == "rows" || field == "cells") {
		return attrs, s.children(args, indent, spread), true
	}
	if spread && len(args) == 1 {
		return append(attrs, s.namedAttr(field, args[0])), body, true
	}
	if body != "" || spread {
		// Some Go calls combine already-rendered content with a
		// variadic argument. Keep those exact argument lists.
		return nil, "", false
	}
	switch field {
	case "tabs":
		nodes := make([]childTag, 0, len(args))
		for _, arg := range args {
			nodes = append(nodes, s.tabTag("Tab", arg, "\t"+indent, nil))
		}
		return attrs, nestedMarkup(nodes, indent), true
	case "breakpoints":
		nodes := make([]childTag, 0, len(args))
		for _, arg := range args {
			node, ok := s.breakpointTag(arg, "\t"+indent)
			if !ok {
				return nil, "", false
			}
			nodes = append(nodes, node)
		}
		return attrs, nestedMarkup(nodes, indent), true
	case "options":
		if name == "Input.Select" || name == "Input.Segmented" {
			nodes := make([]childTag, 0, len(args))
			for _, arg := range args {
				nodes = append(nodes, s.optionTag(arg))
			}
			return attrs, nestedMarkup(nodes, indent), true
		}
		return nil, "", false
	case "commands":
		nodes := make([]childTag, 0, len(args))
		for _, arg := range args {
			tag, ok := s.recordTag(arg, "PaletteCommand", "command", indent)
			if !ok {
				return nil, "", false
			}
			nodes = append(nodes, tag)
		}
		return attrs, nestedMarkup(nodes, indent), true
	case "spans":
		return attrs, s.children(args, indent, false), true
	default:
		return nil, "", false
	}
}

func (s snippet) optionTag(expr ast.Expr) childTag {
	if label, ok := literalLabel(expr); ok && label != "" {
		return childTag{name: "option", body: label}
	}
	return childTag{name: "option", attrs: []string{s.namedAttr("value", expr)}}
}

func (s snippet) sliceValues(expr ast.Expr, module, name string) []ast.Expr {
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	arr, ok := lit.Type.(*ast.ArrayType)
	if !ok || arr.Len != nil || s.commentsOutside(lit, lit.Elts) {
		return nil
	}
	elt := selectorName(arr.Elt)
	if module == "" && elt != name {
		return nil
	}
	if module != "" {
		alias, member, qualified := strings.Cut(elt, ".")
		if !qualified || !s.aliases[alias] || member != name {
			return nil
		}
	}
	values := make([]ast.Expr, 0, len(lit.Elts))
	for _, value := range lit.Elts {
		if _, ok := value.(*ast.KeyValueExpr); ok {
			return nil
		}
		values = append(values, value)
	}
	return values
}

func (s snippet) breakpointTag(expr ast.Expr, indent string) (childTag, bool) {
	return s.recordTag(expr, "Breakpoint", "breakpoint", indent)
}

func (s snippet) recordTag(expr ast.Expr, wantType, tag, indent string) (childTag, bool) {
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return childTag{}, false
	}
	if lit.Type != nil {
		alias, name, ok := strings.Cut(selectorName(lit.Type), ".")
		if !ok || !s.aliases[alias] || name != wantType {
			return childTag{}, false
		}
	}
	node := childTag{name: tag}
	values := make([]ast.Expr, 0, len(lit.Elts))
	for _, value := range lit.Elts {
		pair, ok := value.(*ast.KeyValueExpr)
		if !ok {
			return childTag{}, false
		}
		field := selectorName(pair.Key)
		if field == "" {
			return childTag{}, false
		}
		values = append(values, pair.Value)
		if field == "View" && tag == "breakpoint" {
			if view := s.returnedView(pair.Value); view != nil {
				node.body = s.children([]ast.Expr{view}, indent, false)
				continue
			}
		}
		attr := shortTag(field)
		if field == "ID" {
			attr = "id"
		}
		node.attrs = append(node.attrs, s.namedAttr(attr, pair.Value))
	}
	return node, !s.commentsOutside(lit, values)
}

func quotedString(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return strconv.Quote(value), true
}
