//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static int darwinRunBackgroundAppLoop(void) {
    @autoreleasepool {
        if (![NSThread isMainThread]) {
            return 0;
        }
        NSApplication *app = [NSApplication sharedApplication];
        if (!app) {
            return 0;
        }
        [app setActivationPolicy:NSApplicationActivationPolicyAccessory];
        [app finishLaunching];
        [app run];
        return 1;
    }
}

static void darwinStopBackgroundAppLoop(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        @autoreleasepool {
            if (NSApp) {
                [NSApp stop:nil];
                NSEvent *wake = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
                                                   location:NSZeroPoint
                                              modifierFlags:0
                                                  timestamp:0
                                               windowNumber:0
                                                    context:nil
                                                    subtype:0
                                                      data1:0
                                                      data2:0];
                if (wake) {
                    [NSApp postEvent:wake atStart:YES];
                }
            }
        }
    });
}
*/
import "C"
import (
	"context"
	"log"
)

// runBackgroundEventLoop keeps the macOS Cocoa NSApplication event loop alive
// when the menu bar tray is unavailable so native notifications continue working.
func runBackgroundEventLoop(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			C.darwinStopBackgroundAppLoop()
		case <-done:
		}
	}()

	if C.darwinRunBackgroundAppLoop() != 1 {
		log.Printf("Warning: Cocoa background event loop unavailable; waiting on context cancellation.")
		<-ctx.Done()
	}
	close(done)
}
