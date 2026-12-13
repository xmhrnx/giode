package gox

import (
	"go/ast"
	"strings"
)

type component struct {
	name      string
	signature *componentSignature
}

type componentSignature struct {
	propsType string // empty for a function with individual parameters
	params    []componentParam
}

type componentParam struct {
	name, kind      string
	slice, variadic bool
}

// Keep the identifier at the call site when a function was bound locally,
// e.g. Chip := design.Chip. Only use the original name to find its signature.
func (g *gen) componentSignature(n *node) *componentSignature {
	shadowed := g.shadowed(n.at)
	if !strings.Contains(n.tag, ".") {
		switch value := g.catalog.bindings[n.at].(type) {
		case *ast.SelectorExpr:
			if pkg, ok := value.X.(*ast.Ident); ok && pkg.Obj == nil {
				ref := pkg.Name + "." + value.Sel.Name
				g.components[ref] = n.at + 1
				return g.resolved[ref].signature
			}
		case *ast.FuncLit:
			if shadowed {
				return identifiers{n.tag: value.Type}.signature(n.tag, "")
			}
		case *ast.FuncType:
			return identifiers{n.tag: value}.signature(n.tag, "")
		}
	}
	if shadowed {
		return nil
	}
	g.components[n.tag] = n.at + 1
	c := g.resolved[n.tag]
	if c.name != "" {
		n.tag = c.name
	}
	return c.signature
}

// A custom component can take individual parameters or one named props
// struct. Read declarations in the same pass that resolves tag spelling.
func (ids identifiers) signature(name, prefix string) *componentSignature {
	fn, ok := ids[name].(*ast.FuncType)
	if !ok || fn.Params == nil || fn.Params.NumFields() == 0 {
		return nil
	}
	sig := new(componentSignature)
	fields := fn.Params.List
	if fn.Params.NumFields() == 1 {
		typ := localType(fields[0].Type)
		base := strings.TrimPrefix(typ, "*")
		st, ok := ids[base].(*ast.StructType)
		if ok && (prefix == "" || ast.IsExported(base)) && isPropsStruct(fields[0], base, st) {
			sig.propsType = prefix + base
			if typ != base {
				sig.propsType = "&" + sig.propsType
			}
			fields = st.Fields.List
		}
	}
	for _, f := range fields {
		param := componentParam{}
		typ := f.Type
		switch t := typ.(type) {
		case *ast.Ellipsis:
			param.variadic, typ = true, t.Elt
		case *ast.ArrayType:
			if t.Len == nil {
				param.slice, typ = true, t.Elt
			}
		}
		switch t := typ.(type) {
		case *ast.Ident:
			param.kind = t.Name
		case *ast.SelectorExpr:
			param.kind = t.Sel.Name
		}
		if len(f.Names) == 0 && sig.propsType == "" {
			return nil // No parameter names to bind.
		}
		for _, id := range f.Names {
			if id.Name == "_" && sig.propsType == "" {
				return nil
			}
			if sig.propsType != "" && !id.IsExported() {
				continue
			}
			param.name = id.Name
			sig.params = append(sig.params, param)
		}
	}
	return sig
}

// Do not reinterpret ordinary single model arguments as props structs.
func isPropsStruct(param *ast.Field, name string, st *ast.StructType) bool {
	if strings.HasSuffix(name, "Props") || len(param.Names) == 1 && param.Names[0].Name == "props" {
		return true
	}
	for _, field := range st.Fields.List {
		for _, id := range field.Names {
			if id.Name == "Children" || id.Name == "Child" {
				return true
			}
		}
	}
	return false
}

func (s *componentSignature) parameter(name string) int {
	for i, p := range s.params {
		if strings.EqualFold(p.name, name) {
			return i
		}
	}
	if strings.EqualFold(name, "style") {
		for i, p := range s.params {
			if p.kind == "Styles" {
				return i
			}
		}
	}
	return -1
}

// An explicit children parameter wins. Otherwise, prefer an element over
// text (e.g. Card(title string, body giode.Element)). Only infer an unnamed
// slot when the remaining choice is unambiguous.
func (s *componentSignature) childIndex(values []string) int {
	for _, name := range []string{"children", "child"} {
		if i := s.parameter(name); i >= 0 {
			return i
		}
	}
	for _, kind := range []string{"Element", "string"} {
		index := -1
		for i, p := range s.params {
			if p.kind != kind || values[i] != "" {
				continue
			}
			if index >= 0 {
				return -1
			}
			index = i
		}
		if index >= 0 {
			return index
		}
	}
	return -1
}

func (p componentParam) emptyChild() bool {
	switch strings.ToLower(p.name) {
	case "children", "child", "label", "text":
		return true
	}
	return false
}

func (g *gen) componentCall(n *node, sig *componentSignature) (string, bool, error) {
	values := make([]string, len(sig.params))
	methods := n.methods[:0]
	var children *part
	bound := false
	bind := func(i int, value part) error {
		name := sig.params[i].name
		if n.props != nil {
			return g.errorf(n.props.at, "<%s> cannot combine positional props with named constructor arguments", n.tag)
		}
		if values[i] != "" {
			return g.errorf(value.at, "%s given twice on <%s>", name, n.tag)
		}
		if isEmptyGo(value.code) && !value.sugar {
			return g.errorf(value.at, "%s needs a value on <%s>", name, n.tag)
		}
		code, err := g.style(value) // also handles ordinary expressions
		if err != nil {
			return err
		}
		if sig.params[i].variadic && sig.params[i].kind != "Styles" {
			code += "..."
		}
		values[i], bound = code, true
		return nil
	}
	for _, attr := range n.methods {
		if strings.EqualFold(attr.name, "children") {
			if children != nil {
				return "", true, g.errorf(attr.part.at, "children given twice on <%s>", n.tag)
			}
			children = &attr.part
		} else if i := sig.parameter(attr.name); i >= 0 {
			if err := bind(i, attr.part); err != nil {
				return "", true, err
			}
		} else {
			methods = append(methods, attr)
		}
	}
	n.methods = methods
	if n.props != nil && children == nil {
		return "", false, nil
	}
	if n.style != nil {
		if i := sig.parameter("style"); i >= 0 {
			if err := bind(i, *n.style); err != nil {
				return "", true, err
			}
		} else if !bound && children == nil {
			return "", false, nil
		} else {
			return "", true, g.errorf(n.style.at, "<%s> has no style parameter", n.tag)
		}
	}
	slot := sig.childIndex(values)
	if children != nil {
		if slot < 0 || len(n.children) > 0 {
			return "", true, g.errorf(children.at, "unexpected or duplicate children on <%s>", n.tag)
		}
		if err := bind(slot, *children); err != nil {
			return "", true, err
		}
	}
	if len(n.children) > 0 {
		if slot < 0 || values[slot] != "" {
			if !bound {
				return "", false, nil // Existing positional child arguments.
			}
			return "", true, g.errorf(n.children[0].at, "unexpected or duplicate children on <%s>", n.tag)
		}
		// Earlier GOX versions also allowed one child per Go argument.
		if !bound && sig.propsType == "" && len(sig.params) > 1 && len(n.children) == len(sig.params) {
			positional := true
			for _, p := range sig.params {
				if p.kind == "Styles" || p.variadic || p.slice {
					positional = false
					break
				}
			}
			if positional {
				return "", false, nil
			}
		}
		code, err := g.componentChildren(n, sig.params[slot])
		if err != nil {
			return "", true, err
		}
		values[slot] = code
	} else if !bound && sig.propsType == "" && (slot < 0 || !sig.params[slot].emptyChild()) {
		return "", false, nil
	}
	body, err := g.componentArgs(n, sig, values, slot)
	if err != nil {
		return "", true, err
	}
	call, err := g.configured(n, n.tag+"("+body+")")
	return call, true, err
}

func (g *gen) componentArgs(n *node, sig *componentSignature, values []string, slot int) (string, error) {
	var args []string
	for i, p := range sig.params {
		value := values[i]
		if sig.propsType != "" {
			if value != "" {
				args = append(args, p.name+": "+value)
			}
			continue
		}
		if value == "" {
			switch {
			case p.variadic:
				continue
			case p.kind == "Styles" && !p.slice:
				g.usedGiode = true
				value = giodeName + ".Styles{}"
			case i == slot && (p.slice || p.kind == "Element"):
				value = "nil"
			case i == slot && p.kind == "string" && p.emptyChild():
				value = `""`
			default:
				return "", g.errorf(n.at+1, "<%s> needs %s={...}", n.tag, p.name)
			}
		}
		args = append(args, value)
	}
	body := strings.Join(args, ", ")
	if sig.propsType != "" {
		body = sig.propsType + "{" + body + "}"
	}
	return body, nil
}

func (g *gen) componentChildren(n *node, p componentParam) (string, error) {
	if p.kind == "string" && !p.slice && !p.variadic {
		if len(n.children) == 1 && n.children[0].kind == exprPart {
			return g.expr(n.children[0]), nil
		}
		return g.text(n)
	}
	elem := giodeName + ".Element"
	if p.kind == "string" || p.kind == "any" {
		elem = p.kind
	}
	kids, err := g.typedKids(n, elem)
	if err != nil {
		return "", err
	}
	code := strings.Join(kids, ", ")
	switch {
	case p.variadic:
		return code, nil
	case p.slice:
		if spread, ok := strings.CutSuffix(code, "..."); ok {
			return spread, nil
		}
		if elem == giodeName+".Element" {
			g.usedGiode = true
		}
		return "[]" + elem + "{" + code + "}", nil
	case len(kids) != 1 || strings.HasSuffix(code, "..."):
		return "", g.errorf(n.at+1, "<%s> takes one child for %s", n.tag, p.name)
	default:
		return code, nil
	}
}
