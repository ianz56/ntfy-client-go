package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

// SubscriptionConfig represents a single ntfy topic subscription.
type SubscriptionConfig struct {
	Server string `json:"server"`
	Topic  string `json:"topic"`
}

const configFilename = "config.json"

// getConfigPath returns the platform-standard config file path.
// On Windows: %APPDATA%\ntfy-client\config.json
// On Linux:   $XDG_CONFIG_HOME/ntfy-client/config.json (defaults to ~/.config/ntfy-client/config.json)
func getConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		if runtime.GOOS == "windows" {
			dir = os.Getenv("APPDATA")
			if dir == "" {
				dir = os.Getenv("USERPROFILE")
			}
		} else {
			home := os.Getenv("HOME")
			dir = filepath.Join(home, ".config")
		}
	}
	appDir := filepath.Join(dir, "ntfy-client")
	_ = os.MkdirAll(appDir, 0755)
	return filepath.Join(appDir, configFilename)
}

// loadConfig reads the subscription list from disk.
// Returns a default config if the file doesn't exist yet.
func loadConfig() ([]SubscriptionConfig, error) {
	cfgPath := getConfigPath()

	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		defaultConfig := []SubscriptionConfig{
			{Server: "https://ntfy.sh", Topic: "put-your-topic-here"},
		}
		if saveErr := saveConfig(defaultConfig); saveErr != nil {
			log.Printf("Warning: Failed to write default config: %v", saveErr)
		}
		return defaultConfig, nil
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Empty file returns empty slice
	if len(data) == 0 {
		return []SubscriptionConfig{}, nil
	}

	var configs []SubscriptionConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		log.Printf("Warning: Failed to parse config.json: %v", err)
		return []SubscriptionConfig{}, nil
	}
	return configs, nil
}

// saveConfig writes the subscription list to disk with proper formatting.
func saveConfig(configs []SubscriptionConfig) error {
	cfgPath := getConfigPath()
	data, err := json.MarshalIndent(configs, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	if err := os.WriteFile(cfgPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	return nil
}

