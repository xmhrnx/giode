package main

import (
	"go/ast"
	"strings"
)

type childTag struct {
	name     string
	attrs    []string
	body     string
	comments []string
}

var menuChildren = map[string]string{
	"item": "label onClick", "iconItem": "icon label onClick",
	"checkItem": "label checked onClick", "radioItem": "label selected onClick",
	"disabledItem": "label", "separator": "", "subMenu": "label menu",
	"iconSubMenu": "icon label menu",
}

func (s snippet) childSetting(parent string, st setting, indent string) (childTag, bool) {
	if parent == "TitleBar" && (st.name == "leading" || st.name == "trailing") {
		return childTag{name: st.name, body: s.children(st.args, indent, st.spread), comments: st.comments}, true
	}
	if st.spread {
		return childTag{}, false
	}
	switch {
	case parent == "Accordion" && st.name == "item" && len(st.args) == 2:
		tag := childTag{name: "item", attrs: []string{s.namedAttr("title", st.args[0])}, comments: st.comments}
		if view := s.returnedView(st.args[1]); view != nil {
			tag.body = s.children([]ast.Expr{view}, indent, false)
		} else {
			tag.attrs = append(tag.attrs, s.namedAttr("content", st.args[1]))
		}
		return tag, true
	case parent == "Tabs" && st.name == "add" && len(st.args) == 1:
		return s.tabTag("Tab", st.args[0], indent, st.comments), true
	case parent == "DocTabs" && st.name == "add" && len(st.args) == 1:
		return s.tabTag("DocTab", st.args[0], indent, st.comments), true
	case parent == "Menu":
		fields, ok := menuChildren[st.name]
		if !ok {
			return childTag{}, false
		}
		names := strings.Fields(fields)
		if len(st.args) != len(names) {
			return childTag{}, false
		}
		tag := childTag{name: st.name, comments: st.comments}
		for i, name := range names {
			tag.attrs = append(tag.attrs, s.namedAttr(name, st.args[i]))
		}
		return tag, true
	}
	return childTag{}, false
}

func (s snippet) returnedView(expr ast.Expr) ast.Expr {
	fn, ok := expr.(*ast.FuncLit)
	if !ok || len(fn.Body.List) != 1 || fn.Type.Params.NumFields() != 0 {
		return nil
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	view := ret.Results[0]
	for _, comment := range s.file.Comments {
		if commentWithin(comment.Pos(), comment.End(), fn) && !commentWithin(comment.Pos(), comment.End(), view) {
			return nil
		}
	}
	return view
}

func (s snippet) tabTag(kind string, expr ast.Expr, indent string, comments []string) childTag {
	positional := childTag{name: "tab", attrs: []string{s.namedAttr("props", expr)}, comments: comments}
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return positional
	}
	alias, name, ok := strings.Cut(selectorName(lit.Type), ".")
	if !ok || !s.aliases[alias] || name != kind {
		return positional
	}

	tab := childTag{name: "tab", comments: comments}
	fields := []string{"Label", "View"}
	if kind == "DocTab" {
		fields = []string{"ID", "Title", "Tooltip", "Modified", "Icon", "Pinned"}
	}
	index := 0
	seen := make(map[string]bool)
	values := make([]ast.Expr, 0, len(lit.Elts))
	for _, value := range lit.Elts {
		pair, ok := value.(*ast.KeyValueExpr)
		if !ok {
			return positional
		}
		key := selectorName(pair.Key)
		// The compiler emits fields in signature order. Positional or
		// reordered expressions should retain their exact Go evaluation.
		for index < len(fields) && fields[index] != key {
			index++
		}
		if index == len(fields) {
			return positional
		}
		index++
		seen[key] = true
		values = append(values, pair.Value)
		if key == "View" {
			if view := s.returnedView(pair.Value); view != nil {
				tab.body = s.children([]ast.Expr{view}, indent, false)
				continue
			}
		}
		attr := strings.ToLower(key)
		tab.attrs = append(tab.attrs, s.namedAttr(attr, pair.Value))
	}
	if !seen[fields[0]] || !seen[fields[1]] || s.commentsOutside(lit, values) {
		return positional
	}
	return tab
}

// Child tags run before ordinary attributes. With a different chain
// order, keep its methods in attributes so the original order survives.
func (s snippet) splitChildren(parent string, settings []setting, indent string) ([]setting, []childTag, bool) {
	var attrs []setting
	var nodes []childTag
	for _, st := range settings {
		if parent == "Menu" && st.name == "shortcut" && len(nodes) > 0 && len(st.args) == 1 && !st.spread {
			last := &nodes[len(nodes)-1]
			if last.name == "separator" {
				return nil, nil, false
			}
			for _, attr := range last.attrs {
				if strings.HasPrefix(attr, "shortcut=") {
					return nil, nil, false
				}
			}
			last.attrs = append(last.attrs, s.namedAttr("shortcut", st.args[0]))
			last.comments = append(last.comments, st.comments...)
			continue
		}
		if child, ok := s.childSetting(parent, st, "\t"+indent); ok {
			if len(attrs) > 0 {
				return settings, nil, true
			}
			nodes = append(nodes, child)
			continue
		}
		attrs = append(attrs, st)
	}
	return attrs, nodes, true
}

func (s snippet) namedAttr(name string, expr ast.Expr) string {
	if name == "style" {
		if lit, ok := expr.(*ast.CompositeLit); ok {
			alias, member, _ := strings.Cut(selectorName(lit.Type), ".")
			if s.aliases[alias] && member == "Styles" {
				start, end := s.bounds(lit)
				return "style={" + s.apply(start+int(lit.Lbrace-lit.Pos()), end, s.rewrite(lit)) + "}"
			}
		}
	}
	if name != "props" {
		if literal, ok := quotedString(expr); ok {
			return name + "=" + literal
		}
	}
	return name + "={" + s.expr(expr) + "}"
}

func nestedMarkup(nodes []childTag, indent string) string {
	if len(nodes) == 0 {
		return ""
	}
	var out strings.Builder
	childIndent := "\t" + indent
	for _, child := range nodes {
		out.WriteByte('\n')
		out.WriteString(childIndent)
		out.WriteString(renderTag(child.name, child.attrs, child.body, childIndent))
		for _, comment := range child.comments {
			out.WriteByte('\n')
			out.WriteString(childIndent)
			out.WriteString("{" + comment + "}")
		}
	}
	out.WriteByte('\n')
	out.WriteString(indent)
	return out.String()
}

func renderTag(tag string, attrs []string, body, indent string) string {
	var out strings.Builder
	out.WriteByte('<')
	out.WriteString(tag)
	line := strings.Join(attrs, " ")
	multiline := len(attrs) > 1 && (strings.ContainsRune(line, '\n') || len(indent)+len(tag)+len(line) > 96)
	for _, attr := range attrs {
		if multiline {
			out.WriteString("\n\t" + indent)
		} else {
			out.WriteByte(' ')
		}
		out.WriteString(attr)
	}
	if multiline {
		out.WriteByte('\n')
		out.WriteString(indent)
	}
	if body == "" {
		if !multiline {
			out.WriteByte(' ')
		}
		out.WriteString("/>")
	} else {
		out.WriteByte('>')
		out.WriteString(body)
		out.WriteString("</")
		out.WriteString(tag)
		out.WriteByte('>')
	}
	return out.String()
}
