package styles

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"reflect"
	"strings"
	"sync"

	"github.com/xmhrnx/giode/v2/internal/stylevalue"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

//go:embed schema.json
var schemaJSON []byte

type fieldInfo struct {
	Name, Kind string
	Values     []struct{ Value string }
	index      int
}

// Decode only for dynamic values. Literal GOX styles compile to typed fields.
var fieldsByName = sync.OnceValue(func() map[string]fieldInfo {
	var schema struct{ Fields []fieldInfo }
	if err := json.Unmarshal(schemaJSON, &schema); err != nil {
		panic(err)
	}
	fields := make(map[string]fieldInfo, len(schema.Fields))
	for i, field := range schema.Fields {
		field.index = i
		fields[strings.ToLower(field.Name)] = field
	}
	return fields
})

var images sync.Map

// RegisterStyleImage binds a BackgroundImage name to a decoded image.
// Pass nil to remove the binding. String styles never open files or URLs.
func RegisterStyleImage(name string, img image.Image) {
	if img == nil {
		images.Delete(name)
		return
	}
	images.Store(name, img)
}

// ParseStyles builds a typed style from string values using the GOX rules.
// Keys may use Go names or lower camel case. It returns an error for an
// unknown property, invalid value, or unavailable image.
func ParseStyles(values map[string]string) (Styles, error) {
	var st Styles
	seen := make(map[string]bool, len(values))
	for name, value := range values {
		key := strings.ToLower(name)
		switch key {
		case "widthpct":
			key = "width"
		case "heightpct":
			key = "height"
		}
		if seen[key] {
			return Styles{}, fmt.Errorf("duplicate style %s", name)
		}
		seen[key] = true
		if err := st.SetValue(name, value); err != nil {
			return Styles{}, err
		}
	}
	return st, nil
}

// WithValue applies a runtime GOX expression. An invalid value leaves the
// style unchanged. Use SetValue or ParseStyles to handle errors explicitly.
func (s Styles) WithValue(name string, v any) Styles {
	_ = s.SetValue(name, v)
	return s
}

// SetValue sets a style field from a string or its ordinary Go value.
func (s *Styles) SetValue(name string, v any) error {
	fields := fieldsByName()
	f, ok := fields[strings.ToLower(name)]
	if !ok {
		return fmt.Errorf("unknown style %q", name)
	}
	value := reflect.ValueOf(v)
	if value.Kind() == reflect.String {
		parsed, err := stylevalue.Parse(f.Name, f.Kind, value.String())
		if err != nil {
			return err
		}
		if len(f.Values) > 0 {
			choice := value.String()
			if f.Kind == "transition" {
				choice = ""
				for _, m := range parsed.Value.(stylevalue.Members) {
					if m.Name == "Easing" {
						choice = m.Value.(string)
					}
				}
			}
			if (f.Kind == "enum" || choice != "") && !f.accepts(choice) {
				return fmt.Errorf("invalid %s value %q", name, choice)
			}
		}
		if f.Kind == "image" {
			id := parsed.Value.(string)
			if id == "none" {
				s.BackgroundImage = nil
				return nil
			}
			img, found := images.Load(id)
			if !found {
				return fmt.Errorf("unknown background image %q", id)
			}
			s.BackgroundImage = img.(image.Image)
			return nil
		}
		f = fields[strings.ToLower(parsed.Name)]
		v = parsed.Value
	}
	dst := reflect.ValueOf(s).Elem().Field(f.index)
	switch x := v.(type) {
	case [4]int:
		switch f.Kind {
		case "inset":
			i := properties.Inset{Top: x[0], Right: x[1], Bottom: x[2], Left: x[3]}
			if i == (properties.Inset{}) {
				i = properties.NoInset
			}
			dst.Set(reflect.ValueOf(i))
		case "corners":
			s.BorderRadii = properties.Corners{TopLeft: x[0], TopRight: x[1], BottomRight: x[2], BottomLeft: x[3]}
		default:
			return fmt.Errorf("invalid %s value", name)
		}
	case stylevalue.Gradient:
		if f.Kind != "gradient" {
			return fmt.Errorf("invalid %s value", name)
		}
		s.BackgroundGradient = properties.Linear(float32(x.Angle), x.Colors...)
	case stylevalue.Members:
		if dst.Kind() != reflect.Struct {
			return fmt.Errorf("invalid %s value", name)
		}
		tmp := reflect.New(dst.Type()).Elem()
		for _, member := range x {
			field := tmp.FieldByName(member.Name)
			if !field.CanSet() || !assign(field, member.Value) {
				return fmt.Errorf("invalid %s.%s value", name, member.Name)
			}
		}
		dst.Set(tmp)
	default:
		if !assign(dst, v) {
			return fmt.Errorf("invalid %s type %T", name, v)
		}
	}
	switch f.Name {
	case "Width":
		s.WidthPct = 0
	case "Height":
		s.HeightPct = 0
	case "WidthPct":
		s.Width = 0
	case "HeightPct":
		s.Height = 0
	}
	return nil
}

func (f fieldInfo) accepts(s string) bool {
	for _, v := range f.Values {
		if s == v.Value {
			return true
		}
	}
	return false
}

func assign(dst reflect.Value, v any) bool {
	if v == nil {
		if dst.Kind() != reflect.Interface && dst.Kind() != reflect.Pointer {
			return false
		}
		dst.SetZero()
		return true
	}
	src := reflect.ValueOf(v)
	if src.Type().AssignableTo(dst.Type()) {
		dst.Set(src)
		return true
	}
	if src.CanConvert(dst.Type()) && (src.Kind() == dst.Kind() || numeric(src.Kind()) && numeric(dst.Kind())) {
		dst.Set(src.Convert(dst.Type()))
		return true
	}
	return false
}

func numeric(k reflect.Kind) bool { return k >= reflect.Int && k <= reflect.Float64 }
