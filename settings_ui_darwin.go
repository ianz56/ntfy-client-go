//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdlib.h>
#include <string.h>

extern int goValidateSubscriptionDarwin(const char *raw_server, const char *raw_topic, char **out_server, char **out_topic, char **out_err);

typedef struct {
    const char *server;
    const char *topic;
} DarwinSubItem;

@interface NtfySettingsController : NSObject <NSTableViewDataSource, NSTableViewDelegate, NSWindowDelegate>
@property (assign) NSWindow *window;
@property (assign) NSTableView *tableView;
@property (assign) NSTextField *serverField;
@property (assign) NSTextField *topicField;
@property (assign) NSButton *autoRunCheck;
@property (retain) NSMutableArray *items;
@property (assign) BOOL saved;
@property (retain) NSString *resultJSON;
@property (assign) BOOL resultAutoRun;
@end

@implementation NtfySettingsController

- (void)dealloc {
    [_items release];
    [_resultJSON release];
    [super dealloc];
}

- (NSInteger)numberOfRowsInTableView:(NSTableView *)tableView {
    return (NSInteger)[self.items count];
}

- (id)tableView:(NSTableView *)tableView objectValueForTableColumn:(NSTableColumn *)tableColumn row:(NSInteger)row {
    if (row < 0 || row >= (NSInteger)[self.items count]) return nil;
    NSDictionary *entry = [self.items objectAtIndex:(NSUInteger)row];
    return [entry objectForKey:[tableColumn identifier]];
}

- (void)showAlertTitle:(NSString *)title message:(NSString *)msg style:(NSAlertStyle)style {
    NSAlert *alert = [[NSAlert alloc] init];
    [alert setMessageText:title];
    [alert setInformativeText:msg];
    [alert setAlertStyle:style];
    [alert addButtonWithTitle:@"OK"];
    [alert runModal];
    [alert release];
}

- (void)onAdd:(id)sender {
    const char *rawServer = [[self.serverField stringValue] UTF8String];
    const char *rawTopic = [[self.topicField stringValue] UTF8String];
    char *normServer = NULL;
    char *normTopic = NULL;
    char *errMsg = NULL;

    if (!goValidateSubscriptionDarwin(rawServer ? rawServer : "", rawTopic ? rawTopic : "", &normServer, &normTopic, &errMsg)) {
        NSString *msg = errMsg ? [NSString stringWithUTF8String:errMsg] : @"Invalid subscription.";
        if (errMsg) free(errMsg);
        [self showAlertTitle:@"Validation" message:msg style:NSAlertStyleWarning];
        return;
    }

    NSString *s = [NSString stringWithUTF8String:normServer];
    NSString *t = [NSString stringWithUTF8String:normTopic];
    free(normServer);
    free(normTopic);

    for (NSDictionary *entry in self.items) {
        if ([[entry objectForKey:@"server"] isEqualToString:s] &&
            [[entry objectForKey:@"topic"] isEqualToString:t]) {
            [self showAlertTitle:@"Duplicate"
                         message:[NSString stringWithFormat:@"Subscription to %@/%@ already exists.", s, t]
                           style:NSAlertStyleWarning];
            return;
        }
    }

    [self.items addObject:@{@"server": s, @"topic": t}];
    [self.tableView reloadData];
    [self.topicField setStringValue:@""];
}

- (void)onRemove:(id)sender {
    NSInteger row = [self.tableView selectedRow];
    if (row < 0 || row >= (NSInteger)[self.items count]) {
        [self showAlertTitle:@"Selection" message:@"Please select a subscription to remove." style:NSAlertStyleInformational];
        return;
    }
    [self.items removeObjectAtIndex:(NSUInteger)row];
    [self.tableView reloadData];
}

- (void)onSave:(id)sender {
    NSError *err = nil;
    NSData *jsonData = [NSJSONSerialization dataWithJSONObject:self.items options:0 error:&err];
    if (!jsonData || err != nil) {
        [self showAlertTitle:@"Error" message:@"Failed to encode subscriptions." style:NSAlertStyleCritical];
        return;
    }
    self.resultJSON = [[[NSString alloc] initWithData:jsonData encoding:NSUTF8StringEncoding] autorelease];
    self.resultAutoRun = ([self.autoRunCheck state] == NSControlStateValueOn);
    self.saved = YES;
    [self.window close];
}

- (void)windowWillClose:(NSNotification *)notification {
    // Let runModalForWindow return so Go can save configuration and LaunchAgent state.
    // The -ui-mode helper exits normally after openSettingsWindow returns.
    [NSApp stopModal];
}

@end

static void showDarwinErrorAlert(const char *cTitle, const char *cMsg) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        [NSApp finishLaunching];
        [NSApp activateIgnoringOtherApps:YES];
        NSAlert *alert = [[NSAlert alloc] init];
        [alert setMessageText:[NSString stringWithUTF8String:cTitle]];
        [alert setInformativeText:[NSString stringWithUTF8String:cMsg]];
        [alert setAlertStyle:NSAlertStyleCritical];
        [alert addButtonWithTitle:@"OK"];
        [alert runModal];
        [alert release];
    }
}


static void showDarwinInfoAlert(const char *cTitle, const char *cMsg) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        [NSApp finishLaunching];
        [NSApp activateIgnoringOtherApps:YES];
        NSAlert *alert = [[NSAlert alloc] init];
        [alert setMessageText:[NSString stringWithUTF8String:cTitle]];
        [alert setInformativeText:[NSString stringWithUTF8String:cMsg]];
        [alert setAlertStyle:NSAlertStyleInformational];
        [alert addButtonWithTitle:@"OK"];
        [alert runModal];
        [alert release];
    }
}

static int runDarwinSettingsDialog(const DarwinSubItem *items, int count, int initialAutoRun, char **outJSON, int *outAutoRun) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        [NSApp finishLaunching];

        NtfySettingsController *ctrl = [[NtfySettingsController alloc] init];
        ctrl.items = [NSMutableArray arrayWithCapacity:(NSUInteger)count];
        for (int i = 0; i < count; i++) {
            NSString *s = items[i].server ? [NSString stringWithUTF8String:items[i].server] : @"";
            NSString *t = items[i].topic ? [NSString stringWithUTF8String:items[i].topic] : @"";
            [ctrl.items addObject:@{@"server": s, @"topic": t}];
        }

        NSRect frame = NSMakeRect(0, 0, 460, 420);
        NSWindow *win = [[NSWindow alloc] initWithContentRect:frame
                                                    styleMask:(NSWindowStyleMaskTitled | NSWindowStyleMaskClosable)
                                                      backing:NSBackingStoreBuffered
                                                        defer:NO];
        [win setTitle:@"ntfy Client Settings"];
        [win setReleasedWhenClosed:NO];
        [win center];
        [win setDelegate:ctrl];
        ctrl.window = win;

        NSView *content = [win contentView];

        NSTextField *header = [[NSTextField alloc] initWithFrame:NSMakeRect(16, 386, 200, 20)];
        [header setStringValue:@"Subscriptions:"];
        [header setBezeled:NO];
        [header setDrawsBackground:NO];
        [header setEditable:NO];
        [header setSelectable:NO];
        [content addSubview:header];
        [header release];

        NSScrollView *scroll = [[NSScrollView alloc] initWithFrame:NSMakeRect(16, 178, 428, 202)];
        [scroll setHasVerticalScroller:YES];
        [scroll setBorderType:NSBezelBorder];

        NSTableView *table = [[NSTableView alloc] initWithFrame:[[scroll contentView] bounds]];
        NSTableColumn *colServer = [[NSTableColumn alloc] initWithIdentifier:@"server"];
        [[colServer headerCell] setStringValue:@"Server"];
        [colServer setWidth:240];
        [table addTableColumn:colServer];
        [colServer release];

        NSTableColumn *colTopic = [[NSTableColumn alloc] initWithIdentifier:@"topic"];
        [[colTopic headerCell] setStringValue:@"Topic"];
        [colTopic setWidth:170];
        [table addTableColumn:colTopic];
        [colTopic release];

        [table setDataSource:ctrl];
        [table setDelegate:ctrl];
        [scroll setDocumentView:table];
        [content addSubview:scroll];
        ctrl.tableView = table;
        [table release];
        [scroll release];

        NSTextField *srvLbl = [[NSTextField alloc] initWithFrame:NSMakeRect(16, 142, 85, 20)];
        [srvLbl setStringValue:@"Server URL:"];
        [srvLbl setBezeled:NO];
        [srvLbl setDrawsBackground:NO];
        [srvLbl setEditable:NO];
        [content addSubview:srvLbl];
        [srvLbl release];

        NSTextField *srvField = [[NSTextField alloc] initWithFrame:NSMakeRect(104, 140, 340, 24)];
        [srvField setStringValue:@"https://ntfy.sh"];
        [content addSubview:srvField];
        ctrl.serverField = srvField;
        [srvField release];

        NSTextField *topLbl = [[NSTextField alloc] initWithFrame:NSMakeRect(16, 110, 85, 20)];
        [topLbl setStringValue:@"Topic:"];
        [topLbl setBezeled:NO];
        [topLbl setDrawsBackground:NO];
        [topLbl setEditable:NO];
        [content addSubview:topLbl];
        [topLbl release];

        NSTextField *topField = [[NSTextField alloc] initWithFrame:NSMakeRect(104, 108, 340, 24)];
        [topField setPlaceholderString:@"e.g. my-topic"];
        [content addSubview:topField];
        ctrl.topicField = topField;
        [topField release];

        NSButton *addBtn = [[NSButton alloc] initWithFrame:NSMakeRect(16, 70, 80, 28)];
        [addBtn setTitle:@"Add"];
        [addBtn setBezelStyle:NSBezelStyleRounded];
        [addBtn setTarget:ctrl];
        [addBtn setAction:@selector(onAdd:)];
        [content addSubview:addBtn];
        [addBtn release];

        NSButton *remBtn = [[NSButton alloc] initWithFrame:NSMakeRect(104, 70, 90, 28)];
        [remBtn setTitle:@"Remove"];
        [remBtn setBezelStyle:NSBezelStyleRounded];
        [remBtn setTarget:ctrl];
        [remBtn setAction:@selector(onRemove:)];
        [content addSubview:remBtn];
        [remBtn release];

        NSButton *autoCB = [[NSButton alloc] initWithFrame:NSMakeRect(16, 40, 320, 22)];
        [autoCB setButtonType:NSButtonTypeSwitch];
        [autoCB setTitle:@"Run automatically when macOS starts"];
        [autoCB setState:(initialAutoRun ? NSControlStateValueOn : NSControlStateValueOff)];
        [content addSubview:autoCB];
        ctrl.autoRunCheck = autoCB;
        [autoCB release];

        NSButton *saveBtn = [[NSButton alloc] initWithFrame:NSMakeRect(324, 12, 120, 32)];
        [saveBtn setTitle:@"Save & Apply"];
        [saveBtn setBezelStyle:NSBezelStyleRounded];
        [saveBtn setTarget:ctrl];
        [saveBtn setAction:@selector(onSave:)];
        [content addSubview:saveBtn];
        [saveBtn release];

        [win makeKeyAndOrderFront:nil];
        [NSApp activateIgnoringOtherApps:YES];
        [NSApp runModalForWindow:win];

        int saved = ctrl.saved ? 1 : 0;
        if (saved && ctrl.resultJSON) {
            *outJSON = strdup([ctrl.resultJSON UTF8String]);
            *outAutoRun = ctrl.resultAutoRun ? 1 : 0;
        }
        [win setDelegate:nil];
        [win release];
        [ctrl release];
        return saved;
    }
}
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"log"
	"unsafe"
)

// openSettingsWindow creates and runs the native macOS Cocoa settings dialog.
func openSettingsWindow() {
	cfgPath, err := getConfigPath()
	if err != nil {
		msg := fmt.Sprintf("Failed to determine configuration path:\n%v", err)
		log.Print(msg)
		showDarwinError("Configuration Error", msg)
		return
	}
	configs, err := loadConfigFromPath(cfgPath)
	if err != nil {
		msg := fmt.Sprintf("Failed to load configuration from:\n%s\n\nError: %v\n\nYour existing file was NOT modified. Please fix or back up the file before opening Settings again.", cfgPath, err)
		log.Print(msg)
		showDarwinError("Configuration Error", msg)
		return
	}

	initialAutoRun := IsAutoRunRegistered()
	var cAutoRun C.int
	if initialAutoRun {
		cAutoRun = 1
	}

	var cItems []C.DarwinSubItem
	if len(configs) > 0 {
		cItems = make([]C.DarwinSubItem, len(configs))
		for i, c := range configs {
			cItems[i].server = C.CString(c.Server)
			cItems[i].topic = C.CString(c.Topic)
		}
		defer func() {
			for _, item := range cItems {
				C.free(unsafe.Pointer(item.server))
				C.free(unsafe.Pointer(item.topic))
			}
		}()
	}

	var itemsPtr *C.DarwinSubItem
	if len(cItems) > 0 {
		itemsPtr = &cItems[0]
	}

	var outJSON *C.char
	var outAutoRun C.int
	res := C.runDarwinSettingsDialog(itemsPtr, C.int(len(configs)), cAutoRun, &outJSON, &outAutoRun)

	if res == 1 && outJSON != nil {
		defer C.free(unsafe.Pointer(outJSON))
		jsonBytes := []byte(C.GoString(outJSON))

		var updatedConfigs []SubscriptionConfig
		if err := json.Unmarshal(jsonBytes, &updatedConfigs); err != nil {
			showDarwinError("Save Failed", fmt.Sprintf("Could not decode subscription settings: %v", err))
			return
		}
		if err := saveConfigToPath(cfgPath, updatedConfigs); err != nil {
			showDarwinError("Save Failed", fmt.Sprintf("Could not write configuration to:\n%s\n\n%v", cfgPath, err))
			return
		}

		newAutoRun := outAutoRun == 1
		if newAutoRun != initialAutoRun {
			var autoRunErr error
			if newAutoRun {
				autoRunErr = SaveConfigAndSetupAutoRun()
			} else {
				autoRunErr = RemoveAutoRun()
			}
			if autoRunErr != nil {
				showDarwinError("Autostart Error", fmt.Sprintf("Subscriptions were saved, but the startup setting could not be updated:\n\n%v", autoRunErr))
				return
			}
		}

		cTitle := C.CString("Saved")
		cMsg := C.CString("Subscriptions and startup settings were saved successfully.")
		C.showDarwinInfoAlert(cTitle, cMsg)
		C.free(unsafe.Pointer(cTitle))
		C.free(unsafe.Pointer(cMsg))
	}
}

func showDarwinError(title, message string) {
	cTitle := C.CString(title)
	cMsg := C.CString(message)
	defer C.free(unsafe.Pointer(cTitle))
	defer C.free(unsafe.Pointer(cMsg))
	C.showDarwinErrorAlert(cTitle, cMsg)
}
