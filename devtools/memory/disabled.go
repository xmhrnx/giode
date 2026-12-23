//go:build !giode_memory

package memory

// Enabled is true in a giode memory build.
const Enabled = false

func record(string, int64) {}

// Snapshot returns the current named measurements, if enabled.
func Snapshot() []Variable { return nil }
