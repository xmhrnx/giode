// Package giode is a UI library built on Gio that brings the ease of
// retained-mode APIs to immediate mode: interfaces are described with
// simple composable functions, styled with CSS-like properties and
// wired up with plain Go callbacks, while raw Gio remains fully
// available for low-level customization.
//
// This package is a single import for the common API: it re-exports
// package app (App, Config, New and the window) and package ui (the
// elements, components, styles and router), so giode.New and app.New,
// giode.Box and ui.Box are the same thing. reexport.go is generated from
// both by go generate.
//
// The rest of Giode lives in packages grouped by what they do:
//
//	app/       the App: its window, frame loop, menus, tray and portals
//	ui/        elements, components, styles, fonts, i18n, router, state, ...
//	system/    the operating system: clipboard, files, sharing,
//	           notifications, printing, biometrics, background work, ...
//	media/     audio, video, camera, the photo library, screen capture, OCR
//	services/  sign-in, push, in-app purchases, reviews, support, calls, MCP
//
// A custom host (a GLFW window, see docs/low-level.md) imports ui
// instead, to get the same names without App and Gio's window layer.
package giode

//go:generate go run ./internal/cmd/reexport
//go:generate go run ./internal/cmd/stylesschema
//go:generate go run ./internal/cmd/skilldocs
