//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework UserNotifications
#import <Cocoa/Cocoa.h>
#import <UserNotifications/UserNotifications.h>
#include <stdlib.h>

static int sendNativeMacNotification(const char *cTitle, const char *cBody, const char *cURL) {
    @autoreleasepool {
        NSBundle *bundle = [NSBundle mainBundle];
        if (!bundle || ![bundle bundleIdentifier]) {
            // UNUserNotificationCenter requires a valid .app bundle identifier.
            return 0;
        }

        NSString *title = (cTitle && cTitle[0] != '\0') ? [NSString stringWithUTF8String:cTitle] : @"ntfy";
        if (!title) {
            title = @"ntfy";
        }
        NSString *body = cBody ? [NSString stringWithUTF8String:cBody] : @"";
        if (!body) {
            body = @"";
        }
        NSString *urlStr = nil;
        if (cURL && cURL[0] != '\0') {
            urlStr = [NSString stringWithUTF8String:cURL];
        }

        UNUserNotificationCenter *center = [UNUserNotificationCenter currentNotificationCenter];
        [center requestAuthorizationWithOptions:(UNAuthorizationOptionAlert | UNAuthorizationOptionSound)
                              completionHandler:^(BOOL granted, NSError * _Nullable error) {
            @autoreleasepool {
                if (!granted || error != nil) {
                    return;
                }
                UNMutableNotificationContent *content = [[UNMutableNotificationContent alloc] init];
                content.title = title;
                content.body = body;
                content.sound = [UNNotificationSound defaultSound];
                if (urlStr != nil && [urlStr length] > 0) {
                    content.userInfo = @{@"clickURL": urlStr};
                }
                NSString *reqId = [[NSUUID UUID] UUIDString];
                UNNotificationRequest *req = [UNNotificationRequest requestWithIdentifier:reqId content:content trigger:nil];
                [center addNotificationRequest:req withCompletionHandler:nil];
                [content release];
            }
        }];
        return 1;
    }
}
*/
import "C"
import (
	"fmt"
	"os/exec"
	"unsafe"
)

// ShowNotification displays a native macOS notification via UserNotifications when
// running inside an .app bundle, or falls back to safe argv-based osascript.
func ShowNotification(title, message, clickURL string) error {
	safeTitle := SanitizeNotificationText(title, maxNotificationTitleRunes)
	safeMessage := SanitizeNotificationText(message, maxNotificationMessageRunes)
	safeURL, hasValidURL := ValidateClickURL(clickURL)

	cTitle := C.CString(safeTitle)
	cBody := C.CString(safeMessage)
	var cURL *C.char
	if hasValidURL {
		cURL = C.CString(safeURL)
	} else {
		cURL = C.CString("")
	}
	defer func() {
		C.free(unsafe.Pointer(cTitle))
		C.free(unsafe.Pointer(cBody))
		C.free(unsafe.Pointer(cURL))
	}()

	if C.sendNativeMacNotification(cTitle, cBody, cURL) == 1 {
		return nil
	}

	// Unbundled binary fallback: pass title/message as argv to avoid AppleScript/shell injection.
	cmd := exec.Command("osascript",
		"-e", "on run argv",
		"-e", "display notification (item 1 of argv) with title (item 2 of argv)",
		"-e", "end run",
		"--", safeMessage, safeTitle,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("macOS osascript notification failed: %w (%s)", err, string(out))
	}
	return nil
}
