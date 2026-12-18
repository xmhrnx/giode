package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/scanner"
	"go/token"
	"maps"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/styles"
)

// CodeHighlight tokenizes Go source while preserving whitespace and comments.
func CodeHighlight(source string, st ...Styles) Element {
	var lex scanner.Scanner
	fs := token.NewFileSet()
	f := fs.AddFile("", -1, len(source))
	lex.Init(f, []byte(source), func(token.Position, string) {}, scanner.ScanComments)
	var spans []RichTextSpan
	start := 0
	for {
		pos, tok, lit := lex.Scan()
		if tok == token.EOF {
			break
		}
		var col string
		switch {
		case tok == token.COMMENT:
			col = "theme.muted"
		case tok.IsKeyword():
			col = "theme.primary"
		case tok == token.STRING || tok == token.CHAR:
			col = "theme.success"
		case tok.IsLiteral():
			col = "theme.chart3"
		default:
			continue
		}
		i := f.Offset(pos)
		end := min(len(source), i+len(lit))
		if i > start {
			spans = append(spans, Span(source[start:i]))
		}
		spans = append(spans, Span(source[i:end], Styles{Color: col}))
		start = end
	}
	if start < len(source) {
		spans = append(spans, Span(source[start:]))
	}
	return RichText(styles.Merge(Styles{FontFamily: "Go Mono", FontSize: 13}, st...), spans...).Selectable(true)
}

// JsonViewer presents expandable objects and arrays, preserving numeric precision.
func JsonViewer(source string, st ...Styles) Element {
	if !json.Valid([]byte(source)) {
		return Text("Invalid JSON", Styles{Color: "theme.danger"})
	}
	d := json.NewDecoder(strings.NewReader(source))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return Text(err.Error())
	}
	return Paper(styles.Merge(Styles{Width: -1}, st...), jsonBranch("root", v, true))
}

func jsonBranch(name string, v any, open bool) Element {
	var count int
	switch value := v.(type) {
	case []any:
		count = len(value)
	case map[string]any:
		count = len(value)
	default:
		b, _ := json.Marshal(v)
		return Row(Styles{Gap: 8}, Text(name, Styles{FontWeight: "medium"}), Code(string(b)))
	}
	var body Element
	a := Accordion().Item(fmt.Sprintf("%s (%d)", name, count), func() Element {
		if body != nil {
			return body
		}
		var children []Element
		switch values := v.(type) {
		case []any:
			for i, val := range values {
				children = append(children, jsonBranch(fmt.Sprint(i), val, false))
			}
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(values)) {
				children = append(children, jsonBranch(k, values[k], false))
			}
		}
		body = Stack(Styles{Padding: Inset{Left: 12}, Gap: 5}, children...)
		return body
	})
	a.SetExpanded(0, open)
	return a
}

// Diff compares two documents by line. Large replacements use a bounded
// prefix and suffix comparison to avoid allocating a quadratic table.
func Diff(before, after string, st ...Styles) Element {
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	var rows []Element
	add := func(prefix, s, c string) {
		style := Styles{FontFamily: "Go Mono", Width: -1, Padding: SymmetricInset(6, 2)}
		if c != "" {
			style.Background = Mix(c, "theme.surface", .13)
			style.Color = c
		}
		rows = append(rows, Box(Styles{Background: style.Background, Width: -1}, Text(prefix+s, style)))
	}
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		add("  ", a[0], "")
		a = a[1:]
		b = b[1:]
	}
	end := 0
	for end < min(len(a), len(b)) && a[len(a)-1-end] == b[len(b)-1-end] {
		end++
	}
	tail := a[len(a)-end:]
	a = a[:len(a)-end]
	b = b[:len(b)-end]
	width := len(b) + 1
	var table []int
	if len(a)+1 <= 1000000/width {
		table = make([]int, (len(a)+1)*width)
		for i := len(a) - 1; i >= 0; i-- {
			for j := len(b) - 1; j >= 0; j-- {
				k := i*width + j
				if a[i] == b[j] {
					table[k] = 1 + table[k+width+1]
				} else {
					table[k] = max(table[k+width], table[k+1])
				}
			}
		}
	}
	for i, j := 0, 0; i < len(a) || j < len(b); {
		k := i*width + j
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			add("  ", a[i], "")
			i++
			j++
		case i < len(a) && (j == len(b) || table == nil || table[k+width] >= table[k+1]):
			add("- ", a[i], "theme.danger")
			i++
		default:
			add("+ ", b[j], "theme.success")
			j++
		}
	}
	for _, s := range tail {
		add("  ", s, "")
	}
	return Stack(styles.Merge(Styles{Width: -1}, st...), rows...)
}

func prettyJSON(s string) string {
	var buf bytes.Buffer
	if json.Indent(&buf, []byte(s), "", "  ") != nil {
		return s
	}
	return buf.String()
}
