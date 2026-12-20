package gox

import "embed"

// Sources contains the translator used to compile views in an offline
// Flathub sandbox. Ship source so the builder translates the tagged checkout.
//
//go:embed form.go native.go constructorchild.go childcalls.go constructors.go constructorcall.go components.go componentcall.go dir.go format.go gox.go schema.go style.go schema.json
var Sources embed.FS
