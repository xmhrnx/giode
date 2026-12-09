package shell

import (
	"context"
	"errors"
	"syscall/js"
	"testing"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func TestWebShare(t *testing.T) {
	global := js.Global()
	objects := global.Get("Object")
	original := objects.Call("getOwnPropertyDescriptor", global, "navigator")
	navigator := objects.New()
	objects.Call("defineProperty", global, "navigator", map[string]any{"value": navigator, "configurable": true})
	t.Cleanup(func() {
		if original.IsUndefined() {
			global.Delete("navigator")
		} else {
			objects.Call("defineProperty", global, "navigator", original)
		}
	})

	const link = "https://example.com/docs"
	ctx := context.Background()
	if CanShareText(link, "", "") {
		t.Fatal("reported support without navigator.share")
	}
	if err := ShareText(ctx, nil, link, "", ""); !errors.Is(err, platform.ErrNotSupported) {
		t.Fatalf("without navigator.share: %v", err)
	}

	var payload js.Value
	reject := false
	share := js.FuncOf(func(_ js.Value, args []js.Value) any {
		payload = args[0]
		promise := global.Get("Promise")
		if reject {
			return promise.Call("reject", map[string]any{"name": "AbortError"})
		}
		return promise.Call("resolve")
	})
	defer share.Release()
	navigator.Set("share", share)
	if !CanShareText(link, "", "Docs") {
		t.Fatal("navigator.share should accept a URL")
	}
	if err := ShareText(ctx, nil, link, "", "Docs"); err != nil {
		t.Fatal(err)
	}
	if payload.Get("url").String() != link || payload.Get("title").String() != "Docs" {
		t.Fatalf("unexpected share payload: %s", global.Get("JSON").Call("stringify", payload).String())
	}
	reject = true
	if err := ShareText(ctx, nil, "a note", "", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("dismissed share: %v", err)
	}
}
