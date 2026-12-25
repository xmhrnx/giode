//go:build giode_nogofont

package fonts

import (
	"strings"
	"testing"

	"gioui.org/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

func TestNoGoFonts(t *testing.T) {
	if Shaper() == nil || len(Collection()) != 0 {
		t.Fatalf("%d fonts registered, want none", len(Collection()))
	}
	if f := Resolve(font.Font{}); !strings.HasPrefix(string(f.Typeface), `"sans-serif"`) {
		t.Errorf("text without a font asks for %s, want the system's first", f.Typeface)
	}
	if f := Primary(Resolve(font.Font{Typeface: "Go Mono"})); f != "monospace" {
		t.Errorf("code asks for %q, want monospace", f)
	}
	if f := ForText(font.Font{Weight: font.SemiBold}, "Hello"); f.Weight != font.Bold {
		t.Errorf("semibold is %v, want bold", f.Weight)
	}
	if err := RegisterFont(File{Family: "Brand", Data: goregular.TTF}); err != nil {
		t.Fatal(err)
	}
	if len(Collection()) != 1 {
		t.Errorf("%d fonts registered, want Brand alone", len(Collection()))
	}
	if err := RegisterFont(File{Family: "Go Mono", Data: gomono.TTF}); err != nil {
		t.Fatal(err)
	}
	if f := Primary(Resolve(font.Font{Typeface: "Go Mono"})); f != "Go Mono" {
		t.Errorf("code asks for %q, want the app's Go Mono", f)
	}
}
