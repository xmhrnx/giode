package gox

import "strings"

// Some children describe values passed to a constructor, such as breakpoints.
// Keep these in the child list so interpolated values retain their position.
func (g *gen) constructorChild(parent, kid *node) (string, bool, error) {
	if strings.EqualFold(parent.tag, "route") && strings.EqualFold(kid.tag, "route") {
		parent = &node{tag: "newRouter", at: parent.at}
	}
	spec, _, ok := g.catalogTag(parent.tag, parent.at)
	if !ok {
		return "", false, nil
	}
	if _, contextual := findChild(spec.Name, kid.tag); contextual {
		if err := g.childProp(kid, true); err != nil {
			return "", true, err
		}
	}
	if strings.EqualFold(kid.tag, "tab") {
		return g.tabArg(parent, kid)
	}
	child := strings.ToLower(kid.tag)
	if spec.Name == "AppShell" {
		switch child {
		case "header", "navbar", "main", "aside", "footer":
			code, err := g.emit(kid)
			if err != nil {
				return "", true, err
			}
			return "", true, g.collectField(parent, kid, methodName(child), code)
		}
	}
	switch spec.Name {
	case "List", "DataList", "Timeline", "Carousel", "Stepper", "Tour", "Lightbox":
		if _, ok := findChild(spec.Name, child); ok {
			return g.panelChild(parent, kid, spec.Name)
		}
	}
	if child == "option" && (childParent(spec.Name) == "input.select" || childParent(spec.Name) == "input.segmented" || childParent(spec.Name) == "input.autocomplete") {
		if kid.style != nil || kid.props != nil {
			return "", true, g.errorf(kid.at, "<option> takes text or value")
		}
		var value string
		switch {
		case len(kid.methods) == 0:
			text, err := g.text(kid)
			if err != nil {
				return "", true, err
			}
			value = text
		case len(kid.methods) == 1 && kid.methods[0].name == "value" && len(kid.children) == 0:
			value = g.expr(kid.methods[0].part)
		default:
			return "", true, g.errorf(kid.at, "<option> takes text or value")
		}
		if childParent(spec.Name) == "input.autocomplete" {
			return "", true, g.collectField(parent, kid, "", value)
		}
		return value, true, nil
	}
	combo := child == "option" && (spec.Name == "Combobox" || childParent(spec.Name) == "multiselect")
	var typ string
	switch {
	case combo:
		typ = "ComboOption"
	case child == "breakpoint" && spec.Name == "Responsive":
		typ = "Breakpoint"
	case child == "column" && spec.Name == "DataGrid":
		typ = "DataGridColumn"
	case child == "command" && childParent(spec.Name) == "commandpalette":
		typ = "PaletteCommand"
	case child == "route" && spec.Name == "NewRouter":
		typ = "Route"
	default:
		return "", false, nil
	}
	if kid.style != nil || kid.props != nil {
		return "", true, g.errorf(kid.at, "<%s> takes named fields", kid.tag)
	}
	var fields []string
	view := false
	for _, a := range kid.methods {
		field := methodName(a.name)
		if field == "Id" {
			field = "ID"
		}
		fields = append(fields, field+":"+g.expr(a.part))
		view = view || field == "View"
	}
	if typ == "Route" {
		var nested []string
		views := kid.children[:0]
		for _, c := range kid.children {
			if c.nestedRoute {
				nested = append(nested, c.code)
			} else {
				views = append(views, c)
			}
		}
		kid.children = views
		if len(nested) > 0 {
			fields = append(fields, "Children:[]"+giodeName+".Route{"+strings.Join(nested, ",")+"}")
			if len(views) == 0 {
				view = true
			}
		}
	}
	lazy := typ == "Breakpoint" || typ == "Route"
	if combo && len(kid.children) > 0 {
		for _, a := range kid.methods {
			if strings.EqualFold(a.name, "label") {
				return "", true, g.errorf(a.part.at, "<option> takes label or text, not both")
			}
		}
		label, err := g.text(kid)
		if err != nil {
			return "", true, err
		}
		fields = append(fields, "Label:"+label)
	} else if len(kid.children) > 0 {
		if !lazy || view || len(kid.children) != 1 || kid.children[0].kind == spreadPart {
			return "", true, g.errorf(kid.at, "unexpected child in <%s>", kid.tag)
		}
		args, err := g.kids(kid)
		if err != nil {
			return "", true, err
		}
		fields = append(fields, "View:func() "+giodeName+".Element{return "+args[0]+"}")
	} else if lazy && !view {
		return "", true, g.errorf(kid.at, "<%s> needs a child or view={fn}", kid.tag)
	}
	g.usedGiode = true
	record := giodeName + "." + typ + "{" + strings.Join(fields, ",") + "}"
	if typ == "DataGridColumn" || combo {
		return "", true, g.collectField(parent, kid, "", record)
	}
	return record, true, nil
}

// collectField accumulates children that together supply one constructor
// argument (a record or a slice). An empty name is an ordered slice entry.
func (g *gen) collectField(parent, child *node, name, code string) error {
	for _, f := range parent.fields {
		if name != "" && name == f.name {
			return g.errorf(child.at, "duplicate <%s> in <%s>", child.tag, parent.tag)
		}
	}
	parent.fields = append(parent.fields, namedAttribute{name, part{kind: exprPart, at: child.at, code: code}})
	return nil
}

func (g *gen) assembledField(n *node) error {
	spec, _, _ := g.catalogTag(n.tag, n.at)
	name, typ := "config", giodeName+".AppShellConfig"
	switch spec.Name {
	case "Combobox", "MultiSelect", "PillsInput", "TagsInput", "ComboboxPopover":
		name, typ = "options", "[]"+giodeName+".ComboOption"
	case "DataGrid":
		name, typ = "columns", "[]"+giodeName+".DataGridColumn"
	case "Input.AutoComplete", "native.Select", "native.SegmentedControl", "native.ios.SegmentedControl":
		name, typ = "options", "[]string"
	}
	var values []string
	for _, field := range n.fields {
		code := field.part.code
		if field.name != "" {
			code = field.name + ":" + code
		}
		values = append(values, code)
	}
	if childParent(spec.Name) != "input.autocomplete" {
		g.usedGiode = true
	}
	for _, a := range n.methods {
		if strings.EqualFold(a.name, name) {
			return g.errorf(a.part.at, "<%s> accepts %s or child tags, not both", n.tag, name)
		}
	}
	code := typ + "{" + strings.Join(values, ",") + "}"
	if spec.Name == "Combobox" || (childParent(spec.Name) == "multiselect" && spec.Name != "ComboboxPopover") {
		n.childCalls = append(n.childCalls, ".Options("+code+"...)")
		return nil
	}
	n.methods = append(n.methods, namedAttribute{name, part{kind: exprPart, at: n.fields[0].part.at, code: code}})
	return nil
}

// panelChild gives a slide, step or list item one layout slot even when
// the caller supplies several children or a spread.
func (g *gen) panelChild(parent, kid *node, name string) (string, bool, error) {
	g.usedGiode = true
	if kid.props != nil {
		return "", true, g.errorf(kid.at, "<%s> takes named attributes", kid.tag)
	}
	st := giodeName + ".Styles{}"
	if kid.style != nil {
		var err error
		st, err = g.style(*kid.style)
		if err != nil {
			return "", true, err
		}
	}
	var label string
	for _, a := range kid.methods {
		if !strings.EqualFold(a.name, "label") || label != "" || strings.EqualFold(kid.tag, "slide") || name == "List" {
			return "", true, g.errorf(a.part.at, "unexpected %s in <%s>", a.name, kid.tag)
		}
		label = giodeName + ".Text(" + g.expr(a.part) + ")"
	}
	if name == "DataList" {
		if label == "" {
			return "", true, g.errorf(kid.at, "<item> needs a label in <dataList>")
		}
		parent.children = append(parent.children, part{kind: elemPart, at: kid.at, code: label})
	} else if label != "" {
		kid.children = append([]part{{kind: elemPart, at: kid.at, code: label}}, kid.children...)
	}
	kids, err := g.kids(kid)
	if err != nil {
		return "", true, err
	}
	return giodeName + ".Stack(" + strings.Join(append([]string{st}, kids...), ", ") + ")", true, nil
}
