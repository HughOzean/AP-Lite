#import <AppKit/AppKit.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <string.h>

// Each call completes after Launch Services accepts the change or the user
// dismisses the confirmation. The pointer is owned by the Go caller.
char *apliteSetDefault(const char *extension) {
    @autoreleasepool {
        if ([NSThread isMainThread]) {
            return strdup("File associations must be requested from a background thread.");
        }
        NSBundle *bundle = [NSBundle mainBundle];
        if (![[bundle bundleIdentifier] isEqualToString:@"com.aplite.player"]) {
            return strdup("Open the installed AP Lite.app bundle to set default file types.");
        }
        if (@available(macOS 12.0, *)) {
            NSString *ext = [NSString stringWithUTF8String:extension];
            UTType *type = [UTType typeWithFilenameExtension:ext];
            if (!type || type.isDynamic) {
                return strdup("The file type has not been registered with Launch Services. Reopen the installed app and retry.");
            }
            dispatch_semaphore_t finished = dispatch_semaphore_create(0);
            __block char *result = NULL;
            dispatch_async(dispatch_get_main_queue(), ^{
                NSWorkspace *workspace = [NSWorkspace sharedWorkspace];
                NSURL *appURL = bundle.bundleURL;
                if ([[workspace URLForApplicationToOpenContentType:type] isEqual:appURL]) {
                    dispatch_semaphore_signal(finished);
                    return;
                }
                [workspace setDefaultApplicationAtURL:appURL toOpenContentType:type completionHandler:^(NSError *error) {
                    if (error) {
                        result = strdup(error.localizedDescription.UTF8String);
                    }
                    dispatch_semaphore_signal(finished);
                }];
            });
            dispatch_semaphore_wait(finished, DISPATCH_TIME_FOREVER);
#if !OS_OBJECT_USE_OBJC || !__has_feature(objc_arc)
            dispatch_release(finished);
#endif
            return result;
        }
        return strdup("Use Finder > Get Info > Open with > Change All on this macOS version.");
    }
}
