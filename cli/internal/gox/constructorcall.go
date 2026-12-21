package gox

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type catalogScope struct {
	pkg                       string
	imports                   map[string]string
	native                    map[string]string
	giode, webview, form, web string
	locals                    map[string]bool
	shadowed                  map[int]bool
	file                      *ast.File
	fset                      *token.FileSet
	refs                      map[int]*ast.Ident
	loaded, siblings          bool
	namespaces                map[string]bool
}

// catalogTag uses the source import, including its original alias, when the
// tag is qualified. A bare framework tag can also be used without imports.
func (g *gen) catalogTag(tag string, at int) (Constructor, string, bool) {
	prefix, rest, qualified := strings.Cut(tag, ".")
	member := tag
	qualifier := giodeName
	if qualified {
		scope := g.catalogImports()
		if strings.EqualFold(prefix, "native") || strings.HasPrefix(scope.imports[strings.ToLower(prefix)], nativePath) {
			return g.nativeTag(prefix, rest, at)
		}
		if scope.giode != "" && strings.EqualFold(prefix, scope.giode) {
			member, qualifier = rest, scope.giode
		} else if !strings.EqualFold(prefix, "Input") || scope.imports[strings.ToLower(prefix)] != "" {
			return Constructor{}, "", false
		}
	}
	idx, ok := constructorIndex[strings.ToLower(member)]
	if !ok {
		return Constructor{}, "", false
	}
	if g.customTag(prefix, qualified, qualifier, at) {
		return Constructor{}, "", false
	}
	return Constructors[idx], qualifier, true
}

// A variable holding the result of <button> must not hide later <button>
// tags. Explicit function bindings and component declarations do take priority.
func (g *gen) customTag(head string, qualified bool, qualifier string, at int) bool {
	if g.shadowed(at) {
		if qualified || intrinsics[strings.ToLower(head)].fn == "" {
			return true
		}
		if ref := g.catalog.refs[at]; ref != nil && ref.Obj != nil {
			switch d := ref.Obj.Decl.(type) {
			case *ast.Field:
				_, ok := d.Type.(*ast.FuncType)
				return ok
			case *ast.AssignStmt:
				return len(d.Rhs) == 1 && functionBinding(d.Rhs[0])
			case *ast.ValueSpec:
				_, fn := d.Type.(*ast.FuncType)
				return fn || len(d.Values) == 1 && functionBinding(d.Values[0])
			}
		}
	}
	return qualifier == giodeName && g.localComponent(head, qualified)
}

func functionBinding(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.FuncLit, *ast.Ident, *ast.SelectorExpr:
		return true
	}
	return false
}

func (g *gen) catalogImports() *catalogScope {
	if g.catalog != nil {
		return g.catalog
	}
	scope := &catalogScope{native: make(map[string]string), imports: make(map[string]string), locals: make(map[string]bool), namespaces: make(map[string]bool), shadowed: make(map[int]bool)}
	g.catalog = scope
	f, _ := parser.ParseFile(token.NewFileSet(), g.path, g.src, parser.ImportsOnly)
	if f == nil {
		return scope
	}
	scope.pkg = f.Name.Name
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(p)
		if p == giodePath {
			name = "giode"
		}
		if imp.Name != nil {
			name = imp.Name.Name
		}
		scope.imports[strings.ToLower(name)] = p
		if (p == nativePath || strings.HasPrefix(p, nativePath+"/")) && name != "." && name != "_" {
			scope.native[p] = name
		}
		if p == giodePath+"/web" && name != "." && name != "_" {
			scope.web = name
		}
		if p == formPath && name != "." && name != "_" {
			scope.form = name
		}
		if p == webviewPath && name != "." && name != "_" {
			scope.webview = name
		}
		if p == giodePath && name != "." && name != "_" {
			scope.giode = name
		}
	}
	return scope
}

func (g *gen) shadowed(at int) bool {
	scope := g.catalogImports()
	if !scope.loaded {
		scope.loaded = true
		scope.readLocals(g.path, g.src, true)
	}
	return scope.shadowed[at]
}

func (g *gen) localComponent(name string, namespace bool) bool {
	scope := g.catalogImports()
	if !scope.siblings {
		scope.siblings = true
		dir := filepath.Dir(g.path)
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			base := entry.Name()
			if !matchesPlatform(base, g.goos) || entry.IsDir() || strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") || base == filepath.Base(g.path) {
				continue
			}
			if ext := filepath.Ext(base); ext != ".go" && ext != Ext {
				continue
			}
			if strings.Contains(base, "_test.") && !strings.Contains(filepath.Base(g.path), "_test.") {
				continue
			}
			file := filepath.Join(dir, base)
			if src, err := os.ReadFile(file); err == nil {
				scope.readLocals(file, src, false)
			}
		}
	}
	key := strings.ToLower(name)
	return scope.locals[key] || namespace && scope.namespaces[key]
}

func (s *catalogScope) readLocals(file string, src []byte, current bool) {
	var probe *tagProbe
	if filepath.Ext(file) == Ext {
		// Replace GOX expressions with an ordinary function call, as the formatter
		// does. Declarations after JSX in a sibling file must remain visible.
		g := newGen(file, src, nil, file)
		g.formatter = &sourceFormatter{prefix: "__gox_tag_", elements: make(map[string]*formatElement)}
		if current {
			probe = &tagProbe{prefix: "__gox_scope_", aliases: s, refs: make(map[*formatElement]int)}
			for bytes.Contains(src, []byte(probe.prefix)) {
				probe.prefix += "_"
			}
			g.probe = probe
		}
		code, _, err := g.goCode(0, false)
		if err != nil {
			return
		}
		src = []byte(code)
	}
	mode := parser.SkipObjectResolution
	if current {
		mode = 0 // bind probe arguments to their Go declarations
	}
	fset := token.NewFileSet()
	f, _ := parser.ParseFile(fset, file, src, mode)
	if f == nil || f.Name.Name != s.pkg {
		return
	}
	if probe != nil {
		s.fset, s.file = fset, f
		s.refs = make(map[int]*ast.Ident)
		probe.collect(f)
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Type.Results != nil {
				s.locals[strings.ToLower(d.Name.Name)] = true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				v, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				_, functionType := v.Type.(*ast.FuncType)
				for i, id := range v.Names {
					s.namespaces[strings.ToLower(id.Name)] = true
					var functionValue bool
					if i < len(v.Values) {
						functionValue = functionBinding(v.Values[i])
					}
					if functionType || functionValue {
						s.locals[strings.ToLower(id.Name)] = true
					}
				}
			}
		}
	}
}

// The masking pass records one identifier lookup per tag. Go's parser binds
// those identifiers in the surrounding lexical scope, including short
// declarations and function parameters which shadow framework imports.
type tagProbe struct {
	prefix  string
	aliases *catalogScope
	refs    map[*formatElement]int
}

func (p *tagProbe) call(el *formatElement) string {
	head, _, qualified := strings.Cut(el.tag, ".")
	if qualified && strings.EqualFold(head, p.aliases.giode) {
		head = p.aliases.giode
	}
	if token.IsKeyword(head) {
		head = "_"
	}
	args := []string{head}
	for _, attr := range el.attrs {
		if strings.Contains(attr.part.code, p.prefix) {
			// Preserve lexical scopes inside callbacks supplied as attributes.
			value := attr.part.code
			if attr.part.sugar {
				value = "struct{}{" + value + "}"
			}
			args = append(args, value)
		}
	}
	for _, child := range el.children {
		if child.element != nil {
			args = append(args, p.call(child.element))
		} else if child.kind != textPart && strings.Contains(child.code, p.prefix) {
			args = append(args, child.code)
		}
	}
	return p.prefix + strconv.Itoa(p.refs[el]) + "(" + strings.Join(args, ",") + ")"
}

func (p *tagProbe) collect(f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok || !strings.HasPrefix(id.Name, p.prefix) {
			return true
		}
		ref, ok := call.Args[0].(*ast.Ident)
		if !ok {
			return true
		}
		// Package-level names are handled by localComponent across files.
		// In particular, "var menu = <menu/>" can construct its initializer.
		at, err := strconv.Atoi(strings.TrimPrefix(id.Name, p.prefix))
		if err != nil {
			return true
		}
		p.aliases.refs[at] = ref
		if ref.Obj != nil && f.Scope.Lookup(ref.Name) != ref.Obj {
			p.aliases.shadowed[at] = true
		}
		return true
	})
}

// catalogCall consumes constructor properties, leaving fluent method attributes
// on the node in source order. Existing primitive calls keep their established
// validation and text handling unless a named constructor property is supplied.
func (g *gen) catalogCall(n *node) (string, bool, error) {
	c, pkg, ok := g.catalogTag(n.tag, n.at)
	if !ok {
		return "", false, nil
	}
	// Menu callbacks receive an existing menu to extend. Its ordered
	// children use the same lowering as a newly constructed menu.
	if c.Name == "Menu" {
		if bind, ok := n.takeAttr("bind"); ok {
			if bind.shorthand || isEmptyGo(bind.code) || n.props != nil || n.style != nil || len(n.children) != 0 {
				return "", true, g.errorf(bind.at, "use <menu bind={menu}> with menu items only")
			}
			return "(" + g.expr(bind) + ")", true, nil
		}
	}
	properties := make(map[string]part)
	methods := n.methods[:0]
	for _, attr := range n.methods {
		name := c.parameter(attr.name)
		if name == "" {
			// Explicit constructor and method props keep their original meaning.
			if field, ok := g.schema.Field(attr.name); ok && c.StyleProperty(attr.name) {
				if attr.part.shorthand {
					return "", true, g.errorf(attr.part.at, "%s needs a style value", field.Name)
				}
				if n.style == nil {
					n.style = &part{sugar: true, at: attr.part.at}
				}
				n.style.direct = append(n.style.direct, entry{key: field.Name, value: strings.TrimSpace(attr.part.code), at: attr.part.at, valAt: attr.part.at})
				continue
			}
			methods = append(methods, attr)
			continue
		}
		if isEmptyGo(attr.part.code) {
			return "", true, g.errorf(attr.part.at, "%s needs a value on <%s>", name, n.tag)
		}
		if _, duplicate := properties[name]; duplicate {
			return "", true, g.errorf(attr.part.at, "%s given twice on <%s>", name, n.tag)
		}
		properties[name] = attr.part
	}
	n.methods = methods
	if pkg == giodeName && intrinsics[strings.ToLower(n.tag)].fn != "" && len(properties) == 0 {
		n.intrinsic = true
		return "", false, nil
	}
	native := strings.HasPrefix(c.Name, "native.")
	if pkg == giodeName && c.Name != "WebView" && !native {
		g.usedGiode = true
	}
	fn := pkg + "." + c.Name
	if native {
		fn = g.nativeCall(c)
	} else if c.Name == "WebView" {
		// Keep platform browser bindings out of the root package.
		alias := g.catalogImports().webview
		if alias == "" {
			alias, g.usedWebView = webviewName, true
		}
		fn = alias + ".New"
	}
	var styled string
	if n.style != nil && c.StyleIndex < 0 {
		setter := "Style"
		if !slices.Contains(c.Fluent, setter) {
			setter = "Styles"
		}
		if !slices.Contains(c.Fluent, setter) {
			return "", true, g.errorf(n.style.at, "<%s> does not take a style argument", n.tag)
		}
		value, err := g.style(*n.style)
		if err != nil {
			return "", true, err
		}
		styled = "." + setter + "(" + value + ")"
	}
	if n.props != nil {
		if c.Name == "Form" {
			return "", true, g.errorf(n.props.at, "<form> takes named attributes")
		}
		if len(properties) != 0 {
			return "", true, g.errorf(n.props.at, "<%s> cannot combine positional props with named constructor arguments", n.tag)
		}
		// props contains raw Go arguments, possibly several expressions or a
		// slice expansion. Qualified tags previously called the Go API directly.
		args := []string{g.expr(*n.props)}
		if n.style != nil && c.StyleIndex >= 0 {
			st, err := g.style(*n.style)
			if err != nil {
				return "", true, err
			}
			args = append(args, st)
		}
		kids, err := g.kids(n)
		if err != nil {
			return "", true, err
		}
		return fn + "(" + strings.Join(append(args, kids...), ", ") + ")" + styled, true, nil
	}
	args, err := g.constructorArgs(n, c, pkg, properties)
	if err != nil {
		return "", true, err
	}
	if c.Name == "Form" {
		return g.formView(pkg, args), true, nil
	}
	return fn + "(" + strings.Join(args, ", ") + ")" + styled, true, nil
}

func (c Constructor) parameter(name string) string {
	for _, param := range c.Params {
		if strings.EqualFold(name, param) {
			return param
		}
	}
	if strings.EqualFold(name, "children") {
		if c.Text != "" {
			return c.Text
		}
		if c.Child != "" {
			return c.Child
		}
		return c.Variadic
	}
	if strings.EqualFold(name, c.Variadic) {
		return c.Variadic
	}
	return ""
}

// Optional named arguments are literals, so implicit defaults never require
// extra imports or evaluation in the caller.
var constructorDefaults = map[string]map[string]string{
	"Title": {"level": "2"}, "Rating": {"count": "5"}, "PinInput": {"length": "6"},
	"NumberInput": {"value": "0"}, "NumberFormatter": {"decimals": "0"},
	"RangeSlider": {"low": "0", "high": "1"}, "SimpleGrid": {"columns": "0"},
	"Indicator": {"label": "\"\""}, "Persona": {"detail": "\"\"", "presence": "\"\""},
	"TimeValue": {"format": "\"\""}, "Affix": {"x": "0", "y": "0"},
	"Overlay": {"visible": "true"}, "LoadingOverlay": {"visible": "true"},
	"FocusTrap": {"active": "nil"}, "Spoiler": {"maxHeight": "100"}, "Marquee": {"speed": "36"},
	"TimeGrid": {"onChange": "nil"}, "InlineDateTimePicker": {"onChange": "nil"},
	"ColorInput": {"onChange": "nil"}, "EmojiPickerInput": {"onChange": "nil"},
	"ComboboxPopover": {"onSelect": "nil"}, "EmojiPickerPopover": {"onPick": "nil"},
	"YearView": {"onDayClick": "nil"}, "TableOfContents": {"onSelect": "nil"},
	"DownloadTrigger": {"done": "nil"},
	"Form":            {"bind": "", "onSubmit": ""},
}

// Optional reports whether GOX supplies a default for a named parameter.
func (c Constructor) Optional(field string) bool {
	_, ok := constructorDefaults[c.Name][field]
	return ok
}

func (g *gen) constructorArgs(n *node, c Constructor, pkg string, properties map[string]part) ([]string, error) {
	var args []string
	usedChildren := false
	split := c.Name == "SplitPane" || c.Name == "Splitter"
	_, namedTrigger := properties["trigger"]
	pair := (c.Name == "Popover" || c.Name == "HoverCard") && !namedTrigger
	if (split || pair) && len(n.children) > 0 {
		if _, namedContent := properties["content"]; pair && namedContent {
			return nil, g.errorf(n.at, "<%s> takes trigger and content or two children", n.tag)
		}
		if _, namedFirst := properties["first"]; namedFirst {
			return nil, g.errorf(n.at, "<%s> takes first and second or two children", n.tag)
		}
		if _, namedSecond := properties["second"]; namedSecond {
			return nil, g.errorf(n.at, "<%s> takes first and second or two children", n.tag)
		}
		if len(n.children) != 2 || n.children[0].kind == spreadPart || n.children[1].kind == spreadPart {
			return nil, g.errorf(n.at, "<%s> needs two child elements", n.tag)
		}
		kids, err := g.kids(n)
		if err != nil {
			return nil, err
		}
		for i, field := range c.Params {
			code := kids[i]
			if split {
				code = "func() " + pkg + ".Element { return " + code + " }"
			}
			properties[field] = part{at: n.children[i].at, code: code}
		}
		usedChildren = true
	}
	for i := 0; i <= len(c.Params); i++ {
		if c.StyleIndex == i {
			if n.style != nil {
				st, err := g.style(*n.style)
				if err != nil {
					return nil, err
				}
				args = append(args, st)
			} else if c.StyleRequired {
				args = append(args, pkg+".Styles{}")
			}
		}
		if i == len(c.Params) {
			break
		}
		field := c.Params[i]
		if value, ok := properties[field]; ok {
			args = append(args, g.expr(value))
			continue
		}
		if value, ok := constructorDefaults[c.Name][field]; ok {
			args = append(args, value)
			continue
		}
		switch {
		case field == c.Text:
			text, err := g.text(n)
			if err != nil {
				return nil, err
			}
			args = append(args, text)
			usedChildren = len(n.children) > 0
		case field == c.Child && len(n.children) > 0:
			kids, err := g.kids(n)
			if err != nil {
				return nil, err
			}
			child := kids[0]
			if len(n.children) > 1 || n.children[0].kind == spreadPart {
				child = pkg + ".Stack(" + pkg + ".Styles{}, " + strings.Join(kids, ", ") + ")"
			}
			if c.ChildView {
				argType := ""
				if c.State != "" {
					argType = pkg + "." + c.State
				}
				child = "func(" + argType + ") " + pkg + ".Element { return " + child + " }"
			}
			args = append(args, child)
			usedChildren = true
		default:
			return nil, g.errorf(n.at+1, "<%s> needs %s={...}", n.tag, field)
		}
	}
	if value, ok := properties[c.Variadic]; ok {
		if len(n.children) > 0 && !usedChildren {
			return nil, g.errorf(value.at, "<%s> takes %s or children, not both", n.tag, c.Variadic)
		}
		args = append(args, g.expr(value)+"...")
	} else if len(n.children) > 0 && !usedChildren {
		if c.Variadic == "" {
			return nil, g.errorf(n.children[0].at, "<%s> has unexpected children", n.tag)
		}
		elType := pkg + ".Element"
		switch c.Name {
		case "Tabs":
			elType = pkg + ".Tab"
		case "RichText":
			elType = pkg + ".RichTextSpan"
		case "Responsive":
			elType = pkg + ".Breakpoint"
		case "CommandPalette", "Spotlight":
			elType = pkg + ".PaletteCommand"
		case "NewRouter":
			elType = pkg + ".Route"
		case "Input.Select", "Input.Segmented", "NativeSelect", "SegmentedControl":
			elType = "string"
		case "Memo":
			elType = "any"
		case "Markdown":
			elType = pkg + ".MarkdownOptions"
		}
		kids, err := g.typedKids(n, elType)
		if err != nil {
			return nil, err
		}
		args = append(args, kids...)
	}
	return args, nil
}
