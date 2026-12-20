package gox

import (
	"go/ast"
	"go/types"
	"strings"
)

type component struct {
	name      string
	signature *componentSignature
	methods   Constructor
}

type componentSignature struct {
	propsType string // empty for a function with individual parameters
	params    []componentParam
	argument  string // original parameter when a whole struct is supplied
}

type componentParam struct {
	name, kind, elem string
	view             bool
	slice, variadic  bool
}

func (g *gen) componentSignature(n *node) *componentSignature {
	g.shadowed(n.at) // record the source scope of this specific call
	g.components[n.at] = n.tag
	c := g.resolved[n.at]
	if c.name != "" {
		n.tag = c.name
	}
	return c.signature
}

func (ct *componentTypes) qualifier(pkg *types.Package) string {
	if alias := ct.aliases[pkg]; alias != "." {
		return alias
	}
	return ""
}

// Parameter names and field names define the props. A struct argument may
// also be passed intact, using the parameter name or positional props.
func (ct *componentTypes) signature(fn *types.Signature) *componentSignature {
	params := fn.Params()
	if params.Len() == 0 {
		return nil
	}
	sig := new(componentSignature)
	if params.Len() == 1 {
		arg := params.At(0)
		typ := arg.Type()
		address := ""
		if ptr, ok := typ.(*types.Pointer); ok {
			typ, address = ptr.Elem(), "&"
		}
		if st, ok := typ.Underlying().(*types.Struct); ok {
			if named, ok := typ.(*types.Named); ok && ct.qualifier(named.Obj().Pkg()) != "" && !named.Obj().Exported() {
				return nil
			}
			sig.propsType = address + types.TypeString(typ, ct.qualifier)
			sig.argument = arg.Name()
			for field := range st.Fields() {
				if field.Exported() {
					sig.params = append(sig.params, ct.param(field, false))
				}
			}
			return sig
		}
	}
	for i := 0; i < params.Len(); i++ {
		v := params.At(i)
		if v.Name() == "" || v.Name() == "_" {
			return nil
		}
		sig.params = append(sig.params, ct.param(v, fn.Variadic() && i == params.Len()-1))
	}
	return sig
}

func (ct *componentTypes) param(v *types.Var, variadic bool) componentParam {
	p := componentParam{name: v.Name(), variadic: variadic}
	typ := v.Type()
	expr := ct.fields[v.Pos()]
	if slice, ok := typ.Underlying().(*types.Slice); ok {
		typ, p.slice = slice.Elem(), !variadic
		switch t := expr.(type) {
		case *ast.ArrayType:
			expr = t.Elt
		case *ast.Ellipsis:
			expr = t.Elt
		}
	}
	if fn, ok := typ.Underlying().(*types.Signature); ok && fn.Params().Len() == 0 && fn.Results().Len() == 1 {
		typ = fn.Results().At(0).Type()
		if ft, ok := expr.(*ast.FuncType); ok && ft.Results != nil {
			expr = ft.Results.List[0].Type
		}
		p.view = true
	}
	p.elem = types.TypeString(typ, ct.qualifier)
	switch t := types.Unalias(typ).(type) {
	case *types.Named:
		p.kind = t.Obj().Name()
	case *types.Basic:
		p.kind = t.Name()
	}
	if typ == types.Typ[types.Invalid] {
		switch t := expr.(type) {
		case *ast.Ident:
			p.kind = t.Name
		case *ast.SelectorExpr:
			p.kind = t.Sel.Name
		}
	}
	if typ == types.Typ[types.Invalid] && (p.kind == "Element" || p.kind == "Styles") {
		p.elem = giodeName + "." + p.kind
	}
	if p.view && p.kind != "Element" {
		p.kind = "" // e.g. a callback returning a string is not a label
		p.view = false
	}
	return p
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
// text (e.g. Card(title string, body giode.Element)). For props structs,
// Label or Text can hold the body even when an optional string like Tone
// is omitted. Multiple equally good choices still require named props.
func (s *componentSignature) childIndex(values []string) int {
	for _, name := range []string{"children", "child"} {
		if i := s.parameter(name); i >= 0 {
			return i
		}
	}
	for _, kind := range []string{"Element", "string"} {
		index, preferred := -1, -1
		var ambiguous bool
		for i, p := range s.params {
			if p.kind != kind || values[i] != "" {
				continue
			}
			ambiguous = index >= 0
			index = i
			if s.propsType != "" && kind == "string" && p.emptyChild() && !p.slice {
				if preferred >= 0 {
					return -1
				}
				preferred = i
			}
		}
		if ambiguous {
			return preferred
		}
		if index >= 0 {
			return index
		}
	}
	// A single remaining required parameter can also accept a typed
	// expression, such as a number, model or another component's result.
	index := -1
	for i, p := range s.params {
		if values[i] != "" || p.kind == "Styles" {
			continue
		}
		if index >= 0 {
			return -1
		}
		index = i
	}
	return index
}

func (p componentParam) emptyChild() bool {
	switch strings.ToLower(p.name) {
	case "children", "child", "label", "text":
		return true
	}
	return false
}

func (g *gen) componentCall(n *node, sig *componentSignature) (string, bool, error) {
	if sig.propsType != "" && sig.argument != "" && sig.parameter(sig.argument) < 0 {
		for _, attr := range n.methods {
			if strings.EqualFold(attr.name, sig.argument) {
				sig = &componentSignature{params: []componentParam{{name: sig.argument}}}
				break
			}
		}
	}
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
		if sig.params[slot].view {
			n.children = []part{*children}
		} else if err := bind(slot, *children); err != nil {
			return "", true, err
		}
	}
	if slot < 0 && len(n.children) > 1 {
		filled, err := g.componentSlots(n, sig, values)
		if err != nil {
			return "", true, err
		}
		if filled {
			n.children = nil
			bound = true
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

// Components with multiple element slots (e.g. left and right panes)
// take one child per remaining slot in declaration order.
func (g *gen) componentSlots(n *node, sig *componentSignature, values []string) (bool, error) {
	var slots []int
	for i, p := range sig.params {
		if values[i] == "" && p.kind == "Element" && !p.slice && !p.variadic {
			slots = append(slots, i)
		}
	}
	if len(slots) != len(n.children) {
		return false, nil
	}
	for i, slot := range slots {
		child := &node{tag: n.tag, at: n.at, children: n.children[i : i+1]}
		code, err := g.componentChildren(child, sig.params[slot])
		if err != nil {
			return false, err
		}
		values[slot] = code
	}
	return true, nil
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
		if strings.Contains(sig.propsType, giodeName+".") {
			g.usedGiode = true
		}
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
	elem := p.elem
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
	case p.view:
		g.usedGiode = true
		return "func() " + giodeName + ".Element { return " + code + " }", nil
	default:
		return code, nil
	}
}
