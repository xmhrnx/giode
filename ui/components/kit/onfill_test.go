package kit

import "testing"

func TestOnFill(t *testing.T) {
	for fill, want := range map[string]string{
		"theme.primary": "theme.onprimary",
		"#001122":       "white",
		"#ffffee":       "black",
		"transparent":   "theme.text",
	} {
		t.Run(fill, func(t *testing.T) {
			if got := OnFill(fill); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
