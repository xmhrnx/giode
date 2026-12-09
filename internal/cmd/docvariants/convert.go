package main

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Only change calls to known UI constructors. Go remains useful in a GOX
// sample for app setup, state, platform APIs, and custom functions.
var constructors = map[string]bool{
	"Accordion": true, "Avatar": true, "Badge": true, "ByPlatform": true,
	"CalendarView": true, "Chart": true, "Chip": true, "CopyButton": true,
	"DataGrid": true, "Dialog": true, "DocTabs": true, "Drawer": true,
	"Draggable": true, "DropListItem": true, "DropTarget": true,
	"H1": true, "H2": true, "H3": true, "H4": true, "H5": true, "H6": true,
	"IconButton": true, "Markdown": true, "Menu": true, "MenuBar": true,
	"NewLandmark": true, "OnlyOn": true, "Pagination": true, "Pressable": true,
	"Progress": true, "Raw": true, "Responsive": true, "RichText": true,
	"Scroll": true, "SelectionArea": true, "Sheet": true, "SkipLink": true,
	"Sparkline": true, "Spinner": true, "Swipeable": true, "Table": true,
	"TableCell": true, "TableHeader": true, "TableRow": true, "Tabs": true,
	"Tooltip": true, "TreeView": true, "Zoomable": true,
	"IconSVG": true, "IconSVGCustom": true, "IconSVGStroke": true, "IconSVGEvenOdd": true,
	"IconIconVG": true, "IconImage": true,
}

const giodeModule = "github.com/xmhrnx/giode/v2"

type snippet struct {
	source  string
	file    *ast.File
	offsets *token.File
	prefix  int
	aliases map[string]bool
}

type edit struct {
	start, end int
	text       string
}

func toGOX(src string) string {
	if code, ok := rewriteSnippet(src); ok {
		return code
	}
	// A fence can show several bits from different files, such as a type
	// declaration followed by a call inside the reader's view function.
	// Convert each complete group while keeping its original separators.
	var out strings.Builder
	start := 0
	for _, end := range separateGroups(src) {
		if code, ok := rewriteSnippet(src[start:end]); ok {
			out.WriteString(code)
		} else {
			out.WriteString(src[start:end])
		}
		start = end
	}
	return out.String()
}

func rewriteSnippet(src string) (string, bool) {
	parseSource := maskEllipses(src)
	// Markdown contains whole files, stand-alone declarations and partial
	// function bodies. These wrappers give each shape Go's normal grammar.
	const pkg = "package sample\n"
	fset := token.NewFileSet()
	imports, _ := parser.ParseFile(fset, "sample.go", pkg+parseSource, parser.ImportsOnly|parser.ParseComments)
	body := parseSource
	if imports != nil && len(imports.Imports) > 0 {
		lastImport := imports.Imports[len(imports.Imports)-1]
		stop := fset.PositionFor(lastImport.End(), false).Offset - len(pkg)
		// Leave imports where they appear in the snippet, masking them
		// only in the synthetic function where imports aren't allowed.
		masked := []byte(body)
		for i := range masked[:stop] {
			if masked[i] != '\n' {
				masked[i] = ' '
			}
		}
		body = string(masked)
	}
	attempts := []struct{ prefix, body, suffix string }{
		{"", parseSource, ""},
		{pkg, parseSource, ""},
		{pkg + "func _() {\n", body, "\n}"},
	}
	for _, attempt := range attempts {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "sample.go", attempt.prefix+attempt.body+attempt.suffix, parser.ParseComments)
		if err != nil {
			continue
		}
		s := snippet{
			source: src, file: file, offsets: fset.File(file.Pos()), prefix: len(attempt.prefix),
			aliases: map[string]bool{"giode": true},
		}
		aliases := file.Imports
		if len(aliases) == 0 && imports != nil {
			aliases = imports.Imports
		}
		s.addAliases(aliases)
		changes := s.rewrite(file)
		if len(changes) == 0 {
			return src, true
		}
		out := s.apply(0, len(src), changes)
		return s.removeUnusedImports(out, changes), true
	}
	return src, false
}

// separateGroups reports blank lines after a complete top-level statement.
// Scanning tokens keeps blank lines inside literals and closures intact.
func separateGroups(src string) []int {
	ends := make([]int, 0)
	file := token.NewFileSet().AddFile("sample.go", -1, len(src))
	var scan scanner.Scanner
	scan.Init(file, []byte(src), nil, scanner.ScanComments)
	depth, commentEnd := 0, 0
	for {
		pos, tok, lit := scan.Scan()
		at := file.Offset(pos)
		switch tok {
		case token.EOF:
			return append(ends, len(src))
		case token.LBRACE, token.LBRACK, token.LPAREN:
			depth++
		case token.RBRACE, token.RBRACK, token.RPAREN:
			depth--
		case token.COMMENT:
			if strings.HasPrefix(lit, "/*") {
				commentEnd = at + 4 + strings.Index(src[at+2:], "*/")
			}
		case token.SEMICOLON:
			if depth != 0 || at < commentEnd || lit != "\n" || at == len(src) {
				continue
			}
			rest := strings.TrimLeft(src[at+1:], " \t\r")
			if strings.HasPrefix(rest, "\n") {
				// Leave the blank separator before the next group.
				ends = append(ends, at+1)
			}
		}
	}
}

func (s snippet) addAliases(imports []*ast.ImportSpec) {
	for _, i := range imports {
		path, _ := strconv.Unquote(i.Path.Value)
		alias := "giode"
		if path != giodeModule {
			alias = path[strings.LastIndexByte(path, '/')+1:]
		}
		if i.Name != nil {
			alias = i.Name.Name
		}
		if alias == "." || alias == "_" {
			continue
		}
		s.aliases[alias] = path == giodeModule
	}
}

// maskEllipses replaces prose placeholders with an identifier of the same
// length for parsing. Rewrites still use the original source spans.
func maskEllipses(src string) string {
	if !strings.Contains(src, "...") {
		return src
	}
	masked := []byte(src)
	file := token.NewFileSet().AddFile("sample.go", -1, len(src))
	var scan scanner.Scanner
	scan.Init(file, []byte(src), nil, 0)
	prev := token.ILLEGAL
	for {
		pos, tok, _ := scan.Scan()
		if tok == token.EOF {
			return string(masked)
		}
		if tok == token.ELLIPSIS {
			switch prev {
			case token.ILLEGAL, token.LBRACE, token.LPAREN, token.COMMA, token.SEMICOLON:
				at := file.Offset(pos)
				copy(masked[at:at+3], "___")
			}
		}
		prev = tok
	}
}

func (s snippet) bounds(n ast.Node) (start, end int) {
	return s.offsets.Offset(n.Pos()) - s.prefix, s.offsets.Offset(n.End()) - s.prefix
}

func (s snippet) rewrite(n ast.Node) []edit {
	var edits []edit
	ast.Inspect(n, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		start, end := s.bounds(call)
		if start < 0 || end > len(s.source) {
			return true
		}
		code, ok := s.element(call, s.anchor(start))
		if !ok {
			return true
		}
		edits = append(edits, edit{start: start, end: end, text: code})
		return false
	})
	return edits
}

func (s snippet) apply(start, end int, edits []edit) string {
	var out strings.Builder
	for _, e := range edits {
		out.WriteString(s.source[start:e.start])
		out.WriteString(e.text)
		start = e.end
	}
	out.WriteString(s.source[start:end])
	return out.String()
}

func (s snippet) expr(expr ast.Expr) string {
	start, end := s.bounds(expr)
	return s.apply(start, end, s.rewrite(expr))
}

// anchor is the opening tag's column. Keep tabs in leading indentation so
// adding a level of indentation has the same effect at different tab sizes.
func (s snippet) anchor(start int) string {
	line := s.source[strings.LastIndexByte(s.source[:start], '\n')+1 : start]
	return strings.Map(func(r rune) rune {
		if r == '\t' {
			return r
		}
		return ' '
	}, line)
}

// Rewriting preserves comments inside argument expressions. A comment
// between arguments or beside a selector has no unambiguous destination.
func (s snippet) detachedComment(call *ast.CallExpr) bool {
	for _, comment := range s.file.Comments {
		if comment.Pos() < call.Pos() || comment.Pos() >= call.End() {
			continue
		}
		if comment.End() <= call.Fun.End() {
			base, ok := receiverCall(call)
			if ok && comment.End() <= base.End() && !s.detachedComment(base) {
				continue
			}
			return true
		}
		insideArg := false
		for _, arg := range call.Args {
			if comment.Pos() >= arg.Pos() && comment.End() <= arg.End() {
				insideArg = true
				break
			}
		}
		if !insideArg {
			return true
		}
	}
	return false
}

func receiverCall(call *ast.CallExpr) (*ast.CallExpr, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	base, ok := sel.X.(*ast.CallExpr)
	return base, ok
}

func selectorName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		if expr.Obj == nil {
			return expr.Name
		}
	case *ast.SelectorExpr:
		if prefix := selectorName(expr.X); prefix != "" {
			return prefix + "." + expr.Sel.Name
		}
	}
	return ""
}

func (s snippet) isEmptyStyle(expr ast.Expr) bool {
	lit, ok := expr.(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 0 {
		return false
	}
	alias, name, ok := strings.Cut(selectorName(lit.Type), ".")
	return ok && s.aliases[alias] && name == "Styles"
}

func (s snippet) element(call *ast.CallExpr, indent string) (string, bool) {
	if s.detachedComment(call) {
		return "", false
	}
	var events []string
	eventNames := make(map[string]bool)
	constructor := call
	for {
		sel, ok := constructor.Fun.(*ast.SelectorExpr)
		if !ok || !strings.HasPrefix(sel.Sel.Name, "On") || len(constructor.Args) != 1 || constructor.Ellipsis.IsValid() {
			break
		}
		base, ok := receiverCall(constructor)
		if !ok {
			break
		}
		// A method changing the callback returns the same stateful widget;
		// preserve the order in which multiple chained setters run.
		suffix := strings.TrimPrefix(sel.Sel.Name, "On")
		r, _ := utf8.DecodeRuneInString(suffix)
		if !unicode.IsUpper(r) {
			break
		}
		event := "on" + suffix
		if eventNames[event] {
			return "", false
		}
		eventNames[event] = true
		events = append(events, event+"={"+s.expr(constructor.Args[0])+"}")
		constructor = base
	}
	tag := selectorName(constructor.Fun)
	alias, name, ok := strings.Cut(tag, ".")
	if !ok || !s.aliases[alias] {
		return "", false
	}

	args := constructor.Args
	ellipsis := constructor.Ellipsis.IsValid()
	var attrs []string
	var children string
	style := func(arg ast.Expr) {
		attrs = append(attrs, "style={"+s.expr(arg)+"}")
	}
	props := func(arg ast.Expr) {
		attrs = append(attrs, "props={"+s.expr(arg)+"}")
	}
	switch name {
	case "Box", "Stack", "Row", "Grid":
		if len(args) == 0 || ellipsis && len(args) < 2 {
			return "", false
		}
		tag = strings.ToLower(name)
		if !s.isEmptyStyle(args[0]) {
			style(args[0])
		}
		children = s.children(args[1:], indent, ellipsis)
	case "Text", "Button", "Icon":
		if len(args) < 1 {
			return "", false
		}
		if len(args) > 2 || ellipsis {
			attrs = append(attrs, s.args(args, ellipsis))
			break
		}
		tag = strings.ToLower(name)
		if label, ok := literalLabel(args[0]); ok {
			children = label
		} else {
			props(args[0])
		}
		if len(args) == 2 {
			style(args[1])
		}
	case "Divider":
		if len(args) > 1 || ellipsis {
			attrs = append(attrs, s.args(args, ellipsis))
			break
		}
		tag = "divider"
		if len(args) == 1 {
			style(args[0])
		}
	case "Image", "Canvas":
		if ellipsis || len(args) < 1 || len(args) > 2 || name == "Canvas" && len(args) != 2 {
			attrs = append(attrs, s.args(args, ellipsis))
			break
		}
		tag = strings.ToLower(name)
		if name == "Canvas" {
			if !s.isEmptyStyle(args[0]) {
				style(args[0])
			}
			props(args[1])
		} else {
			props(args[0])
			if len(args) == 2 {
				style(args[1])
			}
		}
	default:
		if !strings.HasPrefix(name, "Input.") && !constructors[name] {
			return "", false
		}
		if len(args) > 0 {
			attrs = append(attrs, s.args(args, ellipsis))
		}
	}

	var out strings.Builder
	out.WriteByte('<')
	out.WriteString(tag)
	for _, attr := range attrs {
		out.WriteByte(' ')
		out.WriteString(attr)
	}
	for i := len(events) - 1; i >= 0; i-- {
		out.WriteByte(' ')
		out.WriteString(events[i])
	}
	if children == "" {
		out.WriteString(" />")
	} else {
		out.WriteByte('>')
		out.WriteString(children)
		out.WriteString("</")
		out.WriteString(tag)
		out.WriteByte('>')
	}
	return out.String(), true
}

func literalLabel(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(lit.Value)
	// GOX interprets brackets and trims whitespace at line boundaries.
	// Keep any label that needs escaping inside a normal Go string.
	return text, err == nil && (text == "" || strings.TrimSpace(text) != "") && strings.IndexFunc(text, unicode.IsControl) < 0 && !strings.ContainsAny(text, "<{}")
}

func (s snippet) args(args []ast.Expr, spread bool) string {
	codes := make([]string, len(args))
	for i, arg := range args {
		codes[i] = s.expr(arg)
	}
	if spread && len(codes) > 0 {
		codes[len(codes)-1] += "..."
	}
	return "props={" + strings.Join(codes, ", ") + "}"
}

func (s snippet) children(args []ast.Expr, indent string, spread bool) string {
	if len(args) == 0 {
		return ""
	}
	if spread && len(args) == 1 {
		return "{..." + s.expr(args[0]) + "}"
	}
	if len(args) == 1 {
		if call, ok := args[0].(*ast.CallExpr); !ok {
			return "{" + s.expr(args[0]) + "}"
		} else if _, ok := s.element(call, indent); !ok {
			return "{" + s.expr(args[0]) + "}"
		}
	}
	childIndent := "\t" + indent
	var out strings.Builder
	for i, arg := range args {
		out.WriteByte('\n')
		out.WriteString(childIndent)
		if spread && i == len(args)-1 {
			out.WriteString("{..." + s.expr(arg) + "}")
			continue
		}
		if call, ok := arg.(*ast.CallExpr); ok {
			if markup, ok := s.element(call, childIndent); ok {
				out.WriteString(markup)
				continue
			}
		}
		out.WriteByte('{')
		out.WriteString(s.expr(arg))
		out.WriteByte('}')
	}
	out.WriteByte('\n')
	out.WriteString(indent)
	return out.String()
}

func (s snippet) removeUnusedImports(out string, changes []edit) string {
	for _, decl := range s.file.Decls {
		imports, ok := decl.(*ast.GenDecl)
		if !ok || imports.Tok != token.IMPORT {
			continue
		}
		for _, spec := range imports.Specs {
			i := spec.(*ast.ImportSpec)
			path, _ := strconv.Unquote(i.Path.Value)
			if path != giodeModule {
				continue
			}
			alias := "giode"
			if i.Name != nil {
				alias = i.Name.Name
			}
			if !s.aliases[alias] || strings.Contains(out, alias+".") || i.Doc != nil || i.Comment != nil {
				continue
			}
			var span ast.Node = i
			if len(imports.Specs) == 1 {
				span = imports
			}
			start, end := s.bounds(span)
			// Imports come before expressions in whole-file Go snippets,
			// so every preceding position is still an original offset.
			if len(changes) > 0 && end > changes[0].start {
				continue
			}
			lineStart := strings.LastIndexByte(out[:start], '\n') + 1
			after := strings.IndexByte(out[end:], '\n')
			if after >= 0 && strings.TrimSpace(out[lineStart:start]) == "" && strings.TrimSpace(out[end:end+after]) == "" {
				start, end = lineStart, end+after+1
				if len(imports.Specs) == 1 && strings.HasPrefix(out[end:], "\n") {
					end++
				}
			}
			return out[:start] + out[end:]
		}
	}
	return out
}
