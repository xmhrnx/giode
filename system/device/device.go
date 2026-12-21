// Package device describes the device the app runs on, for choosing a
// suitable on-device model or layout.
package device

import (
	"runtime"

	"github.com/xmhrnx/giode/v2/internal/platform/device"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

// Class is a device's form factor.
type Class string

const (
	Phone   Class = "phone"
	Tablet  Class = "tablet"
	Desktop Class = "desktop"
)

// Info describes the device the app runs on.
type Info struct {
	// TotalRAM is the physical memory in bytes, 0 if unknown.
	TotalRAM uint64
	// Class is the form factor: phone or tablet on Android and iOS (by
	// the window's shorter side, 600dp and up being a tablet), desktop
	// elsewhere. Browsers use the primary pointer and viewport size.
	Class Class
	// OS is runtime.GOOS; OSVersion its version ("14", "10.0.22631",
	// "6.8.0-45-generic"), and Model the hardware model ("Pixel 8",
	// "MacBookPro18,3"), each "" when unknown.
	OS        string
	OSVersion string
	Model     string
}

var mobileBrowser func() bool

// Get returns information about the device. Class uses the window
// size, so call it once the first frame has been laid out (in
// Config.OnReady or the view).
func Get() Info {
	d := Info{OS: runtime.GOOS, Class: Desktop}
	d.TotalRAM, d.OSVersion, d.Model = device.Details()
	if runtime.GOOS == "android" || runtime.GOOS == "ios" || mobileBrowser != nil && mobileBrowser() {
		d.Class = Phone
		w := elements.WindowSize()
		if short := min(w.X, w.Y); short > 0 && elements.PxToDp(short) >= 600 {
			d.Class = Tablet
		}
	}
	return d
}
