package gox

import (
	"strconv"
	"strings"
)

// Only a namespace imported from Giode's web package denotes HTML. A
// component named Button or a different package named web remains ordinary GOX.
func (g *gen) htmlTag(tag string) (string, string, bool) {
	head, name, ok := strings.Cut(tag, ".")
	if !ok || strings.Contains(name, ".") {
		return "", "", false
	}
	alias := g.catalogImports().web
	return alias, strings.ToLower(name), alias != "" && strings.EqualFold(alias, head)
}

func (g *gen) htmlElement(n *node, alias, tag string) (string, error) {
	if n.props != nil {
		return "", g.errorf(n.at, "use named HTML attributes on <%s>", n.tag)
	}
	attrs := []string{}
	if tag == "island" {
		tag = "div"
		attrs = append(attrs, `"data-island":true`)
	}
	for _, a := range n.methods {
		attrs = append(attrs, strconv.Quote(a.name)+":"+g.expr(a.part))
	}
	if n.style != nil {
		value := g.expr(*n.style)
		if n.style.sugar {
			var err error
			value, err = g.style(*n.style)
			if err != nil {
				return "", err
			}
		}
		attrs = append(attrs, `"style":`+value)
	}
	args := []string{strconv.Quote(tag), "map[string]any{" + strings.Join(attrs, ",") + "}"}
	for _, kid := range n.children {
		if kid.kind == textPart {
			args = append(args, strconv.Quote(kid.code))
		} else {
			args = append(args, g.expr(kid))
		}
	}
	return alias + ".Tag(" + strings.Join(args, ",") + ")", nil
}
