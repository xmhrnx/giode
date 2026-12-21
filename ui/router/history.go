//go:build !js || !wasm

package router

func (*Router) syncBrowser() {}
