#import <AppKit/AppKit.h>

@interface APLyricsPanel : NSPanel
@end

@implementation APLyricsPanel
- (BOOL)canBecomeKeyWindow { return NO; }
- (BOOL)canBecomeMainWindow { return NO; }
@end

@interface APLyricsView : NSView
@property (copy) NSString *line;
@end

@implementation APLyricsView
- (BOOL)acceptsFirstMouse:(NSEvent *)event { return YES; }
- (void)mouseDown:(NSEvent *)event { [self.window performWindowDragWithEvent:event]; }
- (void)drawRect:(NSRect)dirtyRect {
    NSRect rect = NSInsetRect(self.bounds, 1, 1);
    NSBezierPath *background = [NSBezierPath bezierPathWithRoundedRect:rect xRadius:12 yRadius:12];
    [[NSColor colorWithCalibratedWhite:0.16 alpha:0.92] setFill];
    [background fill];
    [[NSColor colorWithCalibratedWhite:0.55 alpha:0.34] setStroke];
    [background stroke];

    NSMutableParagraphStyle *paragraph = [[[NSMutableParagraphStyle alloc] init] autorelease];
    paragraph.alignment = NSTextAlignmentCenter;
    paragraph.lineBreakMode = NSLineBreakByTruncatingTail;
    NSDictionary *attrs = @{
        NSFontAttributeName: [NSFont systemFontOfSize:22 weight:NSFontWeightSemibold],
        NSForegroundColorAttributeName: [NSColor colorWithCalibratedRed:0.94 green:0.71 blue:0.52 alpha:1],
        NSParagraphStyleAttributeName: paragraph
    };
    CGFloat h = ceil([self.line sizeWithAttributes:attrs].height);
    [self.line drawInRect:NSMakeRect(16, floor((NSHeight(rect)-h)/2), NSWidth(rect)-32, h) withAttributes:attrs];
}
- (void)dealloc { [_line release]; [super dealloc]; }
@end

// All state below belongs to the AppKit main thread.
static APLyricsPanel *panel;
static APLyricsView *lyricsView;
static NSString *latest;
static BOOL enabled;

static void fitScreen(BOOL initial) {
    NSScreen *screen = (!initial ? panel.screen : nil) ?: [NSApp mainWindow].screen ?: [NSScreen mainScreen];
    if (!screen) return;
    NSRect work = screen.visibleFrame;
    CGFloat width = MIN(540, MAX(1, NSWidth(work)-24));
    CGFloat height = 52;
    NSPoint old = panel.frame.origin;
    CGFloat x = initial ? NSMidX(work)-width/2 : old.x;
    CGFloat y = initial ? NSMinY(work)+48 : old.y;
    x = MAX(NSMinX(work), MIN(x, NSMaxX(work)-width));
    y = MAX(NSMinY(work), MIN(y, NSMaxY(work)-height));
    [panel setFrame:NSMakeRect(floor(x),floor(y),width,height) display:YES];
}

static void makePanel(void) {
    if (panel) return;
    panel = [[APLyricsPanel alloc] initWithContentRect:NSMakeRect(0,0,540,52)
        styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel
        backing:NSBackingStoreBuffered defer:NO];
    panel.title = @"AP Lite Lyrics";
    panel.level = NSFloatingWindowLevel + 1;
    panel.hidesOnDeactivate = NO;
    panel.canHide = NO;
    panel.releasedWhenClosed = NO;
    panel.opaque = NO;
    panel.backgroundColor = NSColor.clearColor;
    panel.hasShadow = YES;
    panel.excludedFromWindowsMenu = YES;
    panel.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces |
        NSWindowCollectionBehaviorFullScreenAuxiliary | NSWindowCollectionBehaviorIgnoresCycle;
    lyricsView = [[[APLyricsView alloc] initWithFrame:NSMakeRect(0,0,540,52)] autorelease];
    [lyricsView setAccessibilityElement:YES];
    [lyricsView setAccessibilityRole:NSAccessibilityStaticTextRole];
    panel.contentView = lyricsView;
    fitScreen(YES);
    [[NSNotificationCenter defaultCenter] addObserverForName:NSApplicationDidChangeScreenParametersNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) { fitScreen(NO); }];
}

// Showing a new line must not switch applications or steal keyboard focus.
static void updatePanel(void) {
    if (!enabled || latest.length == 0) {
        if (panel.visible) [panel orderOut:nil];
        return;
    }
    lyricsView.line = latest;
    [lyricsView setAccessibilityValue:latest];
    [lyricsView setNeedsDisplay:YES];
    if (!panel.visible) [panel orderFrontRegardless];
}

int apLyricsVisible(int show) {
    if (!NSApp) return !show;
    __block BOOL ok = YES;
    void (^change)(void) = ^{
        enabled = show != 0;
        if (enabled) makePanel();
        ok = !enabled || panel != nil;
        updatePanel();
    };
    if ([NSThread isMainThread]) change();
    else if (show) dispatch_sync(dispatch_get_main_queue(), change);
    else {
        // App shutdown can already be unwinding AppKit's event loop.
        dispatch_async(dispatch_get_main_queue(), change);
        return 1;
    }
    return ok;
}

void apLyricsText(const char *text) {
    NSString *copy = [[NSString alloc] initWithUTF8String:text];
    // A copy of this block retains the Objective-C string until it is displayed.
    dispatch_async(dispatch_get_main_queue(), ^{
        if (![latest isEqualToString:copy]) {
            [latest release];
            latest = [copy copy];
            updatePanel();
        }
    });
    [copy release];
}
