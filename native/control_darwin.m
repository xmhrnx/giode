//go:build darwin && cgo

#import <TargetConditionals.h>
@import MapKit;
@import PDFKit;
@import AVKit;
@import AVFoundation;
@import QuartzCore;
#include <string.h>
#include "_cgo_export.h"

#if TARGET_OS_IOS
@import UIKit;
#define GNView UIView
#else
@import AppKit;
#define GNView NSView
#endif

// Each control has a clipping parent so scrolling a field does not reflow
// its text or change the coordinates used for native hit testing.
#if TARGET_OS_IOS
@interface GNControl : NSObject <UIPickerViewDataSource, UIPickerViewDelegate>
@property(nonatomic, strong) AVPlayerViewController *player;
@property(nonatomic, weak) UIViewController *host;
#else
@interface GNControl : NSObject
@property(nonatomic, strong) AVPlayerView *player;
#endif
@property(nonatomic, strong) GNView *clip;
@property(nonatomic, strong) GNView *view;
@property(nonatomic, strong) NSArray *options;
@property(nonatomic, strong) NSString *kind;
@property(nonatomic, strong) NSDateFormatter *format;
@property(nonatomic, strong) AVCaptureSession *session;
@property(nonatomic, strong) AVCaptureVideoPreviewLayer *preview;
@property(nonatomic) uint64_t token;
@property(nonatomic) BOOL updating;
@end

#define KIND(s) [self.kind isEqualToString:@s]
@implementation GNControl

- (void)emit:(NSString *)value {
    if (!self.updating && self.token)
        giodeAppleControlEvent(self.token, (char *)[(value ?: @"") UTF8String]);
}
- (void)changed:(id)sender {
    NSString *value = @"";
#if TARGET_OS_IOS
    if (KIND("checkbox") || KIND("switch"))
        value = [(UISwitch *)sender isOn] ? @"true" : @"false";
    else if (KIND("slider"))
        value = @([(UISlider *)sender value]).stringValue;
    else if (KIND("segments"))
        value = @([(UISegmentedControl *)sender selectedSegmentIndex]).stringValue;
    else if (KIND("text") || KIND("password") || KIND("search"))
        value = [(UITextField *)sender text];
    else if (KIND("date") || KIND("time") || KIND("calendar"))
        value = [self.format stringFromDate:[(UIDatePicker *)sender date]];
#else
    if (KIND("checkbox") || KIND("switch"))
        value = [(NSButton *)sender state] == NSControlStateValueOn ? @"true" : @"false";
    else if (KIND("slider"))
        value = @([(NSSlider *)sender floatValue]).stringValue;
    else if (KIND("segments"))
        value = @([(NSSegmentedControl *)sender selectedSegment]).stringValue;
    else if (KIND("select"))
        value = @([(NSPopUpButton *)sender indexOfSelectedItem]).stringValue;
    else if (KIND("date") || KIND("time") || KIND("calendar"))
        value = [self.format stringFromDate:[(NSDatePicker *)sender dateValue]];
#endif
    [self emit:value];
}
- (void)textChanged:(NSNotification *)note {
#if TARGET_OS_IOS
    [self emit:[(UITextView *)note.object text]];
#else
    if (KIND("textarea"))
        [self emit:[(NSTextView *)note.object string]];
    else
        [self emit:[(NSTextField *)note.object stringValue]];
#endif
}
#if TARGET_OS_IOS
- (NSInteger)numberOfComponentsInPickerView:(UIPickerView *)picker {
    return 1;
}
- (NSInteger)pickerView:(UIPickerView *)picker numberOfRowsInComponent:(NSInteger)component {
    return self.options.count;
}
- (NSString *)pickerView:(UIPickerView *)picker
             titleForRow:(NSInteger)row
            forComponent:(NSInteger)component {
    return self.options[row];
}
- (void)pickerView:(UIPickerView *)picker didSelectRow:(NSInteger)row inComponent:(NSInteger)component {
    [self emit:@(row).stringValue];
}
#endif

- (GNView *)makeView {
    if (KIND("map"))
        return [MKMapView new];
    if (KIND("pdf")) {
        PDFView *pdf = [PDFView new];
        pdf.autoScales = YES;
        return pdf;
    }
    if (KIND("video")) {
#if TARGET_OS_IOS
        self.player = [AVPlayerViewController new];
        [self.host addChildViewController:self.player];
        return self.player.view;
#else
        self.player = [AVPlayerView new];
        return self.player;
#endif
    }
    if (KIND("camera")) {
        if ([AVCaptureDevice authorizationStatusForMediaType:AVMediaTypeVideo] !=
            AVAuthorizationStatusAuthorized)
            return nil;
        AVCaptureDevice *device = [AVCaptureDevice defaultDeviceWithMediaType:AVMediaTypeVideo];
        if (!device)
            return nil;
        AVCaptureDeviceInput *input = [AVCaptureDeviceInput deviceInputWithDevice:device error:NULL];
        self.session = [AVCaptureSession new];
        if (!input || ![self.session canAddInput:input])
            return nil;
        [self.session addInput:input];
        self.preview = [AVCaptureVideoPreviewLayer layerWithSession:self.session];
        self.preview.videoGravity = AVLayerVideoGravityResizeAspect;
        GNView *v = [GNView new];
#if !TARGET_OS_IOS
        v.wantsLayer = YES;
#endif
        [v.layer addSublayer:self.preview];
        return v;
    }
    if (KIND("date") || KIND("time") || KIND("calendar")) {
        self.format = [NSDateFormatter new];
        self.format.locale = [NSLocale localeWithLocaleIdentifier:@"en_US_POSIX"];
        self.format.dateFormat = KIND("time") ? @"HH:mm" : @"yyyy-MM-dd";
    }
#if TARGET_OS_IOS
    UIControl *v = nil;
    UIControlEvents events = UIControlEventValueChanged;
    if (KIND("button") || KIND("floating")) {
        v = [UIButton buttonWithType:UIButtonTypeSystem];
        events = UIControlEventTouchUpInside;
    } else if (KIND("text") || KIND("search") || KIND("password")) {
        UITextField *field = [UITextField new];
        field.secureTextEntry = KIND("password");
        field.borderStyle = UITextBorderStyleRoundedRect;
        if (KIND("search"))
            field.returnKeyType = UIReturnKeySearch;
        events = UIControlEventEditingChanged;
        v = field;
    } else if (KIND("textarea")) {
        UITextView *area = [UITextView new];
        [NSNotificationCenter.defaultCenter addObserver:self
                                               selector:@selector(textChanged:)
                                                   name:UITextViewTextDidChangeNotification
                                                 object:area];
        return area;
    } else if (KIND("switch") || KIND("checkbox"))
        v = [UISwitch new];
    else if (KIND("slider"))
        v = [UISlider new];
    else if (KIND("progress"))
        return [UIProgressView new];
    else if (KIND("segments"))
        v = [UISegmentedControl new];
    else if (KIND("select")) {
        UIPickerView *picker = [UIPickerView new];
        picker.delegate = self;
        picker.dataSource = self;
        return picker;
    } else if (self.format) {
        UIDatePicker *picker = [UIDatePicker new];
        picker.datePickerMode = KIND("time") ? UIDatePickerModeTime : UIDatePickerModeDate;
        if (@available(iOS 14.0, *))
            picker.preferredDatePickerStyle =
                KIND("calendar") ? UIDatePickerStyleInline : UIDatePickerStyleCompact;
        v = picker;
    }
    [v addTarget:self action:@selector(changed:) forControlEvents:events];
    return v;
#else
    NSControl *v = nil;
    if (KIND("button") || KIND("floating"))
        v = [NSButton buttonWithTitle:@"" target:self action:@selector(changed:)];
    else if (KIND("switch") || KIND("checkbox")) {
        if (@available(macOS 10.15, *)) {
            if (KIND("switch"))
                v = [NSSwitch new];
        }
        if (!v)
            v = [NSButton checkboxWithTitle:@"" target:self action:@selector(changed:)];
    } else if (KIND("text") || KIND("password") || KIND("search")) {
        NSTextField *field = KIND("password") ? [NSSecureTextField new]
                             : KIND("search") ? [NSSearchField new]
                                              : [NSTextField new];
        field.editable = YES;
        [NSNotificationCenter.defaultCenter addObserver:self
                                               selector:@selector(textChanged:)
                                                   name:NSControlTextDidChangeNotification
                                                 object:field];
        return field;
    } else if (KIND("textarea")) {
        NSTextView *area = [NSTextView new];
        area.richText = NO;
        [NSNotificationCenter.defaultCenter addObserver:self
                                               selector:@selector(textChanged:)
                                                   name:NSTextDidChangeNotification
                                                 object:area];
        return area;
    } else if (KIND("select"))
        v = [[NSPopUpButton alloc] initWithFrame:NSZeroRect pullsDown:NO];
    else if (KIND("segments"))
        v = [NSSegmentedControl new];
    else if (KIND("slider"))
        v = [NSSlider sliderWithValue:0 minValue:0 maxValue:1 target:self action:@selector(changed:)];
    else if (KIND("progress")) {
        NSProgressIndicator *bar = [NSProgressIndicator new];
        bar.indeterminate = NO;
        bar.maxValue = 1;
        return bar;
    } else if (self.format) {
        NSDatePicker *picker = [NSDatePicker new];
        picker.datePickerStyle =
            KIND("calendar") ? NSDatePickerStyleClockAndCalendar : NSDatePickerStyleTextFieldAndStepper;
        picker.datePickerElements =
            KIND("time") ? NSDatePickerElementFlagHourMinute : NSDatePickerElementFlagYearMonthDay;
        v = picker;
    }
    v.target = self;
    v.action = @selector(changed:);
    return v;
#endif
}

- (BOOL)apply:(NSDictionary *)p write:(BOOL)write {
    NSString *label = p[@"Label"], *value = p[@"Value"], *hint = p[@"Placeholder"];
    NSString *name = p[@"AccessibilityLabel"];
    if (!name.length)
        name = label;
    BOOL enabled = ![p[@"Disabled"] boolValue], dark = [p[@"Dark"] boolValue];
    CGFloat font = [p[@"FontSize"] doubleValue];
    NSArray *items = [p[@"Options"] isKindOfClass:NSArray.class] ? p[@"Options"] : @[];
    GNView *v = self.view;
    if (KIND("map") && write) {
        NSArray *coords = [value componentsSeparatedByString:@","];
        if (coords.count != 2)
            return NO;
        [(MKMapView *)v setCenterCoordinate:CLLocationCoordinate2DMake([coords[0] doubleValue],
                                                                       [coords[1] doubleValue])];
    }
    if (KIND("pdf") && write) {
        NSURL *url = [NSURL URLWithString:value];
        if (!url.isFileURL)
            return NO;
        PDFDocument *doc = [[PDFDocument alloc] initWithURL:url];
        if (!doc)
            return NO;
        [(PDFView *)v setDocument:doc];
    }
    if (KIND("video") && write) {
        NSURL *url = [NSURL URLWithString:value];
        if (!url)
            return NO;
        self.player.player = [AVPlayer playerWithURL:url];
    }
    NSDate *date = self.format ? [self.format dateFromString:value] : nil;
#if TARGET_OS_IOS
    if (@available(iOS 13.0, *))
        v.overrideUserInterfaceStyle = dark ? UIUserInterfaceStyleDark : UIUserInterfaceStyleLight;
    v.userInteractionEnabled = enabled;
    if (name.length)
        v.accessibilityLabel = name;
    if ([v isKindOfClass:UIControl.class])
        [(UIControl *)v setEnabled:enabled];
    if ([v isKindOfClass:UIButton.class]) {
        [(UIButton *)v setTitle:label forState:UIControlStateNormal];
        if (font > 0)
            ((UIButton *)v).titleLabel.font = [UIFont systemFontOfSize:font];
    } else if ([v isKindOfClass:UITextField.class]) {
        UITextField *field = (UITextField *)v;
        field.placeholder = hint;
        if (font > 0)
            field.font = [UIFont systemFontOfSize:font];
        if (write && ![field.text isEqualToString:value])
            field.text = value;
    } else if (KIND("textarea")) {
        UITextView *field = (UITextView *)v;
        if (font > 0)
            field.font = [UIFont systemFontOfSize:font];
        if (write && ![field.text isEqualToString:value])
            field.text = value;
    } else if (KIND("segments")) {
        UISegmentedControl *s = (UISegmentedControl *)v;
        if (![items isEqual:self.options]) {
            [s removeAllSegments];
            for (NSString *item in items)
                [s insertSegmentWithTitle:item atIndex:s.numberOfSegments animated:NO];
        }
        if (write || ![items isEqual:self.options])
            s.selectedSegmentIndex = value.integerValue;
    } else if (KIND("select")) {
        UIPickerView *picker = (UIPickerView *)v;
        self.options = items;
        [picker reloadAllComponents];
        if (value.integerValue >= 0 && value.integerValue < items.count)
            [picker selectRow:value.integerValue inComponent:0 animated:NO];
    } else if (write && date)
        [(UIDatePicker *)v setDate:date];
    else if (write && [v isKindOfClass:UISwitch.class])
        [(UISwitch *)v setOn:value.boolValue];
    else if (write && KIND("slider"))
        [(UISlider *)v setValue:value.floatValue];
    else if (write && KIND("progress"))
        [(UIProgressView *)v setProgress:value.floatValue];
#else
    if (@available(macOS 10.14, *))
        v.appearance =
            [NSAppearance appearanceNamed:dark ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua];
    if (name.length)
        [v setAccessibilityLabel:name];
    if ([v isKindOfClass:NSControl.class]) {
        NSControl *control = (NSControl *)v;
        control.enabled = enabled;
        if (font > 0)
            control.font = [NSFont systemFontOfSize:font];
    }
    if (KIND("select")) {
        NSPopUpButton *menu = (NSPopUpButton *)v;
        [menu removeAllItems];
        [menu addItemsWithTitles:items];
        if (value.integerValue >= 0 && value.integerValue < items.count)
            [menu selectItemAtIndex:value.integerValue];
    } else if (KIND("segments")) {
        NSSegmentedControl *s = (NSSegmentedControl *)v;
        s.segmentCount = items.count;
        for (NSInteger i = 0; i < items.count; i++)
            [s setLabel:items[i] forSegment:i];
        if (write || ![items isEqual:self.options])
            s.selectedSegment = value.integerValue;
    } else if ([v isKindOfClass:NSTextField.class]) {
        NSTextField *field = (NSTextField *)v;
        field.placeholderString = hint;
        if (write && ![field.stringValue isEqualToString:value])
            field.stringValue = value;
    } else if (KIND("textarea")) {
        NSTextView *field = (NSTextView *)v;
        field.editable = enabled;
        if (font > 0)
            field.font = [NSFont systemFontOfSize:font];
        if (write && ![field.string isEqualToString:value])
            field.string = value;
    } else if (write && date)
        [(NSDatePicker *)v setDateValue:date];
    else if (write && KIND("progress"))
        [(NSProgressIndicator *)v setDoubleValue:value.doubleValue];
    else if (write && KIND("slider"))
        [(NSSlider *)v setDoubleValue:value.doubleValue];
    if ([v isKindOfClass:NSButton.class] && !KIND("select"))
        [(NSButton *)v setTitle:label];
    if (write && (KIND("checkbox") || KIND("switch")))
        [(NSButton *)v setState:value.boolValue ? NSControlStateValueOn : NSControlStateValueOff];
#endif
    self.options = items;
    return YES;
}
@end

void *gn_apple_create(uintptr_t parent, uint64_t token, const char *kind) {
    GNControl *c = [GNControl new];
    c.token = token;
    c.kind = [NSString stringWithUTF8String:kind];
    c.clip = [GNView new];
    c.clip.hidden = YES;
#if TARGET_OS_IOS
    c.host = (__bridge UIViewController *)(void *)parent;
    GNView *host = c.host.view;
    c.clip.clipsToBounds = YES;
#else
    GNView *host = (__bridge NSView *)(void *)parent;
    c.clip.wantsLayer = YES;
    c.clip.layer.masksToBounds = YES;
#endif
    c.view = [c makeView];
    if (!c.view)
        return NULL;
    [c.clip addSubview:c.view];
    [host addSubview:c.clip];
#if TARGET_OS_IOS
    [c.player didMoveToParentViewController:c.host];
#endif
    return (__bridge_retained void *)c;
}

int gn_apple_apply(void *ptr, const char *raw, int write) {
    GNControl *c = (__bridge GNControl *)ptr;
    NSData *data = [NSData dataWithBytes:raw length:strlen(raw)];
    NSDictionary *props = [NSJSONSerialization JSONObjectWithData:data options:0 error:NULL];
    c.updating = YES;
    BOOL success = [c apply:props write:write];
    c.updating = NO;
    return success;
}
void gn_apple_place(void *ptr, double x, double y, double w, double h, double dx, double dy, double width,
                    double height) {
    GNControl *c = (__bridge GNControl *)ptr;
#if !TARGET_OS_IOS
    if (!c.clip.superview.isFlipped)
        y = c.clip.superview.bounds.size.height - y - h;
    if (!c.clip.isFlipped)
        dy = h - dy - height;
#endif
    c.clip.frame = CGRectMake(x, y, w, h);
    c.view.frame = CGRectMake(dx, dy, width, height);
    c.preview.frame = c.view.bounds;
    BOOL hide = w <= 0 || h <= 0;
    c.clip.hidden = hide;
    if (hide)
        [c.player.player pause];
    if (c.session && c.session.running == hide) {
        if (hide)
            [c.session stopRunning];
        else
            [c.session startRunning];
    }
}
void gn_apple_focus(void *ptr) {
    GNControl *c = (__bridge GNControl *)ptr;
#if TARGET_OS_IOS
    [c.view becomeFirstResponder];
#else
    [c.view.window makeFirstResponder:c.view];
#endif
}
uintptr_t gn_apple_handle(void *ptr) {
    GNControl *c = (__bridge GNControl *)ptr;
    return (uintptr_t)(__bridge void *)c.view;
}
void gn_apple_close(void *ptr) {
    GNControl *c = (__bridge_transfer GNControl *)ptr;
    c.token = 0;
    [NSNotificationCenter.defaultCenter removeObserver:c];
    [c.player.player pause];
    [c.session stopRunning];
#if TARGET_OS_IOS
    [c.player willMoveToParentViewController:nil];
#endif
    [c.clip removeFromSuperview];
#if TARGET_OS_IOS
    [c.player removeFromParentViewController];
#endif
}
