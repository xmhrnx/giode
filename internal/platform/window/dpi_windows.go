package window

var procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")

// Gio makes only its window threads aware of each monitor's DPI. The
// app's other goroutines ask Windows about windows and screens too, and
// would get coordinates scaled for the main monitor: the whole process is
// made aware before any window opens. giode build's manifest says the
// same, and this then fails harmlessly, as before Windows 10 1703.
func init() {
	const perMonitorAwareV2 = ^uintptr(3) // -4
	if procSetProcessDpiAwarenessContext.Find() == nil {
		procSetProcessDpiAwarenessContext.Call(perMonitorAwareV2)
	}
}
