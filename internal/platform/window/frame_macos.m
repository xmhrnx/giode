//go:build darwin && !ios

@import AppKit;

static NSString *const giodeBackdropID = @"giode.backdrop";

// giodeApplyFrame styles the window's frame, setting only what differs
// from how it is, so it's cheap to call every frame.
void giodeApplyFrame(uintptr_t view, int dark, int hasBar, double r, double g, double b, int backdrop, int hideTitle, int underTitleBar) {
	NSView *v = (__bridge NSView *)(void *)view;
	dispatch_async(dispatch_get_main_queue(), ^{
		NSWindow *w = v.window;
		if (w == nil) {
			return;
		}
		NSAppearance *look = nil;
		if (dark == 1) {
			look = [NSAppearance appearanceNamed:NSAppearanceNameAqua];
		} else if (dark == 2) {
			look = [NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
		}
		if (w.appearance != look && ![w.appearance.name isEqualToString:look.name]) {
			w.appearance = look;
		}

		// Content under the title bar: Gio made the window undecorated
		// (full-size content, a transparent title bar, the buttons
		// hidden); the buttons come back over the content.
		if (underTitleBar) {
			for (NSNumber *n in @[@(NSWindowCloseButton), @(NSWindowMiniaturizeButton), @(NSWindowZoomButton)]) {
				NSButton *btn = [w standardWindowButton:(NSWindowButton)n.integerValue];
				if (btn.hidden) {
					btn.hidden = NO;
				}
			}
		}

		// A title bar of its own color: the window's background, seen
		// through a transparent title bar.
		BOOL transparentBar = hasBar || underTitleBar;
		if (hasBar && backdrop == 0) {
			NSColor *c = [NSColor colorWithSRGBRed:r green:g blue:b alpha:1];
			if (![w.backgroundColor isEqual:c]) {
				w.backgroundColor = c;
			}
		}
		if (w.titlebarAppearsTransparent != transparentBar) {
			w.titlebarAppearsTransparent = transparentBar;
		}
		NSWindowTitleVisibility vis = (hideTitle || underTitleBar) ? NSWindowTitleHidden : NSWindowTitleVisible;
		if (w.titleVisibility != vis) {
			w.titleVisibility = vis;
		}

		// A vibrancy material behind the window's content, below Gio's
		// view in the window's frame view; the window is transparent for
		// it to show.
		NSView *frame = w.contentView.superview;
		NSVisualEffectView *fx = nil;
		for (NSView *s in frame.subviews) {
			if ([s.identifier isEqualToString:giodeBackdropID]) {
				fx = (NSVisualEffectView *)s;
			}
		}
		if (backdrop == 0) {
			[fx removeFromSuperview];
			return;
		}
		NSVisualEffectMaterial m = NSVisualEffectMaterialUnderWindowBackground;
		if (backdrop == 2) {
			m = NSVisualEffectMaterialPopover;
		} else if (backdrop == 3) {
			m = NSVisualEffectMaterialSidebar;
		}
		if (fx == nil) {
			fx = [[NSVisualEffectView alloc] initWithFrame:frame.bounds];
			fx.identifier = giodeBackdropID;
			fx.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
			fx.blendingMode = NSVisualEffectBlendingModeBehindWindow;
			fx.state = NSVisualEffectStateFollowsWindowActiveState;
			[frame addSubview:fx positioned:NSWindowBelow relativeTo:w.contentView];
			w.opaque = NO;
			w.backgroundColor = [NSColor clearColor];
			v.wantsLayer = YES;
			v.layer.opaque = NO;
			v.layer.backgroundColor = [NSColor clearColor].CGColor;
		}
		if (fx.material != m) {
			fx.material = m;
		}
	});
}
