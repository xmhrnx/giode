package input

import (
	"strings"
	"testing"
	"time"
)

func BenchmarkHistoryTyping(b *testing.B) {
	before := strings.Repeat("語 abc ", 4096)
	after := before + "é"
	now := time.Now()
	var h history
	h.note(before, 0, 0, now)
	b.ReportAllocs()
	for b.Loop() {
		h.note(after, 0, 0, now)
		h.note(before, 0, 0, now)
	}
}

func TestHistoryDropsDiscardedText(t *testing.T) {
	var h history
	now := time.Now()
	for _, v := range []string{"one", "two", "three", "four"} {
		h.note(v, 0, 0, now)
	}
	h.idx = 0
	h.note("another branch", 0, 0, now)
	for _, v := range h.states[len(h.states):cap(h.states)] {
		if v.text != "" {
			t.Fatal("redo retained", v.text)
		}
	}
	h.reset()
	if h.states != nil {
		t.Fatal("reset retained old history")
	}
}

func TestClassifyUnicode(t *testing.T) {
	for _, tt := range []struct {
		before, after string
		kind, pos     int
		letter        rune
	}{
		{"é猫", "èé猫", 1, 0, 'è'},
		{"🙂a", "🙂語a", 1, 1, '語'},
		{"a😊🙂", "a🙂", 2, 1, '😊'},
		{"a", "a\u2003", 1, 1, '\u2003'},
		{"a", "語", 0, 0, 0},
		{"xx", "", 0, 0, 0},
		{"", "", 0, 0, 0},
	} {
		k, pos, r := classify(tt.before, tt.after)
		if k != tt.kind || pos != tt.pos || r != tt.letter {
			t.Errorf("%q to %q got %d, %d, %q", tt.before, tt.after, k, pos, r)
		}
	}
}
