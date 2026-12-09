//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdlib.h>

extern void goDarwinTraySettings(void);
extern void goDarwinTrayExit(void);

@interface NtfyTrayTarget : NSObject
- (void)onSettings:(id)sender;
- (void)onExit:(id)sender;
@end

@implementation NtfyTrayTarget
- (void)onSettings:(id)sender {
    goDarwinTraySettings();
}
- (void)onExit:(id)sender {
    goDarwinTrayExit();
}
@end

typedef struct {
    NSStatusBar *statusBar;
    NSStatusItem *statusItem;
    NSMenu *menu;
    NtfyTrayTarget *target;
    int initialized;
} DarwinTrayState;

static DarwinTrayState gTray = {nil, nil, nil, nil, 0};

static int darwinTrayInit(const void *iconBytes, int iconLen, const char *tooltip, int useTemplate, char **errOut) {
    @autoreleasepool {
        if (![NSThread isMainThread]) {
            *errOut = strdup("macOS menu bar must be initialized on the main OS thread");
            return 0;
        }

        NSApplication *app = [NSApplication sharedApplication];
        if (!app) {
            *errOut = strdup("[NSApplication sharedApplication] returned nil");
            return 0;
        }
        [app setActivationPolicy:NSApplicationActivationPolicyAccessory];
        [app finishLaunching];

        NSStatusBar *bar = [NSStatusBar systemStatusBar];
        if (!bar) {
            *errOut = strdup("[NSStatusBar systemStatusBar] returned nil");
            return 0;
        }

        NSStatusItem *item = [[bar statusItemWithLength:NSVariableStatusItemLength] retain];
        if (!item) {
            *errOut = strdup("[NSStatusBar statusItemWithLength:] returned nil");
            return 0;
        }
        if ([item respondsToSelector:@selector(setVisible:)]) {
            [item setVisible:YES];
        }

        NSStatusBarButton *btn = [item button];
        if (!btn) {
            [bar removeStatusItem:item];
            [item release];
            *errOut = strdup("NSStatusItem.button returned nil");
            return 0;
        }

        if (tooltip && tooltip[0] != '\0') {
            NSString *tip = [NSString stringWithUTF8String:tooltip];
            if (tip) {
                [btn setToolTip:tip];
            }
        }

        if (!iconBytes || iconLen <= 0) {
            [bar removeStatusItem:item];
            [item release];
            *errOut = strdup("menu bar icon PNG bytes are empty");
            return 0;
        }

        NSData *data = [NSData dataWithBytes:iconBytes length:(NSUInteger)iconLen];
        if (!data) {
            [bar removeStatusItem:item];
            [item release];
            *errOut = strdup("NSData creation from icon PNG failed");
            return 0;
        }

        NSImage *img = [[[NSImage alloc] initWithData:data] autorelease];
        if (!img || ![img isValid]) {
            [bar removeStatusItem:item];
            [item release];
            *errOut = strdup("NSImage failed to decode icon PNG");
            return 0;
        }

        [img setSize:NSMakeSize(18.0, 18.0)];
        [img setTemplate:(useTemplate ? YES : NO)];
        [btn setImage:img];
        [btn setImageScaling:NSImageScaleProportionallyDown];

        if (![btn image]) {
            [bar removeStatusItem:item];
            [item release];
            *errOut = strdup("NSStatusBarButton.image remained nil after setImage:");
            return 0;
        }

        NtfyTrayTarget *target = [[NtfyTrayTarget alloc] init];
        NSMenu *menu = [[NSMenu alloc] initWithTitle:@"ntfy"];
        [menu setAutoenablesItems:NO];

        NSMenuItem *settingsItem = [[[NSMenuItem alloc] initWithTitle:@"Settings"
                                                               action:@selector(onSettings:)
                                                        keyEquivalent:@""] autorelease];
        [settingsItem setTarget:target];
        [settingsItem setEnabled:YES];
        [menu addItem:settingsItem];

        [menu addItem:[NSMenuItem separatorItem]];

        NSMenuItem *exitItem = [[[NSMenuItem alloc] initWithTitle:@"Exit"
                                                           action:@selector(onExit:)
                                                    keyEquivalent:@""] autorelease];
        [exitItem setTarget:target];
        [exitItem setEnabled:YES];
        [menu addItem:exitItem];

        [item setMenu:menu];
        if ([item menu] != menu) {
            [bar removeStatusItem:item];
            [menu release];
            [target release];
            [item release];
            *errOut = strdup("NSStatusItem.menu attachment failed");
            return 0;
        }

        gTray.statusBar = bar;
        gTray.statusItem = item;
        gTray.menu = menu;
        gTray.target = target;
        gTray.initialized = 1;
        return 1;
    }
}

static void darwinTrayLogDiagnostics(void) {
    @autoreleasepool {
        if (!gTray.initialized || !gTray.statusItem) {
            NSLog(@"ntfy-client tray diagnostics: not initialized");
            return;
        }
        NSStatusBarButton *btn = [gTray.statusItem button];
        BOOL visible = YES;
        if ([gTray.statusItem respondsToSelector:@selector(isVisible)]) {
            visible = [gTray.statusItem isVisible];
        }
        NSRect frame = btn ? [btn frame] : NSZeroRect;
        NSSize imgSize = (btn && [btn image]) ? [[btn image] size] : NSZeroSize;
        BOOL isTemplate = (btn && [btn image]) ? [[btn image] isTemplate] : NO;
        NSLog(@"ntfy-client tray diagnostics: visible=%d button=%p frame=(%.1f,%.1f %.1fx%.1f) image=%p size=(%.1fx%.1f) template=%d menuItems=%ld",
              visible, btn, frame.origin.x, frame.origin.y, frame.size.width, frame.size.height,
              btn ? [btn image] : nil, imgSize.width, imgSize.height, isTemplate,
              gTray.menu ? (long)[gTray.menu numberOfItems] : -1L);
    }
}

static int darwinTrayRun(char **errOut) {
    @autoreleasepool {
        if (![NSThread isMainThread]) {
            *errOut = strdup("NSApp run must be called on the main OS thread");
            return 0;
        }
        if (!gTray.initialized) {
            *errOut = strdup("macOS menu bar tray is not initialized");
            return 0;
        }
        darwinTrayLogDiagnostics();
        [NSApp run];
        return 1;
    }
}

static void darwinTrayCleanupOnMain(void) {
    @autoreleasepool {
        if (gTray.statusBar && gTray.statusItem) {
            [gTray.statusItem setMenu:nil];
            [gTray.statusBar removeStatusItem:gTray.statusItem];
        }
        if (gTray.statusItem) {
            [gTray.statusItem release];
            gTray.statusItem = nil;
        }
        if (gTray.menu) {
            [gTray.menu release];
            gTray.menu = nil;
        }
        if (gTray.target) {
            [gTray.target release];
            gTray.target = nil;
        }
        gTray.statusBar = nil;
        gTray.initialized = 0;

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
}

static void darwinTrayRemove(void) {
    if ([NSThread isMainThread]) {
        darwinTrayCleanupOnMain();
        return;
    }
    dispatch_async(dispatch_get_main_queue(), ^{
        darwinTrayCleanupOnMain();
    });
}
*/
import "C"
import (
	"errors"
	"fmt"
	"log"
	"unsafe"
)

type darwinAppTray struct{}

func newAppTray() appTray {
	return &darwinAppTray{}
}

func (t *darwinAppTray) Init(icon []byte, tooltip string, onSettings func(), onExit func()) error {
	setDarwinTrayCallbacks(onSettings, onExit)

	var iconPtr unsafe.Pointer
	if len(icon) > 0 {
		iconPtr = unsafe.Pointer(&icon[0])
	}
	cTooltip := C.CString(tooltip)
	defer C.free(unsafe.Pointer(cTooltip))

	var cErr *C.char
	// Use template image mode (1) so macOS Light/Dark menu bars automatically tint the icon.
	ok := C.darwinTrayInit(iconPtr, C.int(len(icon)), cTooltip, 1, &cErr)
	if ok != 1 {
		msg := "unknown macOS tray initialization error"
		if cErr != nil {
			msg = C.GoString(cErr)
			C.free(unsafe.Pointer(cErr))
		}
		return errors.New(msg)
	}

	log.Printf("macOS Menu Bar initialized: NSStatusItem, button, template NSImage (18x18), and NSMenu attached.")
	return nil
}

func (t *darwinAppTray) Run() error {
	log.Printf("Starting macOS Cocoa NSApplication event loop...")
	var cErr *C.char
	if C.darwinTrayRun(&cErr) != 1 {
		msg := "unknown macOS event loop error"
		if cErr != nil {
			msg = C.GoString(cErr)
			C.free(unsafe.Pointer(cErr))
		}
		return fmt.Errorf("macOS menu bar run failed: %s", msg)
	}
	log.Printf("macOS Cocoa NSApplication event loop exited cleanly.")
	return nil
}

func (t *darwinAppTray) Remove() {
	C.darwinTrayRemove()
}
