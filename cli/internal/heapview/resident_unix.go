//go:build !windows

package heapview

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// resident reports the current RSS in bytes when ps supports it.
func resident(pid int) int64 {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "/bin/ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0
	}
	kib, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0
	}
	return kib * 1024
}
