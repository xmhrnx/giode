// Compiled only into the temporary optimized app via a Go overlay.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"time"
	// giode:memory-import
)

//line giode-memory:1
func init() {
	dir := os.Getenv("GIODE_MEMORY_DIR")
	if dir == "" {
		return
	}
	os.Unsetenv("GIODE_MEMORY_DIR")
	interval, err := time.ParseDuration(os.Getenv("GIODE_MEMORY_INTERVAL"))
	if err != nil || interval <= 0 {
		return
	}
	collect := os.Getenv("GIODE_MEMORY_GC") == "1"
	// Publish a complete snapshot in one rename. The reader owns it until
	// deletion. Even an indefinitely slow reader can only queue one profile.
	path := filepath.Join(dir, "sample")
	capture := func() error {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			return err
		}
		if collect {
			runtime.GC()
		}
		samples := []metrics.Sample{
			{Name: "/memory/classes/heap/objects:bytes"},
			{Name: "/memory/classes/total:bytes"},
			{Name: "/memory/classes/heap/released:bytes"},
		}
		metrics.Read(samples)
		meta := map[string]any{
			"Heap":     samples[0].Value.Uint64(),
			"GoMemory": samples[1].Value.Uint64() - samples[2].Value.Uint64(),
		}
		// Linux exposes RSS directly. Read it before the profiler allocates
		// its buffers, while the app is alive even on the last snapshot.
		if runtime.GOOS == "linux" {
			if b, err := os.ReadFile("/proc/self/statm"); err == nil {
				var virtual, resident int64
				if _, err := fmt.Sscan(string(b), &virtual, &resident); err == nil {
					meta["Resident"] = resident * int64(os.Getpagesize())
				}
			}
		}
		// giode:memory-snapshot
		file, err := os.OpenFile(path+".tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			return err
		}
		if err = json.NewEncoder(file).Encode(meta); err == nil {
			err = pprof.WriteHeapProfile(file)
		}
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
		return os.Rename(path+".tmp", path)
	}
	go func() {
		time.Sleep(min(time.Second, interval))
		for {
			if err := capture(); err != nil {
				fmt.Fprintln(os.Stderr, "giode memory capture failed", err)
				return
			}
			time.Sleep(interval)
		}
	}()
}
