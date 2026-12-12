// Package devtools adds call timing and the GOX inspector to a development
// build's temporary Go overlay. It never edits the project's sources.
package devtools

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
)

const profilePath = "github.com/xmhrnx/giode/v2/devtools/profile"

// Instrument uses offsets in the original bytes so cgo comments, build tags,
// //line directives from GOX and the user's formatting survive unchanged.
func Instrument(root, path, pkg string, src []byte) ([]byte, error) {
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, path, src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	alias := "__giodeProfile"
	for bytes.Contains(src, []byte(alias)) {
		alias += "_"
	}
	var out bytes.Buffer
	cursor := 0
	insert := func(pos token.Pos, code string) {
		offset := fs.PositionFor(pos, false).Offset
		out.Write(src[cursor:offset])
		out.WriteString(code)
		cursor = offset
	}
	closures := 0
	enclosing := "init"
	var enclosingEnd token.Pos
	ast.Inspect(file, func(node ast.Node) bool {
		var body *ast.BlockStmt
		var name string
		switch fn := node.(type) {
		case *ast.FuncDecl:
			// Compiler-only declarations and functions that cannot grow the stack
			// cannot safely call the recorder.
			if fn.Body == nil {
				return false
			}
			if fn.Doc != nil {
				for _, c := range fn.Doc.List {
					if c.Text == "//go:nosplit" || c.Text == "//go:nowritebarrierrec" {
						return false
					}
				}
			}
			body = fn.Body
			name = fn.Name.Name
			if fn.Recv != nil {
				recv := fn.Recv.List[0].Type
				name = "(" + astReceiver(recv) + ")." + name
			}
			enclosing = name
			closures = 0
			enclosingEnd = fn.End()
		case *ast.GenDecl:
			if fn.Pos() > enclosingEnd {
				enclosing = "init"
			}
			return true
		case *ast.FuncLit:
			closures++
			name = fmt.Sprintf("%s.func%d", enclosing, closures)
			body = fn.Body
		default:
			return true
		}
		if cursor == 0 {
			insert(file.Name.End(), fmt.Sprintf("; import %s %q", alias, profilePath))
		}
		pos := fs.Position(node.Pos())
		source := pos.Filename
		if rel, e := filepath.Rel(root, source); e == nil && filepath.IsLocal(rel) {
			source = rel
		}
		location := fmt.Sprintf("%s:%d", filepath.ToSlash(source), pos.Line)
		code := fmt.Sprintf("defer %s.Enter(%q,%q).Leave();", alias, pkg+"."+name, location)
		end := body.Lbrace + 1
		// A statement on the same line still needs its original column in diagnostics.
		p := fs.Position(end)
		if p.Column > 0 {
			code += fmt.Sprintf("/*line :%d:%d*/", p.Line, p.Column)
		}
		insert(end, code)
		return true
	})
	if cursor == 0 {
		return nil, nil
	}
	out.Write(src[cursor:])
	return out.Bytes(), nil
}

func astReceiver(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.StarExpr:
		return "*" + astReceiver(x.X)
	case *ast.Ident:
		return x.Name
	case *ast.IndexExpr:
		return astReceiver(x.X)
	case *ast.IndexListExpr:
		return astReceiver(x.X)
	case *ast.ParenExpr:
		return astReceiver(x.X)
	}
	return "?"
}
