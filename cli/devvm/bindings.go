package devvm

import (
	"cmp"
	"maps"
	"reflect"
	"strings"

	"github.com/traefik/yaegi/interp"
	"github.com/xmhrnx/giode/v2"
)

// Keep keyed callbacks local to their interpreter. A failed replacement
// must not inherit or evict anything from the running view or DevTools.
func sessionSymbols(symbols interp.Exports) interp.Exports {
	type key struct{ scope, id any }
	var cache *giode.KeyedCache[key, reflect.Value]
	result := maps.Clone(symbols)
	for _, pkg := range []string{giodePath + "/giode", giodePath + "/ui/ui", giodePath + "/ui/elements/elements"} {
		var bindings map[string]reflect.Value
		for name, f := range symbols[pkg] {
			if !strings.HasPrefix(name, "Keyed__") {
				continue
			}
			if cache == nil {
				cache = giode.NewKeyedCache[key, reflect.Value]()
			}
			if bindings == nil {
				bindings = maps.Clone(symbols[pkg])
				result[pkg] = bindings
				bindings["ForgetKeyed"] = reflect.ValueOf(func(scope, id any) { cache.Delete(key{scope, id}) })
				bindings["SetKeyedRetention"] = reflect.ValueOf(func(frames int) { cache.Retain(frames) })
			}
			bindings[name] = reflect.MakeFunc(f.Type(), func(args []reflect.Value) []reflect.Value {
				k := key{args[0].Interface(), args[1].Interface()}
				if v, ok := cache.Peek(k); ok && v.Type() != f.Type().Out(0) {
					cache.Delete(k)
				}
				return []reflect.Value{cache.Get(k, func() reflect.Value { return args[2].Call(nil)[0] })}
			})
		}
	}
	return result
}

// Yaegi predates Go 1.21's ordered builtins. Use Go's own comparison and
// floating-point semantics for calls identified by the type checker.
var builtins = map[string]reflect.Value{}

func ordered[T cmp.Ordered]() {
	name := reflect.TypeFor[T]().Name()
	builtins["Min"+name] = reflect.ValueOf(func(v T, rest ...T) T {
		for _, x := range rest {
			v = min(v, x)
		}
		return v
	})
	builtins["Max"+name] = reflect.ValueOf(func(v T, rest ...T) T {
		for _, x := range rest {
			v = max(v, x)
		}
		return v
	})
}

func init() {
	ordered[int]()
	ordered[int8]()
	ordered[int16]()
	ordered[int32]()
	ordered[int64]()
	ordered[uint]()
	ordered[uint8]()
	ordered[uint16]()
	ordered[uint32]()
	ordered[uint64]()
	ordered[uintptr]()
	ordered[float32]()
	ordered[float64]()
	ordered[string]()
}

// Yaegi looks up native interface adapters under their defining package.
type treeNode struct {
	IValue       any
	WKey         func() any
	WChildren    func() []giode.TreeNode
	WHasChildren func() bool
}

func (n treeNode) Key() any                   { return n.WKey() }
func (n treeNode) Children() []giode.TreeNode { return n.WChildren() }
func (n treeNode) HasChildren() bool          { return n.WHasChildren() }
