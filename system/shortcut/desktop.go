//go:build (cgo && ((linux && !android) || (darwin && !ios))) || windows

package shortcut

import (
	"context"
	"fmt"
	"sync"

	"golang.design/x/hotkey"
)

func register(ctx context.Context, parts []string, fn func()) (func(), error) {
	var mods []hotkey.Modifier
	for _, name := range parts[:len(parts)-1] {
		m, ok := map[string]hotkey.Modifier{"ctrl": hotkey.ModCtrl, "shift": hotkey.ModShift, "alt": alt, "super": super, "cmd": super}[name]
		if !ok {
			return nil, fmt.Errorf("shortcut: unknown modifier %q", name)
		}
		mods = append(mods, m)
	}
	k := parts[len(parts)-1]
	key, ok := keys[k]
	if !ok {
		return nil, fmt.Errorf("shortcut: unsupported key %q", k)
	}
	h := hotkey.New(mods, key)
	if err := h.Register(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	stop := sync.OnceFunc(func() { close(done); h.Unregister() })
	go func() {
		defer stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case _, ok := <-h.Keydown():
				if !ok {
					return
				}
				fn()
			}
		}
	}()
	return stop, nil
}

var keys = map[string]hotkey.Key{
	"space": hotkey.KeySpace, "enter": hotkey.KeyReturn,
	"a":   hotkey.KeyA,
	"b":   hotkey.KeyB,
	"c":   hotkey.KeyC,
	"d":   hotkey.KeyD,
	"e":   hotkey.KeyE,
	"f":   hotkey.KeyF,
	"g":   hotkey.KeyG,
	"h":   hotkey.KeyH,
	"i":   hotkey.KeyI,
	"j":   hotkey.KeyJ,
	"k":   hotkey.KeyK,
	"l":   hotkey.KeyL,
	"m":   hotkey.KeyM,
	"n":   hotkey.KeyN,
	"o":   hotkey.KeyO,
	"p":   hotkey.KeyP,
	"q":   hotkey.KeyQ,
	"r":   hotkey.KeyR,
	"s":   hotkey.KeyS,
	"t":   hotkey.KeyT,
	"u":   hotkey.KeyU,
	"v":   hotkey.KeyV,
	"w":   hotkey.KeyW,
	"x":   hotkey.KeyX,
	"y":   hotkey.KeyY,
	"z":   hotkey.KeyZ,
	"f1":  hotkey.KeyF1,
	"f2":  hotkey.KeyF2,
	"f3":  hotkey.KeyF3,
	"f4":  hotkey.KeyF4,
	"f5":  hotkey.KeyF5,
	"f6":  hotkey.KeyF6,
	"f7":  hotkey.KeyF7,
	"f8":  hotkey.KeyF8,
	"f9":  hotkey.KeyF9,
	"f10": hotkey.KeyF10,
	"f11": hotkey.KeyF11,
	"f12": hotkey.KeyF12,
}
