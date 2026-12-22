// Package inspect exposes explicitly registered state and network metadata to
// the Giode developer window. It does not record bodies, cookies or headers.
package inspect

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xmhrnx/giode/v2/ui/state"
)

type Field struct {
	Name  string
	Read  func() string
	Write func(string) error
}

var registry = struct {
	sync.Mutex
	fields map[string]*Field
	events []Event
}{fields: map[string]*Field{}}

// State registers a JSON-editable value. Release it on unmount. Register
// only model values safe to expose in development.
func State[T any](name string, s *state.State[T]) func() {
	f := &Field{Name: name, Read: func() string {
		b, err := json.Marshal(s.Get())
		if err != nil {
			return err.Error()
		}
		return string(b)
	}, Write: func(raw string) error {
		var v T
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return err
		}
		s.Set(v)
		return nil
	}}
	registry.Lock()
	registry.fields[name] = f
	registry.Unlock()
	return func() {
		registry.Lock()
		defer registry.Unlock()
		if registry.fields[name] == f {
			delete(registry.fields, name)
		}
	}
}
func Fields() []*Field {
	registry.Lock()
	defer registry.Unlock()
	out := make([]*Field, 0, len(registry.fields))
	for _, f := range registry.fields {
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b *Field) int { return strings.Compare(a.Name, b.Name) })
	return out
}

type Event struct {
	Method, Host, Status string
	Elapsed              time.Duration
	Bytes                int64
}

func record(e Event) {
	registry.Lock()
	defer registry.Unlock()
	if len(registry.events) >= 256 {
		copy(registry.events, registry.events[1:])
		registry.events = registry.events[:255]
	}
	registry.events = append(registry.events, e)
}
func Network() []Event {
	registry.Lock()
	defer registry.Unlock()
	out := slices.Clone(registry.events)
	slices.Reverse(out)
	return out
}

type Transport struct{ Base http.RoundTripper }

func (t Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	start := time.Now()
	resp, err := base.RoundTrip(req)
	e := Event{Method: req.Method, Host: req.URL.Host, Elapsed: time.Since(start), Status: "failed", Bytes: -1}
	if resp != nil {
		e.Status = fmt.Sprint(resp.StatusCode)
		e.Bytes = resp.ContentLength
	}
	record(e)
	return resp, err
}

// Socket can be assigned to realtime.Client.Trace.
func Socket(raw, direction string, binary bool, size int) {
	u, err := url.Parse(raw)
	if err != nil {
		return
	}
	kind := "text"
	if binary {
		kind = "binary"
	}
	record(Event{Method: "WS " + direction, Host: u.Host, Status: kind, Bytes: int64(size)})
}
