package devvm

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
)

// Feed the real interpreter a native probe so even deferred calls from
// goroutines blocked in the old interpreter can be observed after a swap.
func TestWorkers(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.org/app\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
 "context"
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
 go func(){
  defer probe.Stopped("ticker")
  ticker:=time.NewTicker(time.Hour)
  defer ticker.Stop()
  probe.Started()
  for range ticker.C {}
 }()
 go func(){
  defer probe.Stopped("native")
  probe.Wait(context.Background())
 }()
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
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := src.Scan()
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	const workers = 7
	started := make(chan struct{}, workers)
	stopped := make(chan string, workers)
	m.symbols["test/probe/probe"] = map[string]reflect.Value{
		"Wait":    reflect.ValueOf(func(ctx context.Context) { started <- struct{}{}; <-ctx.Done() }),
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
		for range workers {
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
		pending := map[string]bool{"ticker": true, "native": true, "receive": true, "send": true, "select": true, "sleep": true, "loop": true}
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
	if err := Run(dir, nil, nil, nil); !errors.Is(err, ErrStartup) {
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
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := src.Scan()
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

type uiQueue chan func()

func (q uiQueue) Post(fn func()) { q <- fn }
func (q uiQueue) Invalidate()    {}

func TestRunOnUI(t *testing.T) {
	src := starter(t)
	files, err := src.Scan()
	if err != nil {
		t.Fatal(err)
	}
	w, err := testMachine(src).load(files)
	if err != nil {
		t.Fatal(err)
	}
	defer w.stop()
	queue := make(uiQueue, 1)
	w.attach(queue)
	result := make(chan error, 1)
	count := 0
	for pass := range 2 {
		go func() { result <- w.RunOnUI(t.Context(), func() { count++ }) }()
		select {
		case fn := <-queue:
			if pass == 1 {
				w.stop()
			}
			fn()
		case <-time.After(time.Second):
			t.Fatal("worker never queued UI work")
		}
		select {
		case err := <-result:
			if pass == 0 && err != nil || pass == 1 && !errors.Is(err, context.Canceled) {
				t.Fatalf("pass %d: %v", pass, err)
			}
		case <-time.After(time.Second):
			t.Fatal("worker still blocked")
		}
	}
	if count != 1 {
		t.Fatalf("callbacks ran %d times", count)
	}
}

func TestAfterFunc(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	schedule := afterFunc(ctx)
	calls := make(chan struct{}, 2)
	schedule(0, func() { calls <- struct{}{} })
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("live timer never fired")
	}
	pending := schedule(time.Hour, func() { calls <- struct{}{} })
	cancel()
	// Even if a retained timer is reset after the app is gone, the
	// callback must not enter the retired interpreter.
	pending.Reset(0)
	select {
	case <-calls:
		t.Fatal("callback after reload")
	case <-time.After(20 * time.Millisecond):
	}
}
