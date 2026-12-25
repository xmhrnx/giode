package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/xmhrnx/giode/v2/cli/internal/config"
)

// TestFonts builds a program embedding a font with fonts.files set, and
// checks that it gets the packed copy.
func TestFonts(t *testing.T) {
	cache := t.TempDir()
	for _, k := range []string{"XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, cache)
	}
	// The Go build cache stays where it was.
	out, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOCACHE", strings.TrimSpace(string(out)))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "off")

	dir := t.TempDir()
	write := func(name, s string) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/app\n\ngo 1.24\n")
	write("fonts/Brand.ttf", string(goregular.TTF))
	write("main.go", `package main

import (
	"embed"
	_ "embed"
	"fmt"
)

//go:embed fonts/Brand.ttf
var brand []byte

//go:embed fonts/*.ttf
var all embed.FS

func main() {
	b, err := all.ReadFile("fonts/Brand.ttf")
	fmt.Println(string(brand[:4]), string(b[:4]), len(brand) < 40000, err)
}
`)
	load := func(fonts string) (*config.Config, error) {
		write("giode.toml", "[app]\nname = \"App\"\nid = \"com.example.app\"\n\n[fonts]\n"+fonts)
		return config.Load(filepath.Join(dir, "giode.toml"))
	}

	c, err := load("files = [\"fonts/*.ttf\"]\ncharacters = [\"latin\"]\n")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // packed, then from the cache
		cleanup, err := targetOverlay(c, "desktop", nil)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "run", ".")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		cleanup()
		if got := strings.TrimSpace(string(out)); err != nil || got != "wOFF wOFF true <nil>" {
			t.Errorf("the app embeds %q (%v)", got, err)
		}
	}
	if os.Getenv("GOFLAGS") != "" {
		t.Error("GOFLAGS wasn't restored")
	}
	if b, err := os.ReadFile(filepath.Join(dir, "fonts/Brand.ttf")); err != nil || string(b) != string(goregular.TTF) {
		t.Errorf("the project's font changed (%v)", err)
	}

	for fonts, want := range map[string]string{
		"files = [\"nope/*.ttf\"]":                                  "no file matches",
		"files = [\"main.go\"]":                                     "main.go",
		"files = [\"fonts/*.ttf\"]\ncharacters = [\"U+E000-E010\"]": "none of the characters",
	} {
		c, err := load(fonts)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := targetOverlay(c, "desktop", nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", fonts, err, want)
		}
	}
	for _, bad := range []string{"characters = [\"latin\"]", "files = [\"a.ttf\"]\ncharacters = [\"klingon\"]"} {
		if _, err := load(bad); err == nil || !strings.Contains(err.Error(), "fonts.characters") {
			t.Errorf("%s: %v", bad, err)
		}
	}

	c, err = load("go = false")
	if err != nil {
		t.Fatal(err)
	}
	if c.App.Tags != "giode_nogofont" {
		t.Errorf("tags %q without the Go fonts", c.App.Tags)
	}
}
