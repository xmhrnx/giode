// Package native embeds system controls in Giode layouts. Import it only
// when native widgets are needed. Call component methods on the Giode UI
// goroutine, including from event callbacks.
package native

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

const (
	// FallbackGiode uses the corresponding Giode control when available.
	FallbackGiode app.NativeFallback = iota
	// FallbackHidden reserves the slot without drawing a replacement.
	FallbackHidden
	// FallbackError reports the failure through OnError or the app logger.
	FallbackError
)

// ErrDetached indicates that a view has no live native object.
var ErrDetached = errors.New("native: view is no longer mounted")

// Bounds describes the full frame and the visible portion in window pixels.
type Bounds struct {
	Frame, Clip image.Rectangle
	Scale       float32
}

// Host provides access to the parent window while the widget is mounted.
type Host struct{ host platform.Host }

// Run executes f on the window thread. The parent handle is borrowed.
func (h Host) Run(f func(parent uintptr)) {
	h.host.RunOnWindow(func() { f(h.host.NativeHandle()) })
}

// Post queues a callback on the Giode UI goroutine.
func (h Host) Post(f func()) { h.host.Post(f) }

// Widget embeds a custom native child. Giode calls its methods on the
// Giode goroutine. Use Host.Run for operations on the native window.
// Supply the same widget pointer across frames.
type Widget interface {
	Mount(Host) error
	Update(Bounds)
	SetVisible(bool)
	Unmount()
}

// View refers to one mounted control. It becomes invalid on removal.
type View struct{ slot *slot }

// WithHandle borrows the platform object for the duration of f on its
// owning thread. Do not store the handle or call back into Giode synchronously.
func (v View) WithHandle(f func(uintptr)) error {
	if v.slot == nil || v.slot.driver == nil {
		return ErrDetached
	}
	return v.slot.driver.handle(f)
}

// Focus requests native keyboard focus.
func (v View) Focus() error {
	if v.slot == nil || v.slot.driver == nil {
		return ErrDetached
	}
	return v.slot.driver.focus()
}

// Control is a Giode element with a typed value and change callback.
type Control[T any] struct {
	*ui.BoxElement
	n      *node
	decode func(string) (T, error)
}

type propertiesState struct {
	Kind, Label, Placeholder, Value, AccessibilityLabel, Accent string
	Options                                                     []string
	Disabled, Dark                                              bool
	FontSize                                                    float32
}

type node struct {
	props         propertiesState
	key, target   string
	widget        Widget
	fallback      ui.Element
	mounted       func(View)
	unmounted     func()
	click         func()
	change        func(string) error
	failed        func(error)
	hidden, focus bool
}

func newControl[T any](kind string, decode func(string) (T, error), st []ui.Styles) *Control[T] {
	n := &node{props: propertiesState{Kind: kind}}
	c := &Control[T]{n: n, decode: decode}
	s := styles.Merge(ui.Styles{}, st...)
	n.hidden = s.Visibility == properties.VisibilityHidden
	n.props.FontSize = float32(s.FontSize)
	n.props.Accent = s.Color
	w, h := 180, 36
	switch kind {
	case "button", "checkbox", "switch":
		w = 120
	case "textarea":
		w, h = 240, 100
	case "progress":
		h = 16
	case "calendar":
		w, h = 280, 220
	case "floating":
		w, h = 56, 56
	case "map", "pdf", "video", "camera", "custom":
		w, h = 320, 240
	}
	if s.Width == 0 && s.FlexGrow == 0 {
		s.Width = properties.Width(w)
	}
	if s.Height == 0 {
		s.Height = properties.Height(h)
	}
	c.BoxElement = elements.Box(s, elements.Raw(n.layout))
	return c
}

// Key preserves the same system object across changes in sibling order.
func (c *Control[T]) Key(k string) *Control[T]      { c.n.key = k; return c }
func (c *Control[T]) Label(text string) *Control[T] { c.n.props.Label = text; return c }
func (c *Control[T]) AccessibilityLabel(text string) *Control[T] {
	c.n.props.AccessibilityLabel = text
	return c
}
func (c *Control[T]) Disabled(v bool) *Control[T]       { c.n.props.Disabled = v; return c }
func (c *Control[T]) Hidden(v bool) *Control[T]         { c.n.hidden = v; return c }
func (c *Control[T]) AutoFocus(v bool) *Control[T]      { c.n.focus = v; return c }
func (c *Control[T]) Fallback(v ui.Element) *Control[T] { c.n.fallback = v; return c }
func (c *Control[T]) OnMount(f func(View)) *Control[T]  { c.n.mounted = f; return c }
func (c *Control[T]) OnUnmount(f func()) *Control[T]    { c.n.unmounted = f; return c }
func (c *Control[T]) OnError(f func(error)) *Control[T] { c.n.failed = f; return c }
func (c *Control[T]) OnClick(f func()) *Control[T]      { c.n.click = f; return c }
func (c *Control[T]) OnChange(f func(T)) *Control[T] {
	c.n.change = func(value string) error {
		if f == nil || c.decode == nil {
			return nil
		}
		v, err := c.decode(value)
		if err == nil {
			f(v)
		}
		return err
	}
	return c
}

// Value changes the displayed value without firing OnChange.
func (c *Control[T]) Value(value T) *Control[T] {
	var text string
	switch v := any(value).(type) {
	case time.Time:
		if !v.IsZero() {
			text = v.Format(time.DateOnly)
		}
	case ui.TimeOfDay:
		text = fmt.Sprintf("%02d:%02d", v.Hour, v.Minute)
	case float32:
		if math.IsNaN(float64(v)) {
			v = 0
		}
		text = strconv.FormatFloat(float64(max(0, min(1, v))), 'f', -1, 32)
	default:
		text = fmt.Sprint(value)
	}
	c.n.props.Value = text
	return c
}

func (c *Control[T]) Checked(on bool) *Control[T] { c.n.props.Value = strconv.FormatBool(on); return c }
func (c *Control[T]) Options(options []string) *Control[T] {
	c.n.props.Options = slices.Clone(options)
	return c
}

// OnPlatform restricts this control to one GOOS and enables fallback elsewhere.
func (c *Control[T]) OnPlatform(os string) *Control[T] { c.n.target = os; return c }

// New hosts a custom widget. In GOX use <native.View widget={widget} />.
func New(w Widget, st ...ui.Styles) *Control[struct{}] {
	c := newControl[struct{}]("custom", nil, st)
	c.n.widget = w
	return c
}

// Button creates a system push button with a text label.
func Button(label string, st ...ui.Styles) *Control[struct{}] {
	return newControl[struct{}]("button", nil, st).Label(label)
}

func textField(kind, placeholder string, st []ui.Styles) *Control[string] {
	c := newControl(kind, func(s string) (string, error) { return s, nil }, st)
	c.n.props.Placeholder = placeholder
	return c
}

// TextInput creates a single-line field.
func TextInput(placeholder string, st ...ui.Styles) *Control[string] {
	return textField("text", placeholder, st)
}

// PasswordInput creates a field with obscured text.
func PasswordInput(placeholder string, st ...ui.Styles) *Control[string] {
	return textField("password", placeholder, st)
}

// SearchField creates a search field or a single-line edit control.
func SearchField(placeholder string, st ...ui.Styles) *Control[string] {
	return textField("search", placeholder, st)
}

// TextArea creates a multiline editor.
func TextArea(placeholder string, st ...ui.Styles) *Control[string] {
	return textField("textarea", placeholder, st)
}

// Checkbox creates a labeled boolean control.
func Checkbox(label string, st ...ui.Styles) *Control[bool] {
	return newControl("checkbox", strconv.ParseBool, st).Label(label).Checked(false)
}

// Switch creates a two-state control.
func Switch(st ...ui.Styles) *Control[bool] {
	return newControl("switch", strconv.ParseBool, st).Checked(false)
}

func fraction(s string) (float32, error) { v, err := strconv.ParseFloat(s, 32); return float32(v), err }

// Slider selects a fraction between zero and one.
func Slider(st ...ui.Styles) *Control[float32] { return newControl("slider", fraction, st).Value(0) }

// Progress displays a fraction between zero and one.
func Progress(value float32, st ...ui.Styles) *Control[float32] {
	return newControl("progress", fraction, st).Value(value)
}

// Select selects an option by zero-based index.
func Select(options []string, st ...ui.Styles) *Control[int] {
	return newControl("select", strconv.Atoi, st).Options(options).Value(0)
}

func date(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation(time.DateOnly, s, time.Local)
}

// DatePicker selects a day in local time.
func DatePicker(st ...ui.Styles) *Control[time.Time] { return newControl("date", date, st) }

// TimePicker selects the hour and minute.
func TimePicker(st ...ui.Styles) *Control[ui.TimeOfDay] {
	return newControl("time", func(s string) (ui.TimeOfDay, error) {
		if s == "" {
			return ui.TimeOfDay{}, nil
		}
		t, err := time.Parse("15:04", s)
		return ui.TimeOfDay{Hour: t.Hour(), Minute: t.Minute()}, err
	}, st)
}

// Calendar displays a calendar day.
func Calendar(st ...ui.Styles) *Control[time.Time] { return newControl("calendar", date, st) }

// SegmentedControl selects a segment by zero-based index.
func SegmentedControl(options []string, st ...ui.Styles) *Control[int] {
	return newControl("segments", strconv.Atoi, st).Options(options).Value(0)
}

// FloatingActionButton creates a circular push button on Android.
func FloatingActionButton(label string, st ...ui.Styles) *Control[struct{}] {
	return newControl[struct{}]("floating", nil, st).Label(label)
}

// Map centers a system map on the supplied coordinates in degrees.
func Map(latitude, longitude float64, st ...ui.Styles) *Control[string] {
	return textField("map", "", st).Value(fmt.Sprintf("%f,%f", latitude, longitude))
}

// PDF displays a document URL using a platform document viewer.
func PDF(url string, st ...ui.Styles) *Control[string] { return textField("pdf", "", st).Value(url) }

// Video displays a media URL with system playback controls.
func Video(url string, st ...ui.Styles) *Control[string] {
	return textField("video", "", st).Value(url)
}

// Camera shows a preview when the application already has camera permission.
func Camera(st ...ui.Styles) *Control[struct{}] { return newControl[struct{}]("camera", nil, st) }
