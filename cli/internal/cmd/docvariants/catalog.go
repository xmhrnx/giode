package main

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xmhrnx/giode/v2/cli/internal/gox"
)

// Use the compiler's catalog so a new component also works in website examples.
var namedSignatures = func() map[string]string {
	signatures := make(map[string]string)
	for _, c := range gox.Constructors {
		if strings.HasPrefix(c.Name, "native.") || c.Name == "WebView" || c.Name == "Form" {
			continue // These tags live outside the root package.
		}
		signatures[c.Name] = c.Signature
		if member, ok := strings.CutPrefix(c.Name, "Input."); ok {
			switch member {
			case "Text":
				signatures["TextInput"] = c.Signature
			case "AutoComplete":
				signatures["Autocomplete"] = c.Signature
			case "Select", "Checkbox", "Switch", "Slider":
				signatures[member] = c.Signature
			}
		}
	}
	return signatures
}()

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
			case "PressState", "DropState", "DragState":
				attrs = append(attrs, s.namedAttr(attr, args[0]))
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
		if name == "Input.Select" || name == "Input.Segmented" || name == "Select" || name == "NativeSelect" || name == "SegmentedControl" {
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
