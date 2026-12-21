package storage

import (
	"context"
	"os"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

type backend struct{ db js.Value }

func open(ctx context.Context, name string) (backend, error) {
	db, err := browser.Await(ctx, "storeOpen", name)
	return backend{db}, err
}
func (b backend) close() error { b.db.Call("close"); return nil }
func (b backend) get(ctx context.Context, key string) ([]byte, error) {
	v, err := browser.Await(ctx, "storeTx", b.db, key, nil)
	if err != nil {
		return nil, err
	}
	if v.IsUndefined() {
		return nil, os.ErrNotExist
	}
	return browser.Copy(v), nil
}
func (b backend) batch(ctx context.Context, changes []Change) error {
	items := make([]any, len(changes))
	for i, v := range changes {
		items[i] = []any{v.Key, browser.Bytes(v.Value), v.Delete}
	}
	_, err := browser.Await(ctx, "storeTx", b.db, nil, items)
	return err
}
