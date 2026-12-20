// Package stylevalue parses style strings for the GOX compiler and runtime.
// Keep this package independent of Gio so the CLI can cross-compile without it.
package stylevalue

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Field is a typed value or one member of a composite style property.
type Field struct {
	Name  string
	Value any
}

type Members []Field
type Gradient struct {
	Angle  float64
	Colors []string
}

// ZeroPercent distinguishes an explicit zero from an unset style.
const ZeroPercent = -1

func length(s string) string {
	for _, suffix := range []string{"dp", "px"} {
		if v, ok := strings.CutSuffix(s, suffix); ok {
			return v
		}
	}
	return s
}

func integer(s string) (int, bool) {
	v, err := strconv.Atoi(s)
	return v, err == nil
}

func decimal(s string) (float64, bool) {
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) && math.Abs(n) <= math.MaxFloat32
}

// Parse returns the target field as well as its value. For instance,
// Width "50%" sets WidthPct rather than Width.
func Parse(name, kind, raw string) (Field, error) {
	s := strings.TrimSpace(raw)
	key := name
	var v any
	var ok bool
	switch kind {
	case "enum", "color", "string":
		v, ok = raw, true
	case "image":
		v, ok = s, s != ""
	case "size":
		if s == "fill" {
			v, ok = -1, true
			break
		}
		if pct, found := strings.CutSuffix(s, "%"); found {
			key += "Pct"
			v, ok = percent(pct)
		} else {
			v, ok = integer(length(s))
		}
	case "int":
		switch name {
		case "FlexGrow", "ZIndex", "MaxLines", "TabWidth":
		default:
			s = length(s)
		}
		v, ok = integer(s)
	case "float":
		switch name {
		case "WidthPct", "HeightPct":
			if p, found := strings.CutSuffix(s, "%"); found {
				v, ok = percent(p)
				break
			}
		case "Opacity":
			if p, found := strings.CutSuffix(s, "%"); found {
				n, valid := decimal(p)
				v, ok = n/100, valid && n >= 0 && n <= 100
				break
			}
		case "FontSize", "LetterSpacing", "LineHeight":
			s = strings.TrimSuffix(length(s), "sp")
		}
		if v == nil {
			v, ok = decimal(s)
		}
	case "ratio":
		w, h, ratio := strings.Cut(s, "/")
		if !ratio {
			v, ok = decimal(s)
			break
		}
		a, x := decimal(strings.TrimSpace(w))
		b, y := decimal(strings.TrimSpace(h))
		v, ok = a/b, x && y && b != 0 && math.Abs(a/b) <= math.MaxFloat32
	case "inset", "corners":
		v, ok = sides(s)
	case "shadow":
		v, ok = shadow(s)
	case "span":
		v, ok = span(s)
	case "transition":
		parts := strings.Fields(s)
		if len(parts) < 1 || len(parts) > 2 {
			break
		}
		d, err := time.ParseDuration(parts[0])
		if err != nil {
			break
		}
		fields := Members{{"Duration", int64(d)}}
		if len(parts) == 2 {
			fields = append(fields, Field{"Easing", parts[1]})
		}
		v, ok = fields, true
	case "transform":
		v, ok = transform(s)
	case "gradient":
		v, ok = gradient(s)
	case "scrollbar":
		v, ok = scrollbar(s)
	}
	if !ok {
		return Field{}, fmt.Errorf("invalid %s value %q", name, raw)
	}
	return Field{key, v}, nil
}

func percent(s string) (float64, bool) {
	n, ok := decimal(strings.TrimSpace(s))
	if !ok || n < 0 {
		return 0, false
	}
	if n == 0 {
		return ZeroPercent, true
	}
	return n, true
}

func sides(s string) ([4]int, bool) {
	var values [4]int
	parts := strings.Fields(s)
	if len(parts) < 1 || len(parts) > 4 {
		return values, false
	}
	for i, p := range parts {
		n, ok := integer(length(p))
		if !ok {
			return values, false
		}
		values[i] = n
	}
	if len(parts) < 2 {
		values[1] = values[0]
	}
	if len(parts) < 3 {
		values[2] = values[0]
	}
	if len(parts) < 4 {
		values[3] = values[1]
	}
	return values, true
}

func shadow(s string) (Members, bool) {
	parts := strings.Fields(s)
	if len(parts) < 4 {
		return nil, false
	}
	values := Members{{"X", 0}, {"Y", 0}, {"Blur", 0}, {"Spread", 0}}
	i := 0
	for ; i < 4 && i < len(parts); i++ {
		n, ok := integer(length(parts[i]))
		if !ok {
			break
		}
		values[i].Value = n
	}
	if i < 3 || i >= len(parts) {
		return nil, false
	}
	return append(values, Field{"Color", strings.Join(parts[i:], " ")}), true
}

func span(s string) (Members, bool) {
	parts := strings.Fields(strings.ReplaceAll(s, "/", " / "))
	var start, count int
	var ok bool
	switch {
	case len(parts) == 1:
		start, ok = integer(parts[0])
		count = 1
	case len(parts) == 2 && parts[0] == "span":
		count, ok = integer(parts[1])
	case len(parts) == 4 && parts[1] == "/" && parts[2] == "span":
		start, ok = integer(parts[0])
		if !ok {
			return nil, false
		}
		count, ok = integer(parts[3])
	}
	return Members{{"Start", start}, {"Span", count}}, ok
}

var transformFn = regexp.MustCompile(`^\s*(rotate|scale|scaleX|scaleY|translate|translateX|translateY)\(([^)]*)\)`)

func transform(s string) (Members, bool) {
	var fields Members
	seen := map[string]bool{}
	for strings.TrimSpace(s) != "" {
		m := transformFn.FindStringSubmatch(s)
		if m == nil {
			return nil, false
		}
		s = s[len(m[0]):]
		name := strings.ToUpper(m[1][:1]) + m[1][1:]
		args := strings.Split(m[2], ",")
		if len(args) > 1 && (len(args) != 2 || (name != "Scale" && name != "Translate")) {
			return nil, false
		}
		if name == "Translate" && len(args) != 2 {
			return nil, false
		}
		for i, arg := range args {
			key := name
			if len(args) == 2 {
				key += []string{"X", "Y"}[i]
			}
			if seen[key] {
				return nil, false
			}
			seen[key] = true
			value := strings.TrimSpace(arg)
			var v any
			var ok bool
			if strings.HasPrefix(key, "Translate") {
				v, ok = integer(length(value))
			} else {
				if key == "Rotate" {
					value = strings.TrimSuffix(value, "deg")
				}
				v, ok = decimal(value)
			}
			if !ok {
				return nil, false
			}
			fields = append(fields, Field{key, v})
		}
	}
	return fields, len(fields) > 0
}

func gradient(s string) (Gradient, bool) {
	if strings.HasPrefix(s, "linear-gradient(") && strings.HasSuffix(s, ")") {
		s = s[len("linear-gradient(") : len(s)-1]
	}
	angle, rest, found := strings.Cut(s, ",")
	n, ok := decimal(strings.TrimSuffix(strings.TrimSpace(angle), "deg"))
	if !found || !ok {
		return Gradient{}, false
	}
	g := Gradient{Angle: n}
	start, depth := 0, 0
	for i, c := range rest + "," {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return Gradient{}, false
			}
		case ',':
			if depth != 0 {
				continue
			}
			color := strings.TrimSpace(rest[start:i])
			if color == "" {
				return Gradient{}, false
			}
			g.Colors = append(g.Colors, color)
			start = i + 1
		}
	}
	return g, depth == 0 && len(g.Colors) >= 2
}

func scrollbar(s string) (Members, bool) {
	switch s {
	case "none", "hidden":
		return Members{{"Hidden", true}}, true
	case "auto", "auto-hide":
		return Members{{"AutoHide", true}}, true
	}
	var fields Members
	seen := map[string]bool{}
	for _, token := range strings.Fields(s) {
		key, value, named := strings.Cut(token, "=")
		if !named {
			switch key {
			case "auto", "auto-hide":
				key, value = "autoHide", "true"
			case "hidden":
				key, value = "hidden", "true"
			default:
				key, value = "width", token
			}
		}
		if key == "" || value == "" {
			return nil, false
		}
		key = strings.ToUpper(key[:1]) + key[1:]
		if seen[key] {
			return nil, false
		}
		seen[key] = true
		var v any
		switch key {
		case "Width", "Radius", "MinThumbLength", "Inset", "HiddenMaxWidth":
			n, ok := integer(length(value))
			if !ok || n < 0 {
				return nil, false
			}
			v = n
		case "Hidden", "AutoHide":
			b, err := strconv.ParseBool(value)
			if err != nil {
				return nil, false
			}
			v = b
		case "ThumbColor", "TrackColor", "HiddenOn":
			v = value
		default:
			return nil, false
		}
		fields = append(fields, Field{key, v})
	}
	return fields, len(fields) != 0
}
