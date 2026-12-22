//go:build !js

// Package browser provides browser services to both Giode web renderers.
package browser

import "embed"

// The canvas packager also discovers these files via the *_js.js convention.
//
//go:embed *_js.js
var Assets embed.FS
