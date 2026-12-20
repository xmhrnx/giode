// Command stylesschema writes ui/styles/schema.json: every field of
// styles.Styles with its documentation, the kind of value it takes and,
// for fields with a set of values (Align, Position, ...), those values.
// The giode CLI reads it to turn style={{...}} in .gox files into Go and
// to check the values; editor extensions can read it for completions.
// It ships with each Giode version, so both follow the project's.
//
// Run it from the repository root: go run ./internal/cmd/stylesschema
// (go generate ./ runs it).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Schema is the file's content.
type Schema struct {
	// Version changes when the format does.
	Version int     `json:"version"`
	Fields  []Field `json:"fields"`
	// Kinds describes each kind of value.
	Kinds map[string]string `json:"kinds"`
}

// Field is one field of styles.Styles.
type Field struct {
	Name string `json:"name"`
	Doc  string `json:"doc,omitempty"`
	// Type is the field's type in package properties.
	Type string `json:"type"`
	// Kind is a key of Schema.Kinds.
	Kind string `json:"kind"`
	// Values are an enum field's values, or a transition's easings.
	Values []Value `json:"values,omitempty"`
}

// Value is one of an enum's values.
type Value struct {
	Value string `json:"value"`
	Doc   string `json:"doc,omitempty"`
}

// kinds describes the kinds of values .gox styles take. Every kind also
// takes any Go expression of the field's type.
var kinds = map[string]string{
	"enum":       `one of the values, as a string: "center"`,
	"int":        "a whole number or numeric string, in dp for lengths",
	"float":      "a number or numeric string, e.g. 0.5",
	"color":      `a color: "#1e88e5", "#1e88e580" with alpha, or a theme token, "theme.primary"`,
	"string":     "a string",
	"size":       `a length (200 or "200dp"), "fill" or a percentage such as "33.5%"`,
	"ratio":      `a number, or "width/height": "16/9"`,
	"inset":      `a number for every side: 16; or CSS's shorthand, "8 16" (vertical, horizontal), "8 16 4" (top, horizontal, bottom), "8 16 4 0" (top, right, bottom, left); 0 for none at all`,
	"corners":    `a number for every corner: 8; or "8 8 0 0" (top left, top right, bottom right, bottom left)`,
	"shadow":     `"x y blur color" or "x y blur spread color": "0 8 24 #0000002a"`,
	"span":       `a column or row to start at: 2; "span 3"; or "2 / span 3"`,
	"transition": `a duration and an optional easing: "200ms", "200ms ease-out"`,
	"transform":  `"rotate(45)", "scale(1.2)", "scale(1, 2)", "translate(4, 8)", "translateX(4)", "translateY(8)", separated by spaces`,
	"gradient":   `"angle, color, color...": "90, theme.primary, #00000000"`,
	"image":      "a registered image name or none",
	"scrollbar":  "hidden, auto, or width and optional settings such as 8 thumbColor=theme.primary auto-hide",
}

// structKinds are the kinds of fields whose type isn't a plain value.
var structKinds = map[string]string{
	"Inset": "inset", "Padding": "inset", "Margin": "inset",
	"Corners": "corners", "BoxShadow": "shadow", "GridSpan": "span",
	"Transition": "transition", "Transform": "transform",
	"BackgroundGradient": "gradient", "BackgroundImage": "image", "ScrollBar": "scrollbar",
	"Background": "color", "BorderColor": "color", "Color": "color",
	"FontFamily": "string", "GridTracks": "string",
	"Width": "size", "Height": "size", "AspectRatio": "ratio",
}

func main() {
	b, err := Generate(filepath.Join("ui", "styles"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "stylesschema:", err)
		os.Exit(1)
	}
	// The CLI uses a built-in copy when no project module is available.
	for _, out := range []string{filepath.Join("ui", "styles", "schema.json"), filepath.Join("cli", "internal", "gox", "schema.json")} {
		if old, err := os.ReadFile(out); err == nil && bytes.Equal(old, b) {
			continue
		}
		if err := os.WriteFile(out, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "stylesschema:", err)
			os.Exit(1)
		}
	}
}

// Generate returns the schema of the styles package in dir, as indented
// JSON.
func Generate(dir string) ([]byte, error) {
	fset := token.NewFileSet()
	props, err := parseDir(fset, filepath.Join(dir, "properties"))
	if err != nil {
		return nil, err
	}
	styles, err := parser.ParseFile(fset, filepath.Join(dir, "styles.go"), nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	// The properties package's types and their underlying types, and the
	// constants of each type.
	underlying := map[string]string{}
	consts := map[string][]Value{}
	for _, f := range props {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range g.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					underlying[s.Name.Name] = typeString(s.Type)
				case *ast.ValueSpec:
					if g.Tok != token.CONST || s.Type == nil || len(s.Values) != len(s.Names) {
						continue
					}
					typ := typeString(s.Type)
					for _, v := range s.Values {
						lit, ok := v.(*ast.BasicLit)
						if !ok || lit.Kind != token.STRING {
							continue
						}
						val, err := strconv.Unquote(lit.Value)
						if err != nil || val == "" {
							continue
						}
						doc := s.Doc.Text()
						if doc == "" && len(g.Specs) == 1 {
							doc = g.Doc.Text()
						}
						consts[typ] = append(consts[typ], Value{Value: val, Doc: oneLine(doc)})
					}
				}
			}
		}
	}
	var st *ast.StructType
	ast.Inspect(styles, func(n ast.Node) bool {
		if ts, ok := n.(*ast.TypeSpec); ok && ts.Name.Name == "Styles" {
			st, _ = ts.Type.(*ast.StructType)
		}
		return st == nil
	})
	if st == nil {
		return nil, fmt.Errorf("no Styles struct in %s", dir)
	}
	s := Schema{Version: 2, Kinds: kinds}
	prevDoc, prevEnd := "", 0
	for _, f := range st.Fields.List {
		full := typeString(f.Type)
		typ, ok := strings.CutPrefix(full, "properties.")
		if !ok {
			return nil, fmt.Errorf("styles.%s: type %s isn't in package properties", f.Names[0].Name, full)
		}
		doc := oneLine(f.Doc.Text())
		if doc == "" && fset.Position(f.Pos()).Line == prevEnd+1 {
			// The next of a group under one comment.
			doc = prevDoc
		}
		prevDoc, prevEnd = doc, fset.Position(f.End()).Line
		for _, name := range f.Names {
			fd := Field{Name: name.Name, Doc: doc, Type: typ}
			var enum string
			fd.Kind, enum = kindOf(name.Name, typ, underlying, consts)
			switch fd.Kind {
			case "enum":
				fd.Values = consts[enum]
				if fd.Name == "FontWeight" {
					for weight := 100; weight <= 900; weight += 100 {
						fd.Values = append(fd.Values, Value{Value: strconv.Itoa(weight)})
					}
				}
			case "transition":
				fd.Values = consts["Easing"]
			}
			if fd.Kind == "" {
				return nil, fmt.Errorf("styles.%s: no kind for type %s; add it to structKinds", name.Name, typ)
			}
			s.Fields = append(s.Fields, fd)
		}
	}
	b, err := json.MarshalIndent(s, "", "\t")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// kindOf returns the kind of value a field of type typ takes, and for
// an enum the type its constants have.
func kindOf(field, typ string, underlying map[string]string, consts map[string][]Value) (string, string) {
	if k, ok := structKinds[field]; ok {
		return k, ""
	}
	// Follow aliases and named types to constants or a basic type.
	for range 5 {
		if k, ok := structKinds[typ]; ok {
			return k, ""
		}
		if len(consts[typ]) > 0 {
			return "enum", typ
		}
		u, ok := underlying[typ]
		if !ok {
			break
		}
		typ = u
	}
	switch typ {
	case "int":
		return "int", ""
	case "float32", "float64", "unit.Sp", "unit.Dp":
		return "float", ""
	case "string":
		return "string", ""
	}
	return "", ""
}

func parseDir(fset *token.FileSet, dir string) ([]*ast.File, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var files []*ast.File
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

func typeString(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return typeString(e.X) + "." + e.Sel.Name
	case *ast.StarExpr:
		return typeString(e.X)
	case *ast.StructType:
		return "struct"
	}
	return ""
}

// oneLine joins a doc comment's lines.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
