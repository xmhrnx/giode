package i18n

import "syscall/js"

func systemLocale() string {
	if nav := js.Global().Get("navigator"); nav.Truthy() {
		if lang := nav.Get("language"); lang.Type() == js.TypeString {
			return lang.String()
		}
	}
	return ""
}
