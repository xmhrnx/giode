//go:build darwin && cgo

@import WebKit;
#import <TargetConditionals.h>
#include "_cgo_export.h"

@interface GiodeBrowser : WKWebView <WKNavigationDelegate>
@property(nonatomic) uint64_t token;
@end

@implementation GiodeBrowser
- (void)webView:(WKWebView *)web didStartProvisionalNavigation:(WKNavigation *)nav {
    giodeWKEvent(self.token, 0, (char *)web.URL.absoluteString.UTF8String);
}
- (void)webView:(WKWebView *)web didFinishNavigation:(WKNavigation *)nav {
    giodeWKEvent(self.token, 1, (char *)web.URL.absoluteString.UTF8String);
}
- (void)webView:(WKWebView *)web didFailNavigation:(WKNavigation *)nav withError:(NSError *)error {
    if (error.code != NSURLErrorCancelled)
        giodeWKEvent(self.token, 2, (char *)error.localizedDescription.UTF8String);
}
- (void)webView:(WKWebView *)web didFailProvisionalNavigation:(WKNavigation *)nav withError:(NSError *)error {
    [self webView:web didFailNavigation:nav withError:error];
}
@end

void *giodeWKNew(uintptr_t parent, uint64_t token) {
#if TARGET_OS_IOS
    UIView *host = ((__bridge UIViewController *)(void *)parent).view;
#else
    NSView *host = (__bridge NSView *)(void *)parent;
#endif
    GiodeBrowser *web = [[GiodeBrowser alloc] initWithFrame:CGRectZero configuration:[WKWebViewConfiguration new]];
    web.token = token;
    web.hidden = YES;
    web.navigationDelegate = web;
    [host addSubview:web];
    return (__bridge_retained void *)web;
}

void giodeWKPlace(void *ptr, double x, double y, double w, double h) {
    GiodeBrowser *web = (__bridge GiodeBrowser *)ptr;
#if !TARGET_OS_IOS
    if (!web.superview.isFlipped) y = web.superview.bounds.size.height - y - h;
#endif
    web.frame = CGRectMake(x,y,w,h);
    web.hidden = w <= 0 || h <= 0;
}

void giodeWKCommand(void *ptr, int op, const char *text) {
    GiodeBrowser *web = (__bridge GiodeBrowser *)ptr;
    NSString *value = [NSString stringWithUTF8String:text];
    switch (op) {
        case 0: {
            NSURL *url = [NSURL URLWithString:value];
            if (url) [web loadRequest:[NSURLRequest requestWithURL:url]];
            else giodeWKEvent(web.token, 2, "Invalid URL");
            break;
        }
        case 1: [web loadHTMLString:value baseURL:nil]; break;
        case 2: [web goBack]; break;
        case 3: [web goForward]; break;
        case 4: [web reload]; break;
        case 5: [web stopLoading]; break;
    }
}

void giodeWKClose(void *ptr) {
    GiodeBrowser *web = (__bridge_transfer GiodeBrowser *)ptr;
    web.navigationDelegate = nil;
    [web stopLoading];
    [web removeFromSuperview];
}

void giodeWKEval(void *ptr, const char *script, uintptr_t reply) {
    GiodeBrowser *web = (__bridge GiodeBrowser *)ptr;
    [web evaluateJavaScript:[NSString stringWithUTF8String:script] completionHandler:^(id result, NSError *error) {
        if (error)
            giodeWKScriptResult(reply, NULL, (char *)error.localizedDescription.UTF8String);
        else if ([result isKindOfClass:[NSString class]])
            giodeWKScriptResult(reply, (char *)[result UTF8String], NULL);
        else
            giodeWKScriptResult(reply, NULL, "JavaScript must return a string");
    }];
}
