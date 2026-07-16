package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/abemedia/go-webview"
	_ "github.com/abemedia/go-webview/embedded"
	"github.com/gogpu/systray"
)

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
	var configs []SubscriptionConfig
	err = json.Unmarshal(data, &configs)
	return configs, err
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
			// Connect to ntfy stream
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

// openSettingsWindow spawns the webview window for settings
func openSettingsWindow() {
	w := webview.New(false) // debug set to false
	if w == nil {
		log.Println("Failed to create webview window")
		return
	}
	defer w.Destroy()

	w.SetTitle("ntfy Client Settings")
	w.SetSize(420, 440, webview.HintNone)
	w.SetHtml(settingsHtml)

	// Bind helper functions to load/save configurations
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
			
			// Reload immediately
			startSubscriptions()
			
			// Auto close webview
			w.Terminate()
		}
	})

	w.Run()
}

func main() {
	setupAutoRun := flag.Bool("autorun", false, "Set application to run automatically on Windows startup")
	removeAutoRun := flag.Bool("no-autorun", false, "Remove application from Windows startup")
	flag.Parse()

	if *removeAutoRun {
		err := RemoveAutoRun()
		if err != nil {
			log.Fatalf("Failed to remove autorun: %v", err)
		}
		fmt.Println("Successfully removed from Windows Startup registry.")
		return
	}

	if *setupAutoRun {
		err := SaveConfigAndSetupAutoRun()
		if err != nil {
			log.Fatalf("Failed to setup autorun: %v", err)
		}
		fmt.Println("Successfully configured to run automatically on Windows Startup.")
	}

	// Start subscription processes
	startSubscriptions()

	// Setup Tray Icon Menu
	tray := systray.New()
	tray.SetIcon(iconBytes)
	tray.SetTooltip("ntfy Client Manager")

	menu := systray.NewMenu()
	menu.Add("Settings", func() {
		// Launch settings in a goroutine so it doesn't block the tray loop
		go openSettingsWindow()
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
