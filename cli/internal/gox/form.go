package gox

import (
	"bytes"
	"strings"
)

const formPath = giodePath + "/ui/form"

func (g *gen) formPackage() string {
	if alias := g.catalogImports().form; alias != "" {
		return alias
	}
	if g.extraImports == nil {
		g.extraImports = make(map[string]string)
	}
	g.extraImports[formPath] = "gox_form"
	return "gox_form"
}

// The same local name can be reused by nested forms. Each binding is
// evaluated exactly once before its children are constructed.
func (g *gen) formVariable() string {
	name := "gox_fields"
	for bytes.Contains(g.src, []byte(name)) {
		name += "_"
	}
	return name
}

func (g *gen) formView(pkg string, args []string) string {
	bind, submit := args[0], args[1]
	if bind == "" {
		bind = g.formPackage() + ".New()"
	}
	f := g.formVariable()
	setup := f + " := " + bind + "; "
	if submit != "" {
		setup += f + ".OnSubmit(" + submit + "); "
	} else {
		setup += "_ = " + f + "; "
	}
	return "func() " + pkg + ".Element { " + setup +
		"return " + pkg + ".Stack(" + strings.Join(args[2:], ", ") + ") }()"
}

func (n *node) takeAttr(name string) (part, bool) {
	for i, a := range n.methods {
		if strings.EqualFold(a.name, name) {
			n.methods = append(n.methods[:i], n.methods[i+1:]...)
			return a.part, true
		}
	}
	return part{}, false
}

// FormRow identifies the binding supported by the constructor result, so
// aliases and controls sharing an implementation also share form behavior.
func (c Constructor) FormRow() string {
	switch c.Result {
	case "*InputElement":
		return "InputRow"
	case "*PatternField", "*AutoCompleteElement":
		return "TextRow"
	case "*SelectElement", "*SegmentedElement":
		return "ChoiceRow"
	case "*CheckboxElement", "*SwitchElement", "*ToggleElement":
		return "CheckRow"
	case "*NumberInputElement":
		return "NumberRow"
	}
	return ""
}

func (g *gen) formChild(n *node) (string, bool, error) {
	c, _, builtin := g.catalogTag(n.tag, n.at)
	if !builtin {
		if !strings.EqualFold(n.tag, "field") && !strings.EqualFold(n.tag, "errorSummary") {
			return "", false, nil
		}
		if g.customTag(n.tag, false, giodeName, n.at) {
			return "", false, nil
		}
		if strings.EqualFold(n.tag, "errorSummary") {
			if n.props != nil || n.style != nil || len(n.methods)+len(n.children) != 0 {
				return "", true, g.errorf(n.at, "<errorSummary> takes no attributes or children")
			}
			return g.formVariable() + ".ErrorSummary()", true, nil
		}
		return g.formRow(n, "Value")
	}
	if method := c.FormRow(); method != "" {
		return g.formRow(n, method)
	}
	if c.Name == "Button" {
		if p, ok := n.takeAttr("submit"); ok {
			if !p.shorthand {
				return "", true, g.errorf(p.at, "use <button submit> to submit the form")
			}
			if _, ok := n.takeAttr("onClick"); ok {
				return "", true, g.errorf(p.at, "<button> takes submit or onClick")
			}
			p.code = g.formVariable() + ".Submit"
			n.methods = append(n.methods, namedAttribute{"onClick", p})
		}
	}
	return "", false, nil
}

func (g *gen) formRow(n *node, method string) (string, bool, error) {
	name, named := n.takeAttr("name")
	if method != "Value" && !named {
		return "", false, nil // An ordinary unregistered editor.
	}
	label, labeled := n.takeAttr("label")
	if !named || name.shorthand || isEmptyGo(name.code) || name.code == "\"\"" {
		return "", true, g.errorf(n.at, "<%s> needs a field name", n.tag)
	}
	if !labeled || label.shorthand || isEmptyGo(label.code) {
		return "", true, g.errorf(n.at, "<%s> needs a label", n.tag)
	}
	args := []string{g.expr(name), g.expr(label)}
	var suffix string
	if method == "Value" {
		get, ok := n.takeAttr("get")
		if !ok || get.shorthand || isEmptyGo(get.code) {
			return "", true, g.errorf(n.at, "<field> needs get={...}")
		}
		setter := "nil"
		if set, ok := n.takeAttr("set"); ok {
			if set.shorthand || isEmptyGo(set.code) {
				return "", true, g.errorf(set.at, "<field> needs a setter function for set")
			}
			setter = g.expr(set)
		}
		args = append(args, g.expr(get), setter)
		if n.style != nil || n.props != nil || len(n.children) != 1 || n.children[0].kind == spreadPart {
			return "", true, g.errorf(n.at, "<field> takes one control as its child")
		}
		kids, err := g.kids(n)
		if err != nil {
			return "", true, err
		}
		if focus, ok := n.takeAttr("focus"); ok {
			if focus.shorthand || isEmptyGo(focus.code) {
				return "", true, g.errorf(focus.at, "<field> needs a focus function for focus")
			}
			suffix = ".Focus(" + g.expr(focus) + ")"
		}
		suffix += ".Row(" + kids[0] + ")"
	}
	rules, err := g.formRules(n)
	if err != nil {
		return "", true, err
	}
	if method != "Value" {
		editor, err := g.emitElement(n)
		if err != nil {
			return "", true, err
		}
		args = append(args, editor)
	} else if len(n.methods) > 0 {
		return "", true, g.errorf(n.at, "unknown <field> attribute %s", n.methods[0].name)
	}
	args = append(args, rules...)
	return g.formVariable() + "." + method + "(" + strings.Join(args, ", ") + ")" + suffix, true, nil
}

func (g *gen) formRules(n *node) ([]string, error) {
	var rules []string
	if p, ok := n.takeAttr("required"); ok {
		msg := ""
		if !p.shorthand && p.code != "true" {
			msg = g.expr(p)
		}
		if p.code != "false" {
			rules = append(rules, g.formPackage()+".Required("+msg+")")
		}
	}
	if p, ok := n.takeAttr("email"); ok {
		if !p.shorthand {
			return nil, g.errorf(p.at, "use email without a value")
		}
		rules = append(rules, g.formPackage()+".Email()")
	}
	for _, name := range []string{"MinLength", "MaxLength"} {
		if p, ok := n.takeAttr(name); ok {
			if p.shorthand || isEmptyGo(p.code) {
				return nil, g.errorf(p.at, "%s needs a length", name)
			}
			rules = append(rules, g.formPackage()+"."+name+"("+g.expr(p)+")")
		}
	}
	if p, ok := n.takeAttr("rules"); ok {
		if p.shorthand || isEmptyGo(p.code) {
			return nil, g.errorf(p.at, "rules needs one or more form rules")
		}
		rules = append(rules, g.expr(p))
	}
	return rules, nil
}
