package devtools

import (
	"fmt"
	"go/types"
	"strings"
)

// Keep results in the interpreter, even when their type changes on reload.
// Go's OnceFunc serializes concurrent calls and replays initializer panics.
func (i instance) interpretedOnce(q types.Qualifier, prefix string) string {
	if i.name != "OnceValue" && i.name != "OnceValues" {
		return ""
	}
	once := "OnceFunc"
	if name := q(i.pkg); name != "" {
		once = name + "." + once
	}
	var decls, results, values []string
	for n, t := range i.args {
		name := fmt.Sprintf("%sResult%d", prefix, n)
		typ := types.TypeString(t, q)
		decls = append(decls, "var "+name+" "+typ)
		results = append(results, typ)
		values = append(values, name)
	}
	fn := "func() (" + strings.Join(results, ",") + ")"
	v := strings.Join(values, ",")
	return "func(" + prefix + "Init " + fn + ") " + fn + " { " + strings.Join(decls, "; ") + "; " +
		prefix + "Run := " + once + "(func(){ " + v + " = " + prefix + "Init() }); " +
		"return " + fn + " { " + prefix + "Run(); return " + v + " } }"
}
