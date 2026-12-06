//go:build ios

@import UIKit;
#include <stdint.h>
#include "_cgo_export.h"

// secureFieldTag marks the secure text field giodeSetSecureView adds.
static const NSInteger secureFieldTag = 0x6E10DE;

static void onMain(dispatch_block_t b) {
	if ([NSThread isMainThread]) {
		b();
	} else {
		dispatch_async(dispatch_get_main_queue(), b);
	}
}

// gioView is Gio's view among root's subviews. Gio expects it to stay
// root.subviews[0], so it's never moved itself: only its layer is.
static UIView *gioView(UIView *root) {
	Class c = NSClassFromString(@"GioView");
	for (UIView *v in root.subviews) {
		if (c != nil && [v isKindOfClass:c]) {
			return v;
		}
	}
	return root.subviews.firstObject;
}

// secureCanvas is the layer a secure text field draws its text into,
// which iOS leaves out of screenshots and recordings.
static CALayer *secureCanvas(UITextField *field) {
	for (CALayer *l in field.layer.sublayers) {
		if ([NSStringFromClass([l.delegate class]) containsString:@"Canvas"]) {
			return l;
		}
	}
	return field.layer.sublayers.firstObject;
}

// giodeSetSecureView draws Gio's view inside a secure text field's
// canvas layer, or puts its layer back. The field sits above Gio's view
// and lets touches through to it.
void giodeSetSecureView(uintptr_t controller, int on) {
	UIViewController *vc = (__bridge UIViewController *)(void *)controller;
	onMain(^{
		UIView *root = vc.view;
		UIView *gio = gioView(root);
		if (gio == nil || gio == root) {
			return;
		}
		UITextField *field = (UITextField *)[root viewWithTag:secureFieldTag];
		if (!on) {
			if (field == nil) {
				return;
			}
			if (gio.layer.superlayer != root.layer) {
				[root.layer insertSublayer:gio.layer atIndex:0];
			}
			[field removeFromSuperview];
			return;
		}
		if (field == nil) {
			field = [[UITextField alloc] initWithFrame:root.bounds];
			field.tag = secureFieldTag;
			field.secureTextEntry = YES;
			field.userInteractionEnabled = NO;
			field.backgroundColor = UIColor.clearColor;
			field.textColor = UIColor.clearColor;
			field.borderStyle = UITextBorderStyleNone;
			field.autoresizingMask = UIViewAutoresizingFlexibleWidth | UIViewAutoresizingFlexibleHeight;
			field.isAccessibilityElement = NO;
			[root addSubview:field];
			[field layoutIfNeeded];
		}
		CALayer *canvas = secureCanvas(field);
		if (canvas == nil) {
			[field removeFromSuperview];
			return;
		}
		if (gio.layer.superlayer != canvas) {
			[canvas addSublayer:gio.layer];
		}
	});
}

#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"

static void reportCapture(void) {
	giodeCaptureChanged([UIScreen mainScreen].isCaptured ? 1 : 0);
}

// giodeWatchCapture reports to giodeCaptureChanged whether the screen
// is being recorded, mirrored or shared, now and whenever it changes.
void giodeWatchCapture(void) {
	onMain(^{
		static dispatch_once_t once;
		dispatch_once(&once, ^{
			[[NSNotificationCenter defaultCenter] addObserverForName:UIScreenCapturedDidChangeNotification
			                                                  object:nil
			                                                   queue:[NSOperationQueue mainQueue]
			                                              usingBlock:^(NSNotification *n) {
				reportCapture();
			}];
		});
		reportCapture();
	});
}

#pragma clang diagnostic pop
