//go:build (linux || darwin) && cgo

package webview

import (
	"sync"
	"sync/atomic"
)

// Native delegates keep integer tokens. Late callbacks after destruction
// simply find no listener. No Go pointer crosses the asynchronous boundary.
var listeners sync.Map
var sequence atomic.Uint64

func listen(emit func(event)) uint64 {
	id := sequence.Add(1)
	listeners.Store(id, emit)
	return id
}

func notify(id uint64, e event) {
	if emit, ok := listeners.Load(id); ok {
		emit.(func(event))(e)
	}
}
