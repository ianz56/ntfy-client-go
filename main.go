package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/gogpu/systray"
)

// netListenSingleInstance binds to a local port to act as single-instance lock.
// Only one daemon process can hold this port at a time.
func netListenSingleInstance() (net.Listener, error) {
	return net.Listen("tcp", "127.0.0.1:48992")
}

//go:embed icon.png
var iconBytes []byte

var (
	activeSubscriptions = make(map[string]context.CancelFunc)
	subMutex            sync.Mutex
)

// startSubscriptions stops all existing subscriptions and starts new ones
// based on the current config file.
func startSubscriptions() {
	subMutex.Lock()
	defer subMutex.Unlock()

	// Stop all active subscriptions first
	for key, cancel := range activeSubscriptions {
		cancel()
		delete(activeSubscriptions, key)
	}

	configs, err := loadConfig()
	if err != nil {
		log.Printf("Failed to load config for subscriptions: %v", err)
		return
	}

	for _, cfg := range configs {
		if cfg.Topic == "" || cfg.Topic == "put-your-topic-here" {
			continue
		}

		ctx, cancel := context.WithCancel(context.Background())
		key := fmt.Sprintf("%s/%s", cfg.Server, cfg.Topic)
		activeSubscriptions[key] = cancel

		go func(c SubscriptionConfig, runCtx context.Context) {
			backoff := time.Second
			for {
				// Check context before initiating connection
				select {
				case <-runCtx.Done():
					return
				default:
				}

				log.Printf("Connecting to subscription %s...", key)
				startTime := time.Now()

				err := SubscribeWithContext(runCtx, c.Server, c.Topic, func(msg NtfyMessage) {
					title := msg.Title
					if title == "" {
						title = fmt.Sprintf("ntfy: %s", msg.Topic)
					}
					_ = ShowNotification(title, msg.Message, msg.Click)
				})

				// If context was cancelled, exit the loop quietly
				if runCtx.Err() != nil {
					return
				}

				// If connection survived for at least 15 seconds, reset backoff
				if time.Since(startTime) > 15*time.Second {
					backoff = time.Second
				}

				log.Printf("Subscription to %s disconnected/failed: %v. Retrying in %v...", key, err, backoff)

				select {
				case <-runCtx.Done():
					return
				case <-time.After(backoff):
				}

				// Exponential backoff up to 2 minutes
				backoff *= 2
				if backoff > 2*time.Minute {
					backoff = 2 * time.Minute
				}
			}
		}(cfg, ctx)
	}
}

// watchConfig polls the config file for changes and reloads subscriptions.
func watchConfig() {
	var lastModTime time.Time
	cfgPath := getConfigPath()

	if info, err := os.Stat(cfgPath); err == nil {
		lastModTime = info.ModTime()
	}

	for {
		time.Sleep(3 * time.Second)
		info, err := os.Stat(cfgPath)
		if err != nil {
			continue
		}
		if info.ModTime().After(lastModTime) {
			lastModTime = info.ModTime()
			log.Println("Configuration change detected, reloading subscriptions...")
			startSubscriptions()
		}
	}
}

func main() {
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
	if *setupAutoRun {
		if err := SaveConfigAndSetupAutoRun(); err != nil {
			log.Fatalf("Failed to setup autorun: %v", err)
		}
		fmt.Println("Successfully configured to run automatically on system startup.")
		return
	}

	// Hide console window for GUI modes (daemon, ui-mode, double-click-opens-settings).
	// This prevents the "stuck terminal" on Windows when double-clicking the exe,
	// and prevents close-console from killing the daemon.
	hideConsole()

	// UI-mode: open native settings dialog and exit
	if *uiMode {
		openSettingsWindow()
		return
	}

	// Single-instance lock via TCP port binding
	listener, err := netListenSingleInstance()
	if err != nil {
		// Daemon already running — just open settings and exit
		openSettingsSubprocess()
		return
	}
	defer listener.Close()

	// Auto-register startup on first run
	if !IsAutoRunRegistered() {
		if err := SaveConfigAndSetupAutoRun(); err == nil {
			_ = ShowNotification("AutoRun Configured", "Successfully installed to automatically run on system startup.", "")
		}
	}

	// Start subscription processes
	startSubscriptions()

	// Inform user the app is running in the system tray
	if err := ShowNotification("ntfy Client Active",
		"The client is running silently in the System Tray. Right-click the bell icon to configure topics.", ""); err != nil {
		log.Printf("Warning: Failed to show startup notification: %v", err)
	}

	// Watch for config file changes in background
	go watchConfig()

	// Setup system tray
	tray := systray.New()
	tray.SetIcon(iconBytes)
	tray.SetTooltip("ntfy Client Manager")

	menu := systray.NewMenu()
	menu.Add("Settings", func() {
		openSettingsSubprocess()
	})
	menu.Add("---", nil)
	menu.Add("Exit", func() {
		tray.Remove()
		os.Exit(0)
	})

	tray.SetMenu(menu)
	tray.Show()

	if err := tray.Run(); err != nil {
		log.Fatalf("System Tray failed: %v", err)
	}
}
