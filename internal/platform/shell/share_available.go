//go:build !js

package shell

// CanShareText includes the desktop clipboard fallback.
func CanShareText(text, subject, title string) bool { return true }
