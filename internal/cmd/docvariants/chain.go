package main

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type setting struct {
	name     string
	args     []ast.Expr
	spread   bool
	comments []string
}

func setterName(call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	switch sel.Sel.Name {
	case "Layout", "Open", "Close", "Focus", "Blur", "Show", "Hide", "Selected":
		// A call that uses a widget's current state remains ordinary Go.
		// Selected with an argument is Chip's fluent setter.
		if sel.Sel.Name != "Selected" || len(call.Args) == 0 {
			return ""
		}
	case "Props", "Style", "If":
		// These attribute names change how a GOX tag's constructor runs.
		return ""
	}
	first, width := utf8.DecodeRuneInString(sel.Sel.Name)
	if !unicode.IsUpper(first) {
		return ""
	}
	return string(unicode.ToLower(first)) + sel.Sel.Name[width:]
}

// peelSettings separates a constructor from its fluent setters. Calls such
// as Layout can remain outside the resulting tag.
func (s snippet) peelSettings(call *ast.CallExpr) (*ast.CallExpr, []setting, bool) {
	constructor := call
	var settings []setting
	for {
		base, ok := receiverCall(constructor)
		if !ok {
			break
		}
		name := setterName(constructor)
		if name == "" {
			return nil, nil, false
		}
		comments, ok := s.setterComments(constructor, base)
		if !ok {
			return nil, nil, false
		}
		// A comment between calls usually describes the preceding call.
		// Temporarily keep it with the following call until reversal.
		settings = append(settings, setting{
			name: name, args: constructor.Args, spread: constructor.Ellipsis.IsValid(), comments: comments,
		})
		constructor = base
	}
	if s.commentsOutside(constructor, constructor.Args) {
		return nil, nil, false
	}
	slices.Reverse(settings)
	for i := 0; i+1 < len(settings); i++ {
		settings[i].comments = append(settings[i].comments, settings[i+1].comments...)
		settings[i+1].comments = nil
	}
	return constructor, settings, true
}

func commentWithin(pos, end token.Pos, n ast.Node) bool {
	return n != nil && pos >= n.Pos() && end <= n.End()
}

func (s snippet) commentsOutside(container ast.Node, expressions []ast.Expr) bool {
	for _, group := range s.file.Comments {
		for _, comment := range group.List {
			if !commentWithin(comment.Pos(), comment.End(), container) {
				continue
			}
			if !slices.ContainsFunc(expressions, func(expr ast.Expr) bool {
				return commentWithin(comment.Pos(), comment.End(), expr)
			}) {
				return true
			}
		}
	}
	return false
}

func (s snippet) setterComments(call, base *ast.CallExpr) ([]string, bool) {
	var comments []string
	for _, group := range s.file.Comments {
		for _, comment := range group.List {
			if !commentWithin(comment.Pos(), comment.End(), call) || commentWithin(comment.Pos(), comment.End(), base) {
				continue
			}
			if comment.End() <= call.Lparen {
				text := comment.Text
				if strings.HasPrefix(text, "//") {
					if strings.Contains(text, "*/") {
						return nil, false
					}
					text = "/* " + strings.TrimSpace(text[2:]) + " */"
				}
				comments = append(comments, text)
				continue
			}
			insideArg := slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
				return commentWithin(comment.Pos(), comment.End(), arg)
			})
			if !insideArg {
				return nil, false
			}
		}
	}
	return comments, true
}

func (s snippet) settingAttribute(st setting) string {
	args := s.argumentList(st.args, st.spread)
	for _, comment := range st.comments {
		if args != "" {
			args += " "
		}
		args += comment
	}
	return st.name + "={" + args + "}"
}
