package speech

import (
	"context"
	"fmt"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Listen(ctx context.Context, h platform.Host, lang string) (<-chan Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make(chan Result, 16)
	done := make(chan struct{}, 1)
	cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
		status := args[2].String()
		if status != "end" {
			r := Result{Text: args[0].String(), Final: args[1].Bool()}
			if status != "" {
				r.Err = fmt.Errorf("dictate: %s", status)
			}
			select {
			case out <- r:
			default:
			}
		}
		if status != "" {
			select {
			case done <- struct{}{}:
			default:
			}
		}
		return nil
	})
	stop, err := browser.Call("dictate", lang, cb)
	if err != nil {
		cb.Release()
		return nil, err
	}
	go func() {
		select {
		case <-ctx.Done():
		case <-done:
		}
		stop.Invoke()
		cb.Release()
		close(out)
	}()
	return out, nil
}
