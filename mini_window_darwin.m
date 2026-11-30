#import <AppKit/AppKit.h>

// NSApp also owns the lyrics panel and file dialogs. Only operate on Wails' main window.
static NSWindow *playerWindow(void) {
    Class playerClass = NSClassFromString(@"WailsWindow");
    for (NSWindow *window in [NSApp windows]) {
        if ([window isKindOfClass:playerClass]) return window;
    }
    return nil;
}

static NSRect onScreen(NSRect frame, NSScreen *fallback) {
    NSScreen *screen = fallback ?: [NSScreen mainScreen];
    CGFloat best = 0;
    for (NSScreen *candidate in [NSScreen screens]) {
        NSRect intersection = NSIntersectionRect(candidate.visibleFrame, frame);
        CGFloat area = NSWidth(intersection) * NSHeight(intersection);
        if (area > best) { best = area; screen = candidate; }
    }
    if (!screen) return frame;
    NSRect work = screen.visibleFrame;
    frame.size.width = MIN(NSWidth(frame), NSWidth(work));
    frame.size.height = MIN(NSHeight(frame), NSHeight(work));
    frame.origin.x = MAX(NSMinX(work), MIN(NSMinX(frame), NSMaxX(work) - NSWidth(frame)));
    frame.origin.y = MAX(NSMinY(work), MIN(NSMinY(frame), NSMaxY(work) - NSHeight(frame)));
    return frame;
}

int apliteSetMini(int enabled, int width, int height) {
    static NSRect normal, mini;
    static NSSize minSize, maxSize;
    static BOOL wasZoomed, wasFullscreen, leavingFullscreen;
    static NSWindowStyleMask normalStyle;
    static NSWindowCollectionBehavior normalBehavior;
    static id fullscreenObserver;
    __block int result = 0;
    void (^apply)(void) = ^{
        NSWindow *w = playerWindow();
        if (!w) { result = 1; return; }
        if (leavingFullscreen) { result = 2; return; }
        if (enabled && (w.styleMask & NSWindowStyleMaskFullScreen)) {
            wasFullscreen = YES;
            leavingFullscreen = YES;
            NSNotificationCenter *center = [NSNotificationCenter defaultCenter];
            fullscreenObserver = [center addObserverForName:NSWindowDidExitFullScreenNotification object:w queue:nil usingBlock:^(NSNotification *note) {
                leavingFullscreen = NO;
                [center removeObserver:fullscreenObserver];
                fullscreenObserver = nil;
            }];
            [w toggleFullScreen:nil];
            result = 2;
            return;
        }
        if (enabled) {
            wasZoomed = w.zoomed;
            if (wasZoomed) [w zoom:nil];
            normal = w.frame;
            minSize = w.minSize;
            maxSize = w.maxSize;
            normalStyle = w.styleMask;
            normalBehavior = w.collectionBehavior;
            NSRect bar = NSMakeRect(NSMinX(normal), NSMaxY(normal) - height, width, height);
            if (!NSIsEmptyRect(mini)) bar.origin = mini.origin;
            w.collectionBehavior = (normalBehavior & ~NSWindowCollectionBehaviorFullScreenPrimary) | NSWindowCollectionBehaviorFullScreenNone;
            w.styleMask = normalStyle & ~NSWindowStyleMaskResizable;
            w.minSize = bar.size;
            w.maxSize = bar.size;
            [w setFrame:onScreen(bar,w.screen) display:YES];
        } else {
            mini = w.frame;
            w.styleMask = normalStyle;
            w.collectionBehavior = normalBehavior;
            w.maxSize = maxSize;
            w.minSize = minSize;
            [w setFrame:onScreen(normal,w.screen) display:YES];
            if (wasZoomed && !w.zoomed) [w zoom:nil];
            if (wasFullscreen) {
                wasFullscreen = NO;
                [w toggleFullScreen:nil];
            }
        }
    };
    if ([NSThread isMainThread]) apply();
    else dispatch_sync(dispatch_get_main_queue(), apply);
    return result;
}
