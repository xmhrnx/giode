package router

import (
	"strings"
	"syscall/js"
)

// Keep history in the app and mirror its cursor in the corresponding
// browser entry. Reading the hash on render avoids per-router listeners.
func (r *Router) syncBrowser() {
	if r.local {
		return
	}
	h := js.Global().Get("history")
	if !h.Truthy() {
		return
	}
	hash := js.Global().Get("location").Get("hash").String()
	if r.waitingHash != "" {
		if hash == r.waitingHash {
			return
		}
		r.waitingHash = ""
	}
	if !r.browser {
		r.browser = true
		r.syncPath = func(mode string) {
			if mode == "back" {
				r.waitingHash = js.Global().Get("location").Get("hash").String()
				h.Call("back")
				return
			}
			r.waitingHash = ""
			state := js.Global().Get("Object").Call("assign", js.Global().Get("Object").New(), h.Get("state"))
			entries := make([]any, len(r.history))
			for i, v := range r.history {
				entries[i] = v
			}
			state.Set("giodePaths", entries)
			h.Call(mode+"State", state, "", "#"+r.path)
		}
		if !strings.HasPrefix(hash, "#/") {
			if hash == "" {
				r.write("replace")
			}
			return
		}
	}
	if !strings.HasPrefix(hash, "#/") || hash[1:] == r.path {
		return
	}
	path := hash[1:]
	if !r.allowed(path) {
		r.write("replace")
		return
	}
	state := h.Get("state")
	r.history = nil
	if state.Truthy() {
		paths := state.Get("giodePaths")
		if js.Global().Get("Array").Call("isArray", paths).Bool() {
			for i := 0; i < paths.Length(); i++ {
				r.history = append(r.history, paths.Index(i).String())
			}
		}
	}
	r.path = path
}
