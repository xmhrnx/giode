package notification

import (
	"context"
	"sync"
	"syscall/js"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform/notify"
)

var listenOnce sync.Once

func listen(*giode.App) error {
	listenOnce.Do(func() {
		browser.Call("responses", js.FuncOf(func(_ js.Value, args []js.Value) any {
			if p, ok := decodePayload(args[0].String()); ok {
				respond(Response{ID: p.ID, Data: p.Data, Action: args[1].String()})
			}
			return nil
		}))
	})
	return nil
}

func show(n Notification, ch Channel) error {
	listen(nil)
	opts := map[string]any{"tag": n.ID, "body": n.Body, "silent": n.Silent || ch.Importance == Low, "data": encodePayload(n)}
	var actions []any
	for _, a := range n.Actions {
		actions = append(actions, map[string]any{"action": a.ID, "title": a.Title})
	}
	if len(actions) > 0 {
		opts["actions"] = actions
	}
	return notify.Send(n.Title, opts)
}

func remove(id string) error                { _, err := browser.Await(context.Background(), "remove", id); return err }
func removeAll() error                      { return remove("") }
func setBadge(n int) error                  { _, err := browser.Await(context.Background(), "badge", n); return err }
func defineChannel(Channel) error           { return nil }
func defineCategory(string, []Action) error { return nil }
