package devvm

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Feed the real interpreter a native probe so even deferred calls from
// goroutines blocked in the old interpreter can be observed after a swap.
func TestWorkers(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.org/app\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
 "github.com/xmhrnx/giode/v2"
 "time"
 "test/probe"
)

func wait(ch chan int) {
 defer probe.Stopped("receive")
 probe.Started()
 <-ch
}

func main() {
 app := giode.New(giode.Config{})
 n := 0
 ch := make(chan int)
 go wait(ch)
 go func(){ defer probe.Stopped("send"); probe.Started(); ch2:=make(chan int); ch2<-1 }()
 go func(){ defer probe.Stopped("select"); probe.Started(); select { case <-ch: } }()
 go func(){
  defer probe.Stopped("sleep")
  app.Post(func(){ n++ })
  app.Invalidate()
  probe.Started()
  time.Sleep(time.Hour)
 }()
 go func(){ defer probe.Stopped("loop"); probe.Started(); for { time.Sleep(time.Millisecond) } }()
 app.Run(func() giode.Element { return giode.Text(probe.Label(n)) })
}`)
	src, err := newSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := src.scan()
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	started := make(chan struct{}, 5)
	stopped := make(chan string, 5)
	m.symbols["test/probe/probe"] = map[string]reflect.Value{
		"Started": reflect.ValueOf(func() { started <- struct{}{} }),
		"Stopped": reflect.ValueOf(func(name string) { stopped <- name }),
		"Label":   reflect.ValueOf(func(n int) string { return strings.Repeat("a", n) }),
	}
	for range 5 {
		w, err := m.load(files)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(w.stop)
		for range 5 {
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("background goroutine did not start")
			}
		}
		ui := &testUI{}
		w.attach(ui)
		if len(ui.queue) != 1 {
			t.Fatalf("queued posts = %d", len(ui.queue))
		}
		ui.queue[0]()
		got := w.view().(interface{ InlineText() string }).InlineText()
		if got != "a" {
			t.Fatalf("post did not reach view: %q", got)
		}
		w.Post(func() { t.Error("stale post ran") })
		w.stop()
		ui.queue[1]()
		pending := map[string]bool{"receive": true, "send": true, "select": true, "sleep": true, "loop": true}
		for len(pending) > 0 {
			select {
			case name := <-stopped:
				delete(pending, name)
			case <-time.After(2 * time.Second):
				t.Fatalf("workers retained: %v", pending)
			}
		}
	}
}

type testUI struct{ queue []func() }

func (u *testUI) Post(f func()) { u.queue = append(u.queue, f) }
func (u *testUI) Invalidate()   {}

func TestStartupFailure(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module app\n")
	write(t, filepath.Join(dir, "main.go"), "package main\nfunc main(){panic(\"oops\")}")
	if err := Run(dir, nil, nil); !errors.Is(err, ErrStartup) {
		t.Fatalf("startup=%v", err)
	}
}

func TestFailedLoadStopsWorkers(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.org/demo\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import "test/probe"

func main() {
    started := make(chan int)
    go func(){
        defer probe.Stopped()
        started <- 1
        <-started
    }()
    <-started
    panic("initialization failed")
}`)
	src, err := newSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := src.scan()
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	stopped := make(chan struct{})
	m.symbols["test/probe/probe"] = map[string]reflect.Value{
		"Stopped": reflect.ValueOf(func() { close(stopped) }),
	}
	if _, err := m.load(files); err == nil || !strings.Contains(err.Error(), "initialization failed") {
		t.Fatalf("startup error: %v", err)
	}
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("failed load leaked a worker")
	}
}
