package devtools

import (
	"fmt"
	"go/token"
	"go/types"
)

// The interpreter creates unnamed Go types at runtime. Instantiate the real
// dependency with those same types, without importing any application code.
// Check constraints again because stripping a name can also remove methods.
func (p *program) bindLocalTypes(i *instance, origin types.Type) error {
	m := nativeTypes{program: p, visiting: make(map[*types.Named]bool)}
	for n, arg := range i.args {
		i.args[n] = m.convert(arg)
		if m.err != nil {
			return m.err
		}
	}
	_, err := types.Instantiate(nil, origin, i.args, true)
	return err
}

type nativeTypes struct {
	*program
	visiting map[*types.Named]bool
	err      error
	nodes    int
}

func (m *nativeTypes) convert(t types.Type) types.Type {
	if m.err != nil {
		return t
	}
	// Bound expansion of nested structs with repeated subtrees.
	m.nodes++
	if m.nodes > 4096 {
		m.err = fmt.Errorf("app type is too large to expand in a native binding")
		return t
	}
	switch x := types.Unalias(t).(type) {
	case *types.Basic:
		return x
	case *types.Named:
		obj := x.Obj()
		if obj.Pkg() == nil {
			return x
		}
		if m.packages[obj.Pkg().Path()] != nil {
			if m.visiting[x] {
				m.err = fmt.Errorf("recursive app type %s cannot be represented in the native host", x)
				return t
			}
			m.visiting[x] = true
			result := m.convert(x.Underlying())
			delete(m.visiting, x)
			return result
		}
		if !obj.Exported() {
			m.err = fmt.Errorf("private dependency type %s is inaccessible to the native host", x)
			return t
		}
		if x.TypeArgs().Len() == 0 {
			return x
		}
		args := make([]types.Type, x.TypeArgs().Len())
		for n := range args {
			args[n] = m.convert(x.TypeArgs().At(n))
		}
		if m.err == nil {
			var result types.Type
			result, m.err = types.Instantiate(nil, x.Origin(), args, true)
			if m.err == nil {
				return result
			}
		}
	case *types.Pointer:
		return types.NewPointer(m.convert(x.Elem()))
	case *types.Slice:
		return types.NewSlice(m.convert(x.Elem()))
	case *types.Array:
		return types.NewArray(m.convert(x.Elem()), x.Len())
	case *types.Map:
		return types.NewMap(m.convert(x.Key()), m.convert(x.Elem()))
	case *types.Chan:
		return types.NewChan(x.Dir(), m.convert(x.Elem()))
	case *types.Signature:
		return types.NewSignatureType(nil, nil, nil, m.tuple(x.Params()), m.tuple(x.Results()), x.Variadic())
	case *types.Struct:
		return m.structure(x)
	case *types.Interface:
		if x.Empty() {
			return x
		}
		m.err = fmt.Errorf("app interface %s requires an interpreter adapter", t)
	default:
		m.err = fmt.Errorf("cannot represent %s in the native host", t)
	}
	return t
}

func (m *nativeTypes) tuple(t *types.Tuple) *types.Tuple {
	var vars []*types.Var
	for v := range t.Variables() {
		vars = append(vars, types.NewVar(token.NoPos, nil, "", m.convert(v.Type())))
	}
	return types.NewTuple(vars...)
}

func (m *nativeTypes) structure(s *types.Struct) types.Type {
	fields := make([]*types.Var, s.NumFields())
	tags := make([]string, s.NumFields())
	names := make(map[string]bool)
	for n := range s.NumFields() {
		f := s.Field(n)
		// Match Yaegi's exportName and reflect.StructOf field layout.
		name := f.Name()
		if !f.Exported() {
			name = "X" + name
		}
		if names[name] {
			m.err = fmt.Errorf("duplicate VM field %s", name)
			return s
		}
		names[name] = true
		typ := m.convert(f.Type())
		if m.err != nil {
			return s
		}
		embedded := f.Embedded() && len(fields) == 1 && types.NewMethodSet(typ).Len() == 0
		if embedded && !types.Identical(typ, f.Type()) {
			m.err = fmt.Errorf("cannot represent embedded app field %s in the native host", name)
			return s
		}
		fields[n] = types.NewField(token.NoPos, nil, name, typ, embedded)
		tags[n] = s.Tag(n)
	}
	return types.NewStruct(fields, tags)
}
