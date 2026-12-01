#import <AppKit/AppKit.h>
#include <stdbool.h>
#include <stdint.h>

// Drawing and style updates are both confined to the AppKit main thread.
static struct {
    uint32_t background, foreground, outline;
    uint8_t alpha;
    bool shadow, stroke;
} style = {0x292929, 0xEFB585, 0x000000, 235, false, false};

static NSColor *subtitleColor(uint32_t rgb, uint8_t alpha) {
    return [NSColor colorWithSRGBRed:((rgb >> 16) & 255) / 255.0
                               green:((rgb >> 8) & 255) / 255.0
                                blue:(rgb & 255) / 255.0 alpha:alpha / 255.0];
}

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
    NSRectFillUsingOperation(dirtyRect, NSCompositingOperationClear);
    NSRect rect = NSInsetRect(self.bounds, 1, 1);
    NSBezierPath *background = [NSBezierPath bezierPathWithRoundedRect:rect xRadius:12 yRadius:12];
    [subtitleColor(style.background, style.alpha) setFill];
    [background fill];

    NSMutableParagraphStyle *paragraph = [[[NSMutableParagraphStyle alloc] init] autorelease];
    paragraph.alignment = NSTextAlignmentCenter;
    paragraph.lineBreakMode = NSLineBreakByTruncatingTail;
    NSMutableDictionary *attrs = [NSMutableDictionary dictionaryWithDictionary:@{
        NSFontAttributeName: [NSFont systemFontOfSize:22 weight:NSFontWeightSemibold],
        NSForegroundColorAttributeName: subtitleColor(style.foreground, 255),
        NSParagraphStyleAttributeName: paragraph
    }];
    if (style.stroke) {
        // Negative width draws the outline and the normal glyph fill together.
        attrs[NSStrokeWidthAttributeName] = @(-3.0);
        attrs[NSStrokeColorAttributeName] = subtitleColor(style.outline, 255);
    }
    if (style.shadow) {
        NSShadow *shadow = [[[NSShadow alloc] init] autorelease];
        shadow.shadowColor = [NSColor colorWithWhite:0 alpha:0.85];
        shadow.shadowOffset = NSMakeSize(0, -1);
        shadow.shadowBlurRadius = 3;
        attrs[NSShadowAttributeName] = shadow;
    }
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
    panel.hasShadow = NO;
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

void apLyricsStyle(uint32_t background, uint32_t foreground, uint32_t outline,
                   uint8_t alpha, bool shadow, bool stroke) {
    dispatch_async(dispatch_get_main_queue(), ^{
        style.background = background;
        style.foreground = foreground;
        style.outline = outline;
        style.alpha = alpha;
        style.shadow = shadow;
        style.stroke = stroke;
        [lyricsView setNeedsDisplay:YES];
    });
}
