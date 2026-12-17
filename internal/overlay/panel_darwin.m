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

static const NSStringDrawingOptions textOptions = NSStringDrawingUsesLineFragmentOrigin |
    NSStringDrawingUsesFontLeading;

@interface APLyricsView : NSView {
    NSAttributedString *_caption;
    CGFloat _textHeight, _scrollOffset;
}
- (NSSize)fitCaption:(NSString *)text within:(NSSize)limit;
@end

@implementation APLyricsView
- (BOOL)acceptsFirstMouse:(NSEvent *)event { return YES; }
- (void)mouseDown:(NSEvent *)event { [self.window performWindowDragWithEvent:event]; }

- (NSSize)fitCaption:(NSString *)text within:(NSSize)limit {
    if (![_caption.string isEqualToString:text]) _scrollOffset = 0;
    NSMutableParagraphStyle *paragraph = [[[NSMutableParagraphStyle alloc] init] autorelease];
    paragraph.alignment = NSTextAlignmentCenter;
    paragraph.lineBreakMode = NSLineBreakByWordWrapping;
    NSMutableDictionary *attrs = [NSMutableDictionary dictionaryWithDictionary:@{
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

    // Measure and draw the same attributed text, including fallback fonts and hard breaks.
    CGFloat width = limit.width;
    for (NSInteger size = 22; size >= 14; size -= 4) {
        attrs[NSFontAttributeName] = [NSFont systemFontOfSize:size weight:NSFontWeightSemibold];
        [_caption release];
        _caption = [[NSAttributedString alloc] initWithString:text attributes:attrs];
        NSSize maxText = NSMakeSize(MAX(1, limit.width-32), CGFLOAT_MAX);
        NSRect measured = [_caption boundingRectWithSize:maxText options:textOptions context:nil];
        if (NSWidth(measured) > maxText.width) {
            // Some unbroken tokens have no legal word break.
            [_caption release];
            paragraph.lineBreakMode = NSLineBreakByCharWrapping;
            _caption = [[NSAttributedString alloc] initWithString:text attributes:attrs];
            measured = [_caption boundingRectWithSize:maxText options:textOptions context:nil];
        }
        width = MIN(limit.width, MAX(540, ceil(NSWidth(measured))+36));
        NSSize finalText = NSMakeSize(MAX(1, width-32), CGFLOAT_MAX);
        _textHeight = ceil(NSHeight([_caption boundingRectWithSize:finalText options:textOptions context:nil]));
        if (_textHeight+20 <= limit.height) break;
    }
    CGFloat height = MIN(limit.height, MAX(52, _textHeight+20));
    _scrollOffset = MIN(_scrollOffset, MAX(0, _textHeight+20-height));
    [self setNeedsDisplay:YES];
    return NSMakeSize(width, height);
}

// Exceptionally long captions can still be read in full on small displays.
- (void)scrollWheel:(NSEvent *)event {
    CGFloat delta = event.scrollingDeltaY * (event.hasPreciseScrollingDeltas ? 1 : 18);
    CGFloat limit = MAX(0, _textHeight+20-NSHeight(self.bounds));
    _scrollOffset = MAX(0, MIN(limit, _scrollOffset-delta));
    [self setNeedsDisplay:YES];
}

- (void)drawRect:(NSRect)dirtyRect {
    NSRectFillUsingOperation(dirtyRect, NSCompositingOperationClear);
    NSRect rect = NSInsetRect(self.bounds, 1, 1);
    NSBezierPath *background = [NSBezierPath bezierPathWithRoundedRect:rect xRadius:12 yRadius:12];
    [subtitleColor(style.background, style.alpha) setFill];
    [background fill];

    CGFloat height = NSHeight(self.bounds);
    CGFloat y = MIN(floor((height-_textHeight)/2), height-10-_textHeight) + _scrollOffset;
    NSRectClip(NSInsetRect(self.bounds, 8, 6));
    [_caption drawWithRect:NSMakeRect(16, y, MAX(1, NSWidth(self.bounds)-32), _textHeight)
                   options:textOptions context:nil];
}
- (void)dealloc { [_caption release]; [super dealloc]; }
@end

// All state below belongs to the AppKit main thread.
static APLyricsPanel *panel;
static APLyricsView *lyricsView;
static NSString *latest;
static BOOL enabled;

// Retain the user's bottom-center anchor even if a wide cue must shift away
// from an edge. A later short cue then returns to the original drag position.
static NSPoint anchor;
static BOOL fitting;

static void fitScreen(BOOL initial) {
    if (fitting) return;
    NSScreen *screen = (!initial ? panel.screen : nil) ?: [NSApp mainWindow].screen ?: [NSScreen mainScreen];
    if (!screen) return;
    NSRect work = screen.visibleFrame;
    if (initial || !NSPointInRect(anchor, screen.frame)) {
        anchor = NSMakePoint(NSMidX(work), NSMinY(work)+48);
    }
    NSSize limit = NSMakeSize(floor(NSWidth(work)*0.9), floor(NSHeight(work)*0.9));
    NSSize size = [lyricsView fitCaption:latest ?: @"" within:limit];
    CGFloat x = MAX(NSMinX(work), MIN(anchor.x-size.width/2, NSMaxX(work)-size.width));
    CGFloat y = MAX(NSMinY(work), MIN(anchor.y, NSMaxY(work)-size.height));
    NSRect target = NSMakeRect(floor(x), floor(y), size.width, size.height);
    if (NSEqualRects(panel.frame, target)) return;
    fitting = YES;
    [panel setFrame:target display:YES];
    fitting = NO;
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
    [[NSNotificationCenter defaultCenter] addObserverForName:NSWindowDidMoveNotification
        object:panel queue:nil usingBlock:^(NSNotification *note) {
            if (!fitting) anchor = NSMakePoint(NSMidX(panel.frame), NSMinY(panel.frame));
        }];
    [[NSNotificationCenter defaultCenter] addObserverForName:NSWindowDidChangeScreenNotification
        object:panel queue:nil usingBlock:^(NSNotification *note) {
            if (fitting) return;
            anchor = NSMakePoint(NSMidX(panel.frame), NSMinY(panel.frame));
            fitScreen(NO);
        }];
    [[NSNotificationCenter defaultCenter] addObserverForName:NSApplicationDidChangeScreenParametersNotification
        object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) { fitScreen(NO); }];
}

// Showing a new line must not switch applications or steal keyboard focus.
static void updatePanel(void) {
    if (!enabled || latest.length == 0) {
        if (panel.visible) [panel orderOut:nil];
        return;
    }
    [lyricsView setAccessibilityValue:latest];
    fitScreen(NO);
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
        if (panel.visible) fitScreen(NO);
    });
}
