//go:build darwin

@import Foundation;
@import UserNotifications;
#include "_cgo_export.h"

// GiodeNotifyDelegate shows the app's notifications while it's in
// front: without a delegate saying so, iOS and macOS hide them.
@interface GiodeNotifyDelegate : NSObject <UNUserNotificationCenterDelegate>
@end

@implementation GiodeNotifyDelegate
- (void)userNotificationCenter:(UNUserNotificationCenter *)center willPresentNotification:(UNNotification *)n withCompletionHandler:(void (^)(UNNotificationPresentationOptions))done {
	if (@available(iOS 14.0, macOS 11.0, *)) {
		done(UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList | UNNotificationPresentationOptionSound);
	} else {
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
		done(UNNotificationPresentationOptionAlert | UNNotificationPresentationOptionSound);
#pragma clang diagnostic pop
	}
}

- (void)userNotificationCenter:(UNUserNotificationCenter *)center didReceiveNotificationResponse:(UNNotificationResponse *)r withCompletionHandler:(void (^)(void))done {
	done();
}
@end

// The notification center holds its delegate weakly.
static GiodeNotifyDelegate *notifyDelegate;

// giodeNotifyAvailable reports whether the app has a bundle, without
// which UNUserNotificationCenter throws.
int giodeNotifyAvailable(void) {
	return [NSBundle mainBundle].bundleIdentifier != nil;
}

// giodeNotifyInstall makes GiodeNotifyDelegate the notification
// center's delegate, unless the app has one (giode/services/push chains to it).
void giodeNotifyInstall(void) {
	UNUserNotificationCenter *nc = [UNUserNotificationCenter currentNotificationCenter];
	if (notifyDelegate == nil) {
		notifyDelegate = [[GiodeNotifyDelegate alloc] init];
	}
	if (nc.delegate == nil) {
		nc.delegate = notifyDelegate;
	}
}

// giodeNotify asks for permission (the system prompts only the first
// time) and shows the notification, answering giodeNotified.
void giodeNotify(int rid, const char *title, const char *body) {
	NSString *t = [NSString stringWithUTF8String:title];
	NSString *b = [NSString stringWithUTF8String:body];
	UNUserNotificationCenter *nc = [UNUserNotificationCenter currentNotificationCenter];
	UNAuthorizationOptions opts = UNAuthorizationOptionAlert | UNAuthorizationOptionSound | UNAuthorizationOptionBadge;
	[nc requestAuthorizationWithOptions:opts completionHandler:^(BOOL granted, NSError *err) {
		if (!granted) {
			giodeNotified(rid, 1, err != nil ? (char *)err.localizedDescription.UTF8String : NULL);
			return;
		}
		UNMutableNotificationContent *c = [[UNMutableNotificationContent alloc] init];
		c.title = t;
		c.body = b;
		c.sound = [UNNotificationSound defaultSound];
		UNNotificationRequest *req = [UNNotificationRequest requestWithIdentifier:[NSUUID UUID].UUIDString content:c trigger:nil];
		[nc addNotificationRequest:req withCompletionHandler:^(NSError *e) {
			giodeNotified(rid, 0, e != nil ? (char *)e.localizedDescription.UTF8String : NULL);
		}];
	}];
}

// giodeNotifyRequest asks for permission (the system prompts only the
// first time) and answers giodeNotifyAllowed.
void giodeNotifyRequest(int rid) {
	UNAuthorizationOptions opts = UNAuthorizationOptionAlert | UNAuthorizationOptionSound | UNAuthorizationOptionBadge;
	[[UNUserNotificationCenter currentNotificationCenter] requestAuthorizationWithOptions:opts completionHandler:^(BOOL granted, NSError *err) {
		giodeNotifyAllowed(rid, granted ? 1 : 0);
	}];
}
