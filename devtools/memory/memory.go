// Package memory adds named size measurements to giode memory runs.
// Normal builds discard these measurements. Arguments still evaluate, so
// pass an existing size rather than computing an expensive one at every call.
package memory

import "unsafe"

// Variable is the last reported byte count for a name and the reporting site.
type Variable struct {
	Name, Function, File string
	Line                 int
	Bytes                int64
}

// TrackBytes records the latest size for a stable, process-wide name. Use
// zero to remove it. The name and size are saved in exported heap profiles.
// Use fixed labels, never secrets or one label per item.
func TrackBytes(name string, bytes int64) {
	if Enabled {
		record(name, bytes)
	}
}

// TrackSlice records the backing capacity visible from s, in bytes. It
// never keeps the slice alive. It excludes data behind pointers, allocator
// padding and any prefix before s. Slices sharing storage can overlap.
func TrackSlice[S ~[]E, E any](name string, s S) {
	if Enabled {
		var element E
		record(name, int64(cap(s))*int64(unsafe.Sizeof(element)))
	}
}
