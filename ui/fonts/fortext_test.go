package fonts

import (
	"testing"

	"gioui.org/font"
)

func TestForText(t *testing.T) {
	needsGoFonts(t)
	UseGofont()
	SetDefaultFont("")
	if f := ForText(font.Font{Weight: font.SemiBold}, "آبان"); f.Weight != font.Bold {
		t.Errorf("semibold Persian = %v", f.Weight)
	}
	if f := ForText(font.Font{Weight: font.Medium}, "日本語"); f.Weight != font.Normal {
		t.Errorf("medium Japanese = %v", f.Weight)
	}
	if f := ForText(font.Font{Weight: font.SemiBold}, "November"); f.Weight != font.SemiBold {
		t.Errorf("semibold Latin = %v", f.Weight)
	}
}

func TestResolveReusesFamilyLists(t *testing.T) {
	UseGofont()
	defer SetDefaultFont("")
	for _, name := range []font.Typeface{"", "Go Mono", "Editor"} {
		f := font.Font{Typeface: name}
		Resolve(f)
		if allocs := testing.AllocsPerRun(100, func() { Resolve(f) }); allocs != 0 {
			t.Errorf("Resolve(%q) allocated %v times", name, allocs)
		}
	}
	SetDefaultFont("Editor")
	if got := Primary(Resolve(font.Font{})); got != "Editor" {
		t.Errorf("default family after change = %q", got)
	}
	for i := range 200 {
		Resolve(font.Font{Typeface: font.Typeface(string(rune(1000 + i)))})
	}
	if len(familyLists) > maxFamilyLists {
		t.Errorf("unbounded family cache: %d", len(familyLists))
	}
}
