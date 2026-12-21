//go:build !((linux && !android) || freebsd || openbsd || netbsd || windows || darwin || android) && !js

package i18n

func systemLocale() string { return "" }
