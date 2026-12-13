package devtools

import (
	"fmt"
	"go/ast"
	"go/types"
	"strconv"
	"strings"
)

const builtinPath = "giode.dev/builtin/builtin"

// Yaegi loads slices, maps and cmp as Go source. Use a separate import
// path for native functions so neither package shadows the other.
func bindingPath(pkg *types.Package) string {
	switch pkg.Path() {
	case "slices", "maps", "cmp":
		return builtinPath
	}
	return pkg.Path() + "/" + pkg.Name()
}

// Call Yaegi's bundled Go implementations with fully specified type
// arguments. A typed wrapper also supports function values and avoids
// Yaegi reusing a result slot in expressions like !Equal(...) || !Equal(...).
func (p *program) interpretedSlice(i instance, t types.Type, q types.Qualifier, prefix string) string {
	switch i.name {
	case "Clip", "Clone", "Equal", "EqualFunc", "CompareFunc", "Index", "IndexFunc",
		"Contains", "ContainsFunc", "Grow", "Reverse":
	case "Delete", "DeleteFunc", "Compact", "CompactFunc":
		p.needsSliceClear = true
	default:
		// Other functions need builtins or source absent from Yaegi.
		return ""
	}

	call := i.specialization(q)
	if name := q(i.pkg); name != "" {
		call = name + "." + call
	}
	return typedCall(t.(*types.Signature), q, prefix, call)
}

// Restore the app's declared result type. Without it, e.g. cmp.Or(x, y)
// can return an anonymous struct with no interpreted methods.
func typedCall(sig *types.Signature, q types.Qualifier, prefix, call string) string {
	var params, args []string
	for param := range sig.Params().Variables() {
		arg := prefix + strconv.Itoa(len(args))
		typ := types.TypeString(param.Type(), q)
		if sig.Variadic() && len(args) == sig.Params().Len()-1 {
			typ = "..." + types.TypeString(param.Type().(*types.Slice).Elem(), q)
			params = append(params, arg+" "+typ)
			args = append(args, arg+"...")
		} else {
			params = append(params, arg+" "+typ)
			args = append(args, arg)
		}
	}
	var result string
	if sig.Results().Len() != 0 {
		result = types.TypeString(sig.Results().At(0).Type(), q)
		call = "return " + call
	}
	return "func(" + strings.Join(params, ",") + ") " + result + " { " + call + "(" + strings.Join(args, ",") + ") }"
}

// A type inferred from another file's return value may have no import
// here. Introduce that import only in the in-memory copy of this file.
func fileQualifier(pkg string, tree *ast.File, prefix string, edits *[]edit) types.Qualifier {
	names := make(map[string]string)
	for _, spec := range tree.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if spec.Name == nil {
			names[path] = ""
		} else {
			names[path] = spec.Name.Name
		}
	}
	return func(other *types.Package) string {
		if other.Path() == pkg {
			return ""
		}
		if name, ok := names[other.Path()]; ok && name != "_" {
			switch name {
			case ".":
				return ""
			case "":
				return other.Name()
			}
			return name
		}
		name := fmt.Sprintf("%sType%d", prefix, len(*edits))
		names[other.Path()] = name
		at := tree.Name.End()
		*edits = append(*edits, edit{at, at, "; import " + name + " " + strconv.Quote(other.Path())})
		return name
	}
}
