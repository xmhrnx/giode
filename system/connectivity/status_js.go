package connectivity

import "syscall/js"

func Current() Status {
	n := js.Global().Get("navigator")
	s := Status{Online: n.Get("onLine").Truthy(), Type: "unknown"}
	if c := n.Get("connection"); c.Truthy() {
		if v := c.Get("type"); v.Truthy() {
			s.Type = v.String()
		}
		if m := c.Get("metered"); m.Type() == js.TypeBoolean {
			s.MeteredKnown = true
			s.Metered = m.Bool()
		}
	}
	return s
}
