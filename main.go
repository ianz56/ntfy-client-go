package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
)

// netListenSingleInstance binds to a local port to act as single-instance lock.
// Only one daemon process can hold this port at a time.
func netListenSingleInstance() (net.Listener, error) {
	return net.Listen("tcp", "127.0.0.1:48992")
}

//go:embed icon.png
var iconBytes []byte

func main() {
	// AppKit UI and event-loop calls must stay on the process main OS thread.
	runtime.LockOSThread()

	setupAutoRun := flag.Bool("autorun", false, "Set application to run automatically on system startup")
	removeAutoRunFlag := flag.Bool("no-autorun", false, "Remove application from system startup")
	uiMode := flag.Bool("ui-mode", false, "Open the native settings window and exit")
	flag.Parse()

	// CLI-only commands that need console output — handle before hiding console
	if *removeAutoRunFlag {
		if err := RemoveAutoRun(); err != nil {
			log.Fatalf("Failed to remove autorun: %v", err)
		}
		fmt.Println("Successfully removed from system startup.")
		return
	}

	// Hide console window for GUI modes (daemon, ui-mode, double-click-opens-settings).
	hideConsole()

	// UI-mode: open native settings dialog and exit
	if *uiMode {
		openSettingsWindow()
		return
	}

	// Single-instance lock via TCP port binding
	listener, err := netListenSingleInstance()
	if err != nil {
		// Daemon already running — open settings directly in this process and exit
		openSettingsWindow()
		return
	}
	defer listener.Close()

	if *setupAutoRun {
		if err := SaveConfigAndSetupAutoRun(); err != nil {
			log.Fatalf("Failed to setup autorun: %v", err)
		}
		fmt.Println("Successfully configured to run automatically on system startup.")
	}

	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	subManager := NewSubscriptionManager(rootCtx, SubscribeWithContext, ShowNotification)
	defer subManager.Stop()

	settingsMgr := NewSettingsProcessManager(startSettingsCommand, terminateProcessGracefully)
	defer settingsMgr.Stop(1500 * time.Millisecond)

	tray := newAppTray()
	var watcherWg sync.WaitGroup
	var shutdownOnce sync.Once
	shutdown := func() {
		shutdownOnce.Do(func() {
			settingsMgr.Stop(1500 * time.Millisecond)
			rootCancel()
			subManager.Stop()
			watcherWg.Wait()
			tray.Remove()
		})
	}

	// Initialize AppKit/tray and menu bar before sending notifications or starting
	// subscription workers. Tray is optional: if unavailable, log a warning and
	// continue running subscriptions and native notifications in background mode.
	trayAvailable := true
	if err := tray.Init(
		iconBytes,
		"ntfy Client Manager",
		func() { settingsMgr.Open() },
		func() { shutdown() },
	); err != nil {
		log.Printf("Warning: System tray / menu bar unavailable (%v); continuing in background mode.", err)
		trayAvailable = false
	}

	// Startup registration is opt-in and managed by the Settings checkbox.
	// Do not create a LaunchAgent implicitly on first run.

	configs, err := loadConfig()
	if err != nil {
		log.Printf("Warning: Failed to load initial config: %v", err)
	} else {
		subManager.Reload(configs)
	}

	// Inform user the app is running
	if err := ShowNotification("ntfy Client Active",
		"The client is running in the background and listening for notifications.", ""); err != nil {
		log.Printf("Warning: Failed to show startup notification: %v", err)
	}

	if cfgPath, err := getConfigPath(); err == nil {
		watcherWg.Add(1)
		go func() {
			defer watcherWg.Done()
			watchConfig(rootCtx, cfgPath, 3*time.Second, func(updated []SubscriptionConfig) {
				subManager.Reload(updated)
			})
		}()
	} else {
		log.Printf("Warning: Config watcher disabled: %v", err)
	}

	// Handle OS termination signals gracefully
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	trayDone := make(chan struct{})
	go func() {
		select {
		case <-sigCh:
			shutdown()
			// On Windows, tray.Remove() calls DestroyWindow which may fail if called
			// off the Win32 message-loop thread; wait briefly for tray.Run() to exit.
			select {
			case <-trayDone:
			case <-time.After(300 * time.Millisecond):
				_ = listener.Close()
				os.Exit(0)
			}
		case <-rootCtx.Done():
		}
	}()

	runEventLoop(rootCtx, tray, trayAvailable, runBackgroundEventLoop)
	close(trayDone)
	shutdown()
}

func runEventLoop(ctx context.Context, tray appTray, trayAvailable bool, fallbackLoop func(context.Context)) {
	if trayAvailable {
		if err := tray.Run(); err != nil && ctx.Err() == nil {
			log.Printf("Warning: System tray stopped with error (%v); continuing in background mode.", err)
			fallbackLoop(ctx)
		}
		return
	}
	fallbackLoop(ctx)
}
