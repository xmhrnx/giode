package heapview

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

func size(n int64) string {
	v := float64(n)
	for _, u := range []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"} {
		if v > -1024 && v < 1024 {
			if u == "B" {
				return fmt.Sprintf("%d B", n)
			}
			return fmt.Sprintf("%.1f %s", v, u)
		}
		v /= 1024
	}
	return fmt.Sprintf("%.1f EiB", v)
}
func delta(n int64) string {
	if n > 0 {
		return "+" + size(n)
	}
	return size(n)
}

func plain(v string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, v)
}

func (s Site) Location() string {
	if s.File == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", plain(s.File), s.Line)
}

func (r Report) Text(w io.Writer, top int, stacks bool) {
	fmt.Fprintf(w, "\n%s  Sampled live %s", r.At.Local().Format("15:04:05"), size(r.Live))
	if r.Compared {
		fmt.Fprintf(w, "  ·  Change %s", delta(r.Growth))
	}
	if r.Resident > 0 {
		fmt.Fprintf(w, "  ·  Process RAM %s", size(r.Resident))
	}
	if r.GoMemory != 0 {
		fmt.Fprintf(w, "  ·  Heap %s  ·  Go memory %s", size(int64(r.Heap)), size(int64(r.GoMemory)))
	}
	fmt.Fprintln(w)
	if len(r.Measurements) > 0 {
		fmt.Fprintln(w, "\n   Reported       Growth  Variable  ·  Last update")
		for _, v := range r.Measurements[:min(top, len(r.Measurements))] {
			diff := "—"
			if r.Compared {
				diff = delta(v.Growth)
			}
			fmt.Fprintf(w, "%11s  %11s  %s  ·  %s  %s:%d\n", size(v.Bytes), diff, plain(v.Name), plain(v.Function), plain(v.File), v.Line)
		}
	}
	fmt.Fprintf(w, "\n%11s  %11s  %11s  %8s  Function  ·  Assignment hint  ·  Source\n", "Live", "Growth", "Allocated", "Objects")
	for _, row := range r.Rows[:min(top, len(r.Rows))] {
		diff := "—"
		if r.Compared {
			diff = delta(row.Growth)
		}
		name := plain(row.Function)
		if row.Target != "" {
			name += "  →  " + row.Target
		}
		fmt.Fprintf(w, "%11s  %11s  %11s  %8d  %s  %s\n", size(row.Live), diff, size(row.Alloc), row.Objects, name, row.Location())
		if stacks {
			for _, frame := range row.Stack {
				fmt.Fprintf(w, "    %s  %s\n", plain(frame.Function), frame.Location())
			}
		}
	}
	if len(r.Rows) == 0 {
		fmt.Fprintln(w, "No matching heap samples. Try a longer run or a smaller -rate.")
	}
}
