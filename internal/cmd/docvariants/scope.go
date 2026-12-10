package main

import (
	"go/ast"
	"go/token"
	"strings"
)

// A short tag can resolve to a local name instead of the framework. Keep the
// source's package qualification when changing the spelling would shadow it.
func (s snippet) hasLocalTag(tag string, pos token.Pos) bool {
	for name, obj := range s.file.Scope.Objects {
		if strings.EqualFold(name, tag) && callable(obj) {
			return true
		}
	}
	found := false
	ast.Inspect(s.file, func(node ast.Node) bool {
		if found || node == nil || node.Pos() > pos || node.End() < pos {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncDecl:
			found = fieldsBind(n.Recv, tag) || fieldsBind(n.Type.Params, tag) || fieldsBind(n.Type.Results, tag)
		case *ast.FuncLit:
			found = fieldsBind(n.Type.Params, tag) || fieldsBind(n.Type.Results, tag)
		case *ast.BlockStmt:
			found = statementsBind(n.List, tag, pos)
		case *ast.CaseClause:
			found = statementsBind(n.Body, tag, pos)
		case *ast.CommClause:
			found = binds(n.Comm, tag, pos) || statementsBind(n.Body, tag, pos)
		case *ast.IfStmt:
			found = binds(n.Init, tag, pos)
		case *ast.ForStmt:
			found = binds(n.Init, tag, pos)
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE && n.Body.Pos() < pos {
				found = identifier(n.Key, tag) || identifier(n.Value, tag)
			}
		case *ast.SwitchStmt:
			found = binds(n.Init, tag, pos)
		case *ast.TypeSwitchStmt:
			found = binds(n.Init, tag, pos) || binds(n.Assign, tag, pos)
		}
		return !found
	})
	return found
}

func callable(obj *ast.Object) bool {
	switch d := obj.Decl.(type) {
	case *ast.FuncDecl:
		return d.Type.Results != nil
	case *ast.ValueSpec:
		if _, ok := d.Type.(*ast.FuncType); ok {
			return true
		}
		for i, name := range d.Names {
			if name.Name != obj.Name || i >= len(d.Values) {
				continue
			}
			switch d.Values[i].(type) {
			case *ast.Ident, *ast.FuncLit, *ast.SelectorExpr:
				return true
			}
		}
	}
	return false
}

func fieldsBind(fields *ast.FieldList, tag string) bool {
	if fields == nil {
		return false
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			if name.Name == tag {
				return true
			}
		}
	}
	return false
}

func statementsBind(list []ast.Stmt, tag string, pos token.Pos) bool {
	for _, st := range list {
		if st.Pos() > pos {
			break
		}
		if binds(st, tag, pos) {
			return true
		}
	}
	return false
}

func binds(st ast.Stmt, tag string, pos token.Pos) bool {
	if st == nil || st.End() >= pos {
		return false
	}
	switch n := st.(type) {
	case *ast.AssignStmt:
		if n.Tok == token.DEFINE {
			for _, lhs := range n.Lhs {
				if identifier(lhs, tag) {
					return true
				}
			}
		}
	case *ast.DeclStmt:
		decl, ok := n.Decl.(*ast.GenDecl)
		if !ok {
			return false
		}
		for _, spec := range decl.Specs {
			switch spec := spec.(type) {
			case *ast.TypeSpec:
				if spec.Name.Name == tag {
					return true
				}
			case *ast.ValueSpec:
				for _, name := range spec.Names {
					if name.Name == tag {
						return true
					}
				}
			}
		}
	}
	return false
}

func identifier(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == name
}
