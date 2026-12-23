package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/xmhrnx/giode/v2/cli/internal/config"
	"github.com/xmhrnx/giode/v2/cli/internal/heapview"
)

const memoryUsage = `giode memory [-C directory] [-interval 5s] [-sort live|growth|alloc] [-top 12]
             [-rate bytes] [-gc=false] [-app] [-stacks] [-o latest.pprof] [-html report.html]
             [-base before.pprof] [-- app arguments]
giode memory [-C directory] [-base before.pprof] [-html report.html] after.pprof

Run an optimized desktop build. The first sample arrives within one interval
or about one second. Growth compares against the first sample or -base.
By default each snapshot requests a garbage collection. The Go heap is
sampled. Assignment names show where allocations were made, not ownership.
Use devtools/memory.TrackBytes or TrackSlice to report named values.

Pass a heap profile instead of launching the app to inspect an existing build.
Output paths are relative to the invoking directory. -o and -html replace the
previous snapshot. Use -stacks to show a representative stack for each row.`

type memoryOptions struct {
	interval                  time.Duration
	rate, top                 int
	gc, stacks, app           bool
	order, output, html, base string
}

func cmdMemory(args []string) error {
	fs := flags("memory", memoryUsage)
	var opts memoryOptions
	dir := fs.String("C", ".", "project directory")
	fs.DurationVar(&opts.interval, "interval", 5*time.Second, "time between captures (at least 100ms)")
	fs.IntVar(&opts.rate, "rate", 0, "mean bytes per heap sample, 0 keeps Go's default, 1 is expensive")
	fs.IntVar(&opts.top, "top", 12, "number of sites and counters to show")
	fs.BoolVar(&opts.gc, "gc", true, "run GC before sampling")
	fs.BoolVar(&opts.app, "app", false, "show only sites with a project frame")
	fs.BoolVar(&opts.stacks, "stacks", false, "include a representative stack")
	fs.StringVar(&opts.order, "sort", "live", "rank by live, growth or alloc")
	fs.StringVar(&opts.output, "o", "", "save latest heap profile")
	fs.StringVar(&opts.html, "html", "", "write a searchable local HTML report")
	fs.StringVar(&opts.base, "base", "", "compare to an existing heap profile")
	fs.BoolVar(&verbose, "x", false, "print build command")
	var forwarded []string
	for i, a := range args {
		if a == "--" {
			forwarded, args = args[i+1:], args[:i]
			break
		}
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if opts.top <= 0 || opts.interval < 100*time.Millisecond || opts.rate < 0 {
		return errors.New("use -top > 0, -interval >= 100ms and -rate >= 0")
	}
	if opts.order != "live" && opts.order != "growth" && opts.order != "alloc" {
		return errors.New("-sort must be live, growth or alloc")
	}
	if fs.NArg() > 1 || (fs.NArg() == 1 && (len(forwarded) > 0 || opts.output != "")) {
		return errors.New("use one input profile, or -- followed by app arguments")
	}
	var c *config.Config
	var err error
	if fs.NArg() == 0 {
		c, err = loadProject(*dir)
		if err != nil {
			return err
		}
		*dir = c.Dir
	}
	for _, a := range []string{opts.output, opts.html} {
		for _, b := range []string{opts.base, fs.Arg(0)} {
			if sameOutput(a, b) {
				return errors.New("memory output cannot overwrite an input profile")
			}
		}
	}
	if sameOutput(opts.output, opts.html) {
		return errors.New("use separate profile and HTML output paths")
	}
	sources, err := heapview.OpenSources(moduleRoot(*dir))
	if err != nil {
		return err
	}
	defer sources.Close()
	var base *heapview.Snapshot
	if opts.base != "" {
		base, err = heapview.Load(opts.base, sources)
		if err != nil {
			return fmt.Errorf("baseline: %w", err)
		}
	}
	show := func(s *heapview.Snapshot) error {
		report := heapview.Compare(s, base, sources, opts.order, opts.app)
		report.Text(os.Stdout, opts.top, opts.stacks)
		if base == nil {
			base = s
		}
		if opts.html != "" {
			return report.HTML(opts.html)
		}
		return nil
	}
	if fs.NArg() == 1 {
		if opts.order == "growth" && base == nil {
			return errors.New("use -base for a growth comparison")
		}
		s, err := heapview.Load(fs.Arg(0), sources)
		if err != nil {
			return err
		}
		return show(s)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return runMemory(ctx, c, opts, forwarded, sources, show)
}

func sameOutput(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	x, _ := filepath.Abs(a)
	y, _ := filepath.Abs(b)
	if x == y {
		return true
	}
	l, err := os.Stat(x)
	r, err2 := os.Stat(y)
	return err == nil && err2 == nil && os.SameFile(l, r)
}

func buildMemory(ctx context.Context, c *config.Config, bin string) error {
	gb, err := prepareGio(c, "desktop")
	if err != nil {
		return err
	}
	defer gb.cleanup()
	gb.tags = addTag(gb.tags, "giode_memory")
	clean, err := prepareOverlay(c, func(path string) error {
		return heapview.Extend(ctx, c.Dir, pkgPath(c), path, gb.goArgs())
	})
	if err != nil {
		return err
	}
	defer clean()
	ld := "-s -w " + desktopLdflags(c, hostTarget())
	if runtime.GOOS == "linux" {
		ld += " -X gioui.org/app.ID=" + c.LinuxID()
	}
	args := []string{"build", "-trimpath", "-o", bin, "-ldflags", ld}
	args = append(args, gb.goArgs()...)
	cmd := exec.CommandContext(ctx, "go", append(args, pkgPath(c))...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = c.Dir, os.Stdout, os.Stderr
	return run(cmd)
}

func runMemory(ctx context.Context, c *config.Config, o memoryOptions, args []string, sources *heapview.Sources, show func(*heapview.Snapshot) error) error {
	dir, err := os.MkdirTemp("", "giode-memory-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	program := filepath.Join(dir, "bin")
	if err := os.Mkdir(program, 0700); err != nil {
		return err
	}
	bin := filepath.Join(program, binaryName(c))
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	fmt.Println("Building optimized desktop app…")
	if err = buildMemory(ctx, c, bin); err != nil {
		return err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	app := exec.CommandContext(ctx, bin, args...)
	app.Dir = c.Dir
	app.Stdin, app.Stdout, app.Stderr = os.Stdin, os.Stdout, os.Stderr
	app.Env = append(app.Environ(), "GIODE_MEMORY_DIR="+dir, "GIODE_MEMORY_INTERVAL="+o.interval.String())
	if o.gc {
		app.Env = append(app.Env, "GIODE_MEMORY_GC=1")
	} else {
		app.Env = append(app.Env, "GIODE_MEMORY_GC=0")
	}
	if o.rate > 0 {
		app.Env = append(app.Env, "GODEBUG="+os.Getenv("GODEBUG")+",memprofilerate="+strconv.Itoa(o.rate))
	}
	if err = app.Start(); err != nil {
		return err
	}
	fmt.Printf("Profiling %s every %s  ·  GC before capture %t  ·  Ctrl+C stops the app\n", c.App.Name, o.interval, o.gc)
	done := make(chan error, 1)
	go func() { done <- app.Wait() }()
	path := filepath.Join(dir, "sample")
	seen := false
	read := func() error {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		s, err := heapview.Consume(data, sources, o.output, app.Process.Pid)
		if err != nil {
			return err
		}
		if err = show(s); err != nil {
			return err
		}
		seen = true
		return os.Remove(path)
	}
	tick := time.NewTicker(min(o.interval, 200*time.Millisecond))
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			if final := read(); final != nil {
				return final
			}
			if ctx.Err() != nil {
				return nil
			}
			if err == nil && !seen {
				return errors.New("app exited before a snapshot, try -interval 100ms")
			}
			return err
		case <-tick.C:
			if err = read(); err != nil {
				stop()
				<-done
				return err
			}
		}
	}
}
