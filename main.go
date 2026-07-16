package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"github.com/gogpu/systray"
)

//go:embed icon.png
var iconBytes []byte

type SubscriptionConfig struct {
	Server string `json:"server"`
	Topic  string `json:"topic"`
}

const configFilename = "config.json"

// loadConfig loads configs from config.json or creates a default one
func loadConfig() ([]SubscriptionConfig, error) {
	// Locate Windows AppData directory
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.Getenv("USERPROFILE") // Fallback
	}
	appDir := filepath.Join(appData, "ntfy-client")
	_ = os.MkdirAll(appDir, 0755)

	cfgPath := filepath.Join(appDir, configFilename)

	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		defaultConfig := []SubscriptionConfig{
			{Server: "https://ntfy.sh", Topic: "put-your-topic-here"},
		}
		data, _ := json.MarshalIndent(defaultConfig, "", "  ")
		_ = ioutil.WriteFile(cfgPath, data, 0644)
		
		// Send user notification letting them know the file was created and where
		_ = ShowNotification("Config Created", fmt.Sprintf("Please edit config at AppData: %s", cfgPath), "")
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

	configs, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Spawn a subscriber goroutine for each topic/server
	for _, cfg := range configs {
		if cfg.Topic == "" || cfg.Topic == "put-your-topic-here" {
			continue
		}
		go func(c SubscriptionConfig) {
			err := Subscribe(c.Server, c.Topic, func(msg NtfyMessage) {
				fmt.Printf("[%s] %s: %s\n", msg.Topic, msg.Title, msg.Message)
				title := msg.Title
				if title == "" {
					title = fmt.Sprintf("ntfy: %s", msg.Topic)
				}
				
				err := ShowNotification(title, msg.Message, msg.Click)
				if err != nil {
					log.Printf("Error showing notification: %v", err)
				}
			})
			if err != nil {
				log.Printf("Subscription to %s/%s failed: %v", c.Server, c.Topic, err)
			}
		}(cfg)
	}

	// Initialize and run System Tray Menu
	tray := systray.New()
	tray.SetIcon(iconBytes)
	tray.SetTooltip("ntfy Client Manager")

	menu := systray.NewMenu()

	menu.Add("Active Subscriptions:", func() {})
	menu.Add("---", nil)

	for _, cfg := range configs {
		if cfg.Topic == "" || cfg.Topic == "put-your-topic-here" {
			continue
		}
		label := fmt.Sprintf("- %s (%s)", cfg.Topic, cfg.Server)
		menu.Add(label, func() {})
	}

	menu.Add("---", nil)
	menu.Add("Exit", func() {
		tray.Remove()
		os.Exit(0)
	})

	tray.SetMenu(menu)
	tray.Show()

	if err := tray.Run(); err != nil {
		log.Fatalf("System Tray run failed: %v", err)
	}
}
