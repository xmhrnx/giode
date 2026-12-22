package push

import (
	"context"
	"sync"
	"syscall/js"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/notify"
)

var subscription struct {
	sync.Mutex
	endpoint string
	keys     WebPushKeys
}

func start(_ *giode.App) error {
	cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
		kind := evMessage
		if args[1].Bool() {
			kind = evOpen
		}
		deliver(event{kind: kind, msg: parseRaw([]byte(args[0].String()))})
		return nil
	})
	_, err := browser.Call("pushListen", cb)
	if err != nil {
		cb.Release()
	}
	return err
}

func token(ctx context.Context) (string, error) {
	v, err := browser.Await(ctx, "pushSubscription", false)
	if err != nil {
		return "", err
	}
	endpoint, k := v.Get("endpoint").String(), v.Get("keys")
	if !k.Truthy() {
		return "", giode.ErrNotSupported
	}
	subscription.Lock()
	changed := subscription.endpoint != endpoint
	subscription.endpoint = endpoint
	subscription.keys = WebPushKeys{P256dh: k.Get("p256dh").String(), Auth: k.Get("auth").String()}
	subscription.Unlock()
	if changed {
		deliver(event{kind: evToken, token: endpoint})
	}
	return endpoint, nil
}

func requestPermission(ctx context.Context, _ *giode.App) (bool, error) {
	return notify.RequestPermission(ctx, nil)
}

func unregister() error {
	_, err := browser.Await(context.Background(), "pushSubscription", true)
	if err == nil {
		subscription.Lock()
		subscription.endpoint = ""
		subscription.keys = WebPushKeys{}
		subscription.Unlock()
	}
	return err
}

func keys() (WebPushKeys, error) {
	subscription.Lock()
	defer subscription.Unlock()
	if subscription.endpoint == "" {
		return WebPushKeys{}, platform.ErrNotFound
	}
	return subscription.keys, nil
}
