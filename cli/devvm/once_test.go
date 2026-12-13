package devvm

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
)

func TestOnceReload(t *testing.T) {
	export, err := exec.CommandContext(t.Context(), "go", "list", "-export", "-f", "{{.Export}}", "sync").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module demo-app\n")
	write(t, filepath.Join(dir, "main.gox"), `package main
import (
 "github.com/xmhrnx/giode/v2"
 records "demo-app/internal/ig"
 "fmt"
 s "sync"
)

func main() {
 if records.Calls != 0 { panic("eager initialization") }
 results := make(chan *records.Item,8)
 for i:=0;i<8;i++ {go func(){results<-records.Load()}()}
 first:=<-results
 for i:=1;i<8;i++ {if <-results != first {panic("different values")}}
 if records.Calls != 1 {panic("duplicate initialization")}

 makePair := s.OnceValues[*records.Item,error]
 pair := makePair(func() (*records.Item,error) {return first,nil})
 v,err:=pair()
 if v!=first || err!=nil {panic("wrong pair")}

 calls:=0
 fail:=s.OnceValue(func()*records.Item{calls++;panic("oops")})
 for i:=0;i<2;i++ {
  func(){
   defer func(){if fmt.Sprint(recover())!="oops" {panic("panic value changed")}}()
   fail()
  }()
 }
 if calls!=1 {panic("retried initializer")}
 giode.New(giode.Config{Title:v.Label}).Run(func()giode.Element{return <text>Ready</text>})
}`)
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	m.resolver = devtools.NewResolver(map[string]string{"sync": strings.TrimSpace(string(export))})
	for _, label := range []string{"First", "Second"} {
		write(t, filepath.Join(dir, "internal/ig/items.go"), `package ig
import "sync"
type Item struct { Label string; `+label+` int }
var Calls int
var Load = sync.OnceValue(func() *Item {Calls++; return &Item{Label:"`+label+`"}})
`)
		snapshot, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		w, err := m.load(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(w.stop)
		if w.cfg.Title != label || w.view() == nil {
			t.Fatalf("title %q, want %q", w.cfg.Title, label)
		}
	}
}
