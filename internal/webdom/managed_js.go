package webdom

import (
	"fmt"
	"syscall/js"
)

// Managed reserves a DOM container for a platform driver. The driver owns
// its children until the container is replaced or leaves the view.
func Managed(node Node, key string, update func(js.Value, any) (any, func())) Node {
	node.Children = nil
	index := len(requested)
	requested = append(requested, request{key, update})
	return node.With("data-g-host", index)
}

type request struct {
	key    string
	update func(js.Value, any) (any, func())
}

type instance struct {
	key   string
	node  js.Value
	state any
	close func()
}

var requested []request

type mounts []instance

func (m *mounts) sync() {
	old := *m
	if len(old) == 0 && len(requested) == 0 {
		return
	}
	next := make(mounts, len(requested))
	for i, r := range requested {
		el := js.Global().Get("document").Call("querySelector", fmt.Sprintf(`#giode-root [data-g-host="%d"]`, i))
		if el.IsNull() {
			continue
		}
		var state any
		for j := range old {
			if old[j].key == r.key && el.Equal(old[j].node) {
				state = old[j].state
				old[j].close = nil
				break
			}
		}
		next[i] = instance{key: r.key, node: el, state: state}
	}
	for _, item := range old {
		if item.close != nil {
			item.close()
		}
	}
	for i, item := range next {
		if item.node.Truthy() {
			next[i].state, next[i].close = requested[i].update(item.node, item.state)
		}
	}
	*m = next
	requested = nil
}
