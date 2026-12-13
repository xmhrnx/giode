package devvm

import "testing"

// BenchmarkStarterReload excludes host startup, filesystem polling and GPU
// submission. Each iteration evaluates the app and builds its first tree.
func BenchmarkStarterReload(b *testing.B) {
	src := starter(b)
	files, err := src.scan()
	if err != nil {
		b.Fatal(err)
	}
	m := testMachine(src)
	b.ReportAllocs()
	for b.Loop() {
		w, err := m.load(files)
		if err != nil {
			b.Fatal(err)
		}
		if w.view() == nil {
			b.Fatal("missing view")
		}
		w.stop()
	}
}
