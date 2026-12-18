package gox

import "strings"

const nativePath = giodePath + "/native"

func nativeConstructor(name, signature, methods string) Constructor {
	const common = "Key OnPlatform Disabled Hidden AutoFocus AccessibilityLabel Fallback OnMount OnUnmount OnError"
	return constructor("native."+name, signature, "", common+" "+methods, "")
}

// nativeTag recognizes namespaces only when they are unbound or imported
// from the framework. A local component package named native wins.
func (g *gen) nativeTag(prefix, rest string, at int) (Constructor, string, bool) {
	scope := g.catalogImports()
	path := scope.imports[strings.ToLower(prefix)]
	switch {
	case path == nativePath:
	case strings.HasPrefix(path, nativePath+"/"):
		rest = strings.TrimPrefix(path, nativePath+"/") + "." + rest
	case path == "" && strings.EqualFold(prefix, "native"):
		if g.localComponent(prefix, true) {
			return Constructor{}, "", false
		}
	default:
		return Constructor{}, "", false
	}
	c, ok := LookupConstructor("native." + rest)
	if !ok || g.shadowed(at) {
		return Constructor{}, "", false
	}
	module, _ := nativeTarget(c.Name)
	return c, g.nativeAlias(module), true
}

func nativeTarget(name string) (string, string) {
	target := strings.TrimPrefix(name, "native.")
	if target == "View" {
		return nativePath, "New"
	}
	if sub, member, ok := strings.Cut(target, "."); ok {
		return nativePath + "/" + sub, member
	}
	return nativePath, target
}

func (g *gen) nativeAlias(module string) string {
	if alias := g.catalogImports().native[module]; alias != "" {
		return alias
	}
	return "gox_native" + strings.ReplaceAll(strings.TrimPrefix(module, nativePath), "/", "_")
}

func (g *gen) nativeCall(c Constructor) string {
	module, member := nativeTarget(c.Name)
	alias := g.nativeAlias(module)
	if g.catalogImports().native[module] == "" {
		if g.nativeImports == nil {
			g.nativeImports = make(map[string]string)
		}
		g.nativeImports[module] = alias
	}
	return alias + "." + member
}
