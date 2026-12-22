package device

import "syscall/js"

func Details() (ram uint64, version, model string) {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		return
	}
	if mem := nav.Get("deviceMemory"); mem.Type() == js.TypeNumber {
		ram = uint64(mem.Float() * (1 << 30))
	}
	if data := nav.Get("userAgentData"); data.Truthy() {
		model = data.Get("platform").String()
	} else if p := nav.Get("platform"); p.Truthy() {
		model = p.String()
	}
	return
}
