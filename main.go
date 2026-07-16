package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/abemedia/go-webview"
	_ "github.com/abemedia/go-webview/embedded"
	"github.com/gogpu/systray"
)

// netListenSingleInstance binds to a local port to act as single-instance lock
func netListenSingleInstance() (net.Listener, error) {
	// Listen on port 48992 local loopback
	return net.Listen("tcp", "127.0.0.1:48992")
}

//go:embed icon.png
var iconBytes []byte

//go:embed settings_ui.html
var settingsHtml string

type SubscriptionConfig struct {
	Server string `json:"server"`
	Topic  string `json:"topic"`
}

const configFilename = "config.json"

var (
	activeSubscriptions = make(map[string]context.CancelFunc)
	subMutex            sync.Mutex
)

// getConfigPath gets the standard AppData config file path
func getConfigPath() string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.Getenv("USERPROFILE")
	}
	appDir := filepath.Join(appData, "ntfy-client")
	_ = os.MkdirAll(appDir, 0755)
	return filepath.Join(appDir, configFilename)
}

// loadConfig reads the config list from disk
func loadConfig() ([]SubscriptionConfig, error) {
	cfgPath := getConfigPath()
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		defaultConfig := []SubscriptionConfig{
			{Server: "https://ntfy.sh", Topic: "put-your-topic-here"},
		}
		data, _ := json.MarshalIndent(defaultConfig, "", "  ")
		_ = ioutil.WriteFile(cfgPath, data, 0644)
		return defaultConfig, nil
	}

	data, err := ioutil.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}
	
	// If the file exists but has no data, return empty slice instead of throwing error
	if len(data) == 0 {
		return []SubscriptionConfig{}, nil
	}

	var configs []SubscriptionConfig
	err = json.Unmarshal(data, &configs)
	if err != nil {
		// Log parsing errors but return empty array to prevent crashing UI
		log.Printf("Warning: Failed to parse config.json: %v", err)
		return []SubscriptionConfig{}, nil
	}
	return configs, nil
}

// startSubscriptions starts all subscriptions listed in the configuration file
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
			err := SubscribeWithContext(runCtx, c.Server, c.Topic, func(msg NtfyMessage) {
				title := msg.Title
				if title == "" {
					title = fmt.Sprintf("ntfy: %s", msg.Topic)
				}
				_ = ShowNotification(title, msg.Message, msg.Click)
			})
			if err != nil {
				log.Printf("Subscription to %s failed: %v", key, err)
			}
		}(cfg, ctx)
	}
}

// openSettingsWindow spawns the webview window for settings (independent UI mode)
func openSettingsWindow() {
	w := webview.New(false)
	if w == nil {
		log.Println("Failed to create webview window")
		return
	}
	defer w.Destroy()

	w.SetTitle("ntfy Client Settings")
	w.SetSize(420, 440, webview.HintNone)
	w.SetHtml(settingsHtml)

	w.Bind("goLoadConfigs", func() (string, error) {
		configs, err := loadConfig()
		if err != nil {
			return "[]", nil
		}
		bytes, _ := json.Marshal(configs)
		return string(bytes), nil
	})

	w.Bind("goSaveConfigs", func(jsonStr string) {
		cfgPath := getConfigPath()
		var configs []SubscriptionConfig
		if err := json.Unmarshal([]byte(jsonStr), &configs); err == nil {
			bytes, _ := json.MarshalIndent(configs, "", "  ")
			_ = ioutil.WriteFile(cfgPath, bytes, 0644)
			w.Terminate()
		}
	})

	w.Bind("goIsStartupRegistered", func() bool {
		return IsAutoRunRegistered()
	})

	w.Bind("goToggleStartup", func(enable bool) bool {
		var err error
		if enable {
			err = SaveConfigAndSetupAutoRun()
		} else {
			err = RemoveAutoRun()
		}
		return err == nil
	})

	w.Run()
}

// watchConfig changes to reload subscriptions dynamically
func watchConfig() {
	var lastModTime time.Time
	cfgPath := getConfigPath()

	// Initialize the modification time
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

func openSettingsSubprocess() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	// Spawn the executable with -ui-mode to run on main thread independently
	cmd := exec.Command(exePath, "-ui-mode")
	cmd.Env = os.Environ() // Explicitly inherit environmental variables including APPDATA
	_ = cmd.Start()
}

func main() {
	setupAutoRun := flag.Bool("autorun", false, "Set application to run automatically on Windows startup")
	removeAutoRun := flag.Bool("no-autorun", false, "Remove application from Windows startup")
	uiMode := flag.Bool("ui-mode", false, "Internal flag to run WebView settings window independently")
	flag.Parse()

	if *uiMode {
		// Run only UI settings and exit
		openSettingsWindow()
		return
	}

	if *removeAutoRun {
		err := RemoveAutoRun()
		if err != nil {
			log.Fatalf("Failed to remove autorun: %v", err)
		}
		fmt.Println("Successfully removed from Windows Startup registry.")
		return
	}

	// Use TCP port binding lock to prevent multiple daemon instances on Windows.
	// This also acts as a bridge: if the port is already taken, we know a daemon is running,
	// so the double-clicked instance will just open the Settings window and exit!
	importNet, err := netListenSingleInstance()
	if err != nil {
		// Daemon is already running! Open settings GUI subprocess and exit.
		openSettingsSubprocess()
		return
	}
	defer importNet.Close()

	if *setupAutoRun {
		err := SaveConfigAndSetupAutoRun()
		if err != nil {
			log.Fatalf("Failed to setup autorun: %v", err)
		}
		fmt.Println("Successfully configured to run automatically on Windows Startup.")
	}

	// Auto-install Registry autorun on first startup if not registered yet
	if !IsAutoRunRegistered() {
		err := SaveConfigAndSetupAutoRun()
		if err == nil {
			_ = ShowNotification("AutoRun Configured", "Successfully installed to automatically run on Windows startup.", "")
		}
	}

	// Start subscription processes
	startSubscriptions()

	// Show startup notification informing user the application is running in System Tray
	err = ShowNotification("ntfy Client Active", "The client is running silently in the System Tray. Right-click the bell icon to configure topics.", "")
	if err != nil {
		log.Printf("Warning: Failed to show startup notification: %v", err)
	}

	// Start monitoring configuration file updates in a background thread
	go watchConfig()

	// Setup Tray Icon Menu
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
