package apphost

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"gioui.org/x/explorer"

	"github.com/xmhrnx/giode/v2/app/host"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

type closer struct{ closed chan struct{} }

func (c *closer) Read([]byte) (int, error) { return 0, io.EOF }
func (c *closer) Close() error             { close(c.closed); return nil }

func TestAwait_MapsErrors(t *testing.T) {
	ctx := context.Background()
	if _, err := Await(ctx, func() (int, error) { return 0, explorer.ErrUserDecline }, func(int) {}); !errors.Is(err, platform.ErrCanceled) {
		t.Errorf("decline: err = %v, want ErrCanceled", err)
	}
	if _, err := Await(ctx, func() (int, error) { return 0, explorer.ErrNotAvailable }, func(int) {}); !errors.Is(err, host.ErrNotSupported) {
		t.Errorf("unavailable: err = %v, want ErrNotSupported", err)
	}
	if v, err := Await(ctx, func() (int, error) { return 7, nil }, func(int) {}); v != 7 || err != nil {
		t.Errorf("success: %v, %v", v, err)
	}
}

func TestAwait_CancelClosesLateFile(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	f := &closer{closed: make(chan struct{})}
	go func() { time.Sleep(10 * time.Millisecond); cancel() }()
	_, err := Await(ctx, func() (io.ReadCloser, error) {
		<-release
		return f, nil
	}, func(f io.ReadCloser) { f.Close() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	close(release)
	select {
	case <-f.closed:
	case <-time.After(time.Second):
		t.Error("file chosen after cancellation wasn't closed")
	}
}

func TestMIMEType(t *testing.T) {
	if got := MIMEType("a.wav"); !strings.HasPrefix(got, "audio/") {
		t.Errorf("mime for .wav = %q", got)
	}
	if got := MIMEType("a.unknownext"); got != "application/octet-stream" {
		t.Errorf("mime for unknown = %q", got)
	}
}
