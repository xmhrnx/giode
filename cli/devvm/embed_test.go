package devvm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
)

func TestEmbeddedAssetsReload(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.org/app\n")
	write(t, filepath.Join(dir, "main.go"), `package main
import (
 "github.com/xmhrnx/giode/v2"
 "example.org/app/view"
)
func main(){
 giode.New(giode.Config{}).Run(view.Label)
}`)
	write(t, filepath.Join(dir, "view", "label.gox"), `package view
import (
 assets "embed"
 "fmt"
 "io"
 "io/fs"
 "github.com/xmhrnx/giode/v2"
)
var (
 //go:embed data
 //go:embed "name with spaces" data/nested/*.txt
 files assets.FS

 //go:embed "name with spaces"
 heading string

 //go:embed data/nested/value.txt
 bytes []byte
)

func init(){bytes[0]='!'}

func read(f assets.FS) string{
 dir,err:=fs.Sub(f,"data")
 if err!=nil{panic(err)}
 a,err:=fs.ReadFile(dir,"nested/value.txt")
 if err!=nil{panic(err)}
 a[0]='?'
 b,err:=f.ReadFile("data/nested/value.txt")
 if err!=nil{panic(err)}
 fd,err:=f.Open("name with spaces")
 if err!=nil{panic(err)}
 defer fd.Close()
 text,err:=io.ReadAll(fd)
 if err!=nil{panic(err)}
 entries,err:=f.ReadDir("data/nested")
 if err!=nil{panic(err)}
 return fmt.Sprintf("%s %s %s %s %d",heading,text,b,bytes,len(entries))
}
func Label() giode.Element {return <text>{read(files)}</text>}
`)
	nested := filepath.Join(dir, "view", "data", "nested")
	title := filepath.Join(dir, "view", "name with spaces")
	value := filepath.Join(nested, "value.txt")
	other := filepath.Join(nested, "other.txt")
	write(t, title, "Hello")
	write(t, value, "one")
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	load := func() *window {
		t.Helper()
		snapshot, err := src.Scan()
		if err != nil || snapshot == nil {
			t.Fatalf("scan: %v", err)
		}
		w, err := m.load(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(w.stop)
		return w
	}
	check := func(w *window, want string) {
		t.Helper()
		if got := w.view().(interface{ InlineText() string }).InlineText(); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	first := load()
	check(first, "Hello Hello one !ne 1")
	if snapshot, err := src.Scan(); err != nil || snapshot != nil {
		t.Fatalf("unchanged scan: %v", err)
	}
	write(t, other, "extra")
	check(load(), "Hello Hello one !ne 2")
	write(t, value, "changed")
	check(load(), "Hello Hello changed !hanged 2")
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	check(load(), "Hello Hello changed !hanged 1")
	if err := os.Remove(title); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Scan(); err == nil || !strings.Contains(err.Error(), "name with spaces") {
		t.Fatalf("missing asset: %v", err)
	}
	check(first, "Hello Hello one !ne 1")
	write(t, title, "Recovered")
	check(load(), "Recovered Recovered changed !hanged 1")
}
