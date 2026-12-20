package gox

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode/v2/internal/stylevalue"
)

// style={{...}}: each Name: value pair is checked against the schema,
// and a string or number value becomes the Go its field takes:
// Padding: 16 gives Padding: gox_props.UniformInset(16), Width: "50%"
// gives WidthPct: 50, Align: "middle" is an error naming the values. Dynamic
// values use the same parser when the view is built.

var number = regexp.MustCompile(`^[+-]?(\d[\d_]*(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

// entry is one Name: value pair of a style, with its offset in the
// .gox source.
type entry struct {
	key, value string
	at, valAt  int
}

// styleFields returns the Go of style={{...}}'s fields.
func (g *gen) styleFields(entries []entry) (string, error) {
	seen := make(map[string]bool, len(entries))
	var out, dynamic []string
	for _, e := range entries {
		f, ok := g.schema.Field(e.key)
		if !ok {
			msg := fmt.Sprintf("styles have no %s", e.key)
			if s := g.suggest(e.key); s != "" {
				msg += "; did you mean " + s + "?"
			}
			// A mistake in one field leaves the rest of the file's Go
			// whole, for editors; the field is left out.
			g.problems = append(g.problems, g.errorf(e.at, "%s", msg))
			continue
		}
		e.key = f.Name
		name := strings.TrimSuffix(e.key, "Pct")
		if seen[name] {
			return "", g.errorf(e.at, "%s given twice in style", e.key)
		}
		seen[name] = true
		code, err := g.styleValue(f, e)
		if err != nil {
			g.problems = append(g.problems, err)
			continue
		}
		if strings.HasPrefix(code, ".") {
			dynamic = append(dynamic, code)
		} else {
			out = append(out, g.at(e.at)+code)
		}
	}
	return giodeName + ".Styles{" + strings.Join(out, ", ") + "}" + strings.Join(dynamic, ""), nil
}

// suggest returns the field whose name is closest to name, if any is
// close.
func (g *gen) suggest(name string) string {
	best, bestD := "", 3
	for _, f := range g.schema.Fields {
		if strings.EqualFold(f.Name, name) {
			return f.Name
		}
		if d := distance(strings.ToLower(f.Name), strings.ToLower(name)); d < bestD {
			best, bestD = f.Name, d
		}
	}
	return best
}

// distance is the edit distance between a and b.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// splitStyle splits a style's code at its top-level commas into Name:
// value pairs.
func (g *gen) splitStyle(p part) ([]entry, error) {
	code := p.code
	var entries []entry
	start, depth := 0, 0
	flush := func(end int) error {
		raw := code[start:end]
		text := strings.TrimSpace(raw)
		if isEmptyGo(text) {
			return nil
		}
		at := p.at + start + strings.Index(raw, text)
		colon := topLevelColon(text)
		if colon < 0 {
			return g.errorf(at, "style={{...}} takes Name: value pairs, as in style={{Gap: 8}}")
		}
		key := strings.TrimSpace(text[:colon])
		value := strings.TrimSpace(text[colon+1:])
		if key == "" || !isIdent(key) {
			return g.errorf(at, "%q isn't a style name", key)
		}
		if value == "" {
			return g.errorf(at, "%s has no value", key)
		}
		entries = append(entries, entry{key: key, value: value, at: at, valAt: at + strings.Index(text[colon+1:], value) + colon + 1})
		return nil
	}
	for i := 0; i < len(code); i++ {
		switch c := code[i]; c {
		case '"', '\'', '`':
			j := skipQuoted(code, i)
			i = j - 1
		case '/':
			if i+1 < len(code) && code[i+1] == '/' {
				if k := strings.IndexByte(code[i:], '\n'); k >= 0 {
					i += k
				} else {
					i = len(code)
				}
			} else if i+1 < len(code) && code[i+1] == '*' {
				if k := strings.Index(code[i+2:], "*/"); k >= 0 {
					i += k + 3
				}
			}
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				if err := flush(i); err != nil {
					return nil, err
				}
				start = i + 1
			}
		}
	}
	if err := flush(len(code)); err != nil {
		return nil, err
	}
	return entries, nil
}

// skipQuoted returns the offset after the literal starting at i.
func skipQuoted(s string, i int) int {
	q := s[i]
	for j := i + 1; j < len(s); j++ {
		switch {
		case s[j] == q:
			return j + 1
		case s[j] == '\\' && q != '`':
			j++
		}
	}
	return len(s)
}

// topLevelColon returns the offset of the first : outside brackets and
// literals, or -1.
func topLevelColon(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"', '\'', '`':
			i = skipQuoted(s, i) - 1
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ':':
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func isIdent(s string) bool {
	for i, r := range s {
		if !isIdentStart(r) && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return s != ""
}

// styleValue compiles literals to typed fields. Dynamic values are resolved
// by the project at runtime when its schema supports string expressions.
func (g *gen) styleValue(f *SchemaField, e entry) (string, error) {
	str, err := strconv.Unquote(e.value)
	quoted := err == nil && e.value[0] != '\''
	if !quoted && !number.MatchString(e.value) {
		if g.schema.Version >= 2 && f.Kind != "go" && f.Kind != "color" && f.Kind != "string" {
			return fmt.Sprintf(".WithValue(%q, %s%s)", e.key, g.at(e.valAt), e.value), nil
		}
		switch f.Kind {
		case "enum", "int", "float", "color", "string", "size", "ratio":
			if f.Type != "" {
				g.usedProps = true
				return e.key + ": " + propsName + "." + f.Type + "(" + g.at(e.valAt) + e.value + ")", nil
			}
		}
		return e.key + ": " + g.at(e.valAt) + e.value, nil
	}
	takes := func() (string, error) { return "", g.errorf(e.valAt, "%s: takes %s", e.key, kindDescription(f)) }
	if !quoted {
		switch f.Kind {
		case "int", "float", "size", "ratio", "inset", "corners", "span":
			str = strings.ReplaceAll(e.value, "_", "")
		default:
			return takes()
		}
	}
	field, err := stylevalue.Parse(e.key, f.Kind, str)
	if err != nil {
		return takes()
	}
	if f.Kind == "enum" || f.Kind == "transition" {
		choice := str
		if f.Kind == "transition" {
			parts := strings.Fields(str)
			if len(parts) == 1 {
				choice = ""
			} else {
				choice = parts[1]
			}
		}
		if f.Kind == "enum" || choice != "" {
			valid := false
			for _, v := range f.Values {
				if choice == v.Value {
					valid = true
					break
				}
			}
			if !valid {
				return "", g.errorf(e.valAt, "%s: %q isn't one of %s", e.key, choice, valueList(f))
			}
		}
	}
	if f.Kind == "image" {
		return fmt.Sprintf(".WithValue(%q, %q)", e.key, field.Value), nil
	}
	prefix := field.Name + ": "
	switch value := field.Value.(type) {
	case string:
		return prefix + strconv.Quote(value), nil
	case int, float64:
		if g.schema.Version < 2 && field.Name != e.key {
			if n := value.(float64); n != float64(int(n)) || n < 0 {
				return takes()
			}
		}
		return prefix + fmt.Sprint(value), nil
	case [4]int:
		g.usedProps = true
		a, b, c, d := value[0], value[1], value[2], value[3]
		same := a == b && b == c && c == d
		if f.Kind == "corners" {
			if same {
				return fmt.Sprintf("%s%s.UniformCorners(%d)", prefix, propsName, a), nil
			}
			return fmt.Sprintf("%s%s.Corners{TopLeft: %d, TopRight: %d, BottomRight: %d, BottomLeft: %d}", prefix, propsName, a, b, c, d), nil
		}
		if same && a == 0 {
			return prefix + propsName + ".NoInset", nil
		}
		if same {
			return fmt.Sprintf("%s%s.UniformInset(%d)", prefix, propsName, a), nil
		}
		return fmt.Sprintf("%s%s.Inset{Top: %d, Right: %d, Bottom: %d, Left: %d}", prefix, propsName, a, b, c, d), nil
	case stylevalue.Members:
		g.usedProps = true
		if f.Kind == "span" {
			if value[0].Value == 0 {
				return fmt.Sprintf("%s%s.Span(%d)", prefix, propsName, value[1].Value), nil
			}
			return fmt.Sprintf("%s%s.Cell(%d, %d)", prefix, propsName, value[0].Value, value[1].Value), nil
		}
		var members []string
		for _, m := range value {
			members = append(members, fmt.Sprintf("%s: %#v", m.Name, m.Value))
		}
		return prefix + propsName + "." + f.Type + "{" + strings.Join(members, ", ") + "}", nil
	case stylevalue.Gradient:
		g.usedProps = true
		args := []string{fmt.Sprint(value.Angle)}
		for _, color := range value.Colors {
			args = append(args, strconv.Quote(color))
		}
		return prefix + propsName + ".Linear(" + strings.Join(args, ", ") + ")", nil
	}
	return takes()
}

// valueList lists an enum's values for messages: "start", "center" or
// "end".
func valueList(f *SchemaField) string {
	q := make([]string, len(f.Values))
	for i, v := range f.Values {
		q[i] = strconv.Quote(v.Value)
	}
	if len(q) < 2 {
		return strings.Join(q, "")
	}
	return strings.Join(q[:len(q)-1], ", ") + " or " + q[len(q)-1]
}

// Takes says what the field takes: "a whole number", or the enum's
// values.
func (f *SchemaField) Takes() string { return kindDescription(f) }

// kindDescription says what a field takes, for messages.
func kindDescription(f *SchemaField) string {
	switch f.Kind {
	case "enum":
		return valueList(f)
	case "int":
		return "a whole number"
	case "float":
		return "a number"
	case "color":
		return `a color: "#1e88e5" or "theme.primary"`
	case "string":
		return "a string"
	case "size":
		return `a whole number, "fill" or a percentage, "50%"`
	case "ratio":
		return `a number or "width/height", "16/9"`
	case "inset":
		return `a number, or "top right bottom left" (1 to 4 numbers, as CSS)`
	case "corners":
		return `a number, or "topLeft topRight bottomRight bottomLeft" (1 to 4 numbers)`
	case "shadow":
		return `"x y blur color" or "x y blur spread color"`
	case "span":
		return `a start, "span n" or "start / span n"`
	case "transition":
		return `"200ms" or "200ms ease-out"`
	case "transform":
		return `"rotate(45)", "scale(1.2)", "translate(4, 8)" and the like`
	case "scrollbar":
		return `"hidden", "auto" or settings such as "8 thumbColor=theme.primary"`
	case "image":
		return "a registered image name"
	case "gradient":
		return `"angle, color, color..."`
	}
	return "a Go expression"
}
