//go:build darwin && !ios

@import AppKit;
#include <stdint.h>

// giodeSetSharing keeps the window of view out of screenshots, screen
// recordings and screen sharing (NSWindowSharingNone), or lets it back
// in (NSWindowSharingReadOnly, AppKit's default).
void giodeSetSharing(uintptr_t view, int hidden) {
	NSView *v = (__bridge NSView *)(void *)view;
	dispatch_async(dispatch_get_main_queue(), ^{
		NSWindow *w = v.window;
		if (w == nil) {
			return;
		}
		NSWindowSharingType t = hidden ? NSWindowSharingNone : NSWindowSharingReadOnly;
		if (w.sharingType != t) {
			w.sharingType = t;
		}
	});
}
