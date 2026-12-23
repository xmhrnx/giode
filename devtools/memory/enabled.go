//go:build giode_memory

package memory

import (
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// Enabled is true in a giode memory build.
const Enabled = true

var variables = struct {
	sync.Mutex
	values map[string]Variable
}{values: make(map[string]Variable)}

func record(name string, bytes int64) {
	if name == "" || len(name) > 256 {
		return
	}
	variables.Lock()
	defer variables.Unlock()
	if bytes <= 0 {
		delete(variables.values, name)
		return
	}
	// Keep an accidental stream of dynamic names from growing the profiler.
	if _, ok := variables.values[name]; !ok {
		if len(variables.values) >= 1024 {
			return
		}
		name = strings.Clone(name)
	} else {
		name = variables.values[name].Name
	}
	var pcs [1]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	site, _ := frames.Next()
	variables.values[name] = Variable{Name: name, Function: site.Function, File: site.File, Line: site.Line, Bytes: bytes}
}

// Snapshot returns the current named measurements, if enabled.
func Snapshot() []Variable {
	variables.Lock()
	defer variables.Unlock()
	return slices.Collect(maps.Values(variables.values))
}
