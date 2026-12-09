package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	configFilename   = "config.json"
	placeholderTopic = "put-your-topic-here"
)

// SubscriptionConfig represents a single ntfy topic subscription.
type SubscriptionConfig struct {
	Server string `json:"server"`
	Topic  string `json:"topic"`
}

// getConfigPath returns the standard AppData/UserConfig config file path
// and ensures its parent directory exists.
func getConfigPath() (string, error) {
	baseDir := os.Getenv("APPDATA")
	if baseDir == "" {
		baseDir = os.Getenv("USERPROFILE")
	}
	if baseDir == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("failed to determine user config directory: %w", err)
		}
		baseDir = dir
	}

	appDir := filepath.Join(baseDir, "ntfy-client")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory %q: %w", appDir, err)
	}
	return filepath.Join(appDir, configFilename), nil
}

// loadConfig reads the subscription list from the default config path.
func loadConfig() ([]SubscriptionConfig, error) {
	cfgPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}
	return loadConfigFromPath(cfgPath)
}

// loadConfigFromPath reads the subscription list from cfgPath.
// Creates a default config if the file does not exist yet.
// Returns an explicit error on empty or invalid JSON without modifying the file.
func loadConfigFromPath(cfgPath string) ([]SubscriptionConfig, error) {
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		defaultConfig := []SubscriptionConfig{
			{Server: "https://ntfy.sh", Topic: placeholderTopic},
		}
		if saveErr := saveConfigToPath(cfgPath, defaultConfig); saveErr != nil {
			log.Printf("Warning: Failed to write default config: %v", saveErr)
		}
		return defaultConfig, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to stat config file: %w", err)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("config file is empty; refusing to overwrite existing file")
	}

	var configs []SubscriptionConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		backupCorruptConfig(cfgPath, data)
		return nil, fmt.Errorf("failed to parse config.json: %w", err)
	}

	if configs == nil {
		return nil, errors.New("config file decoded to null; expected JSON array")
	}

	return configs, nil
}

func backupCorruptConfig(cfgPath string, data []byte) {
	backupPath := cfgPath + ".corrupt.bak"
	if _, err := os.Stat(backupPath); err == nil {
		return // preserve existing backup
	}
	if err := os.WriteFile(backupPath, data, 0600); err != nil {
		log.Printf("Warning: Failed to create corrupt config backup: %v", err)
	}
}

// saveConfig writes the subscription list to the default config path atomically.
func saveConfig(configs []SubscriptionConfig) error {
	cfgPath, err := getConfigPath()
	if err != nil {
		return err
	}
	return saveConfigToPath(cfgPath, configs)
}

// saveConfigToPath writes configs atomically using a temporary file and rename.
func saveConfigToPath(cfgPath string, configs []SubscriptionConfig) error {
	dir := filepath.Dir(cfgPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if configs == nil {
		configs = []SubscriptionConfig{}
	}

	data, err := json.MarshalIndent(configs, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	data = append(data, '\n')

	tmpFile, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary config file: %w", err)
	}
	tmpName := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to write temporary config file: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to sync temporary config file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temporary config file: %w", err)
	}
	if err := os.Chmod(tmpName, 0600); err != nil {
		log.Printf("Warning: Failed to set config file permissions: %v", err)
	}
	var renameErr error
	for attempt := 0; attempt < 5; attempt++ {
		renameErr = os.Rename(tmpName, cfgPath)
		if renameErr == nil {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if renameErr != nil {
		return fmt.Errorf("failed to replace config file: %w", renameErr)
	}

	cleanupTmp = false
	return nil
}

// NormalizeSubscriptionsForRun validates, normalizes, and deduplicates
// subscription entries for background workers.
func NormalizeSubscriptionsForRun(configs []SubscriptionConfig) []SubscriptionConfig {
	seen := make(map[string]struct{}, len(configs))
	result := make([]SubscriptionConfig, 0, len(configs))

	for _, cfg := range configs {
		topic := strings.TrimSpace(cfg.Topic)
		if topic == "" || topic == placeholderTopic {
			continue
		}

		normServer, err := NormalizeServerURL(cfg.Server)
		if err != nil {
			log.Printf("Skipping invalid subscription server URL %q: %v", cfg.Server, err)
			continue
		}

		normTopic, err := ValidateTopic(topic)
		if err != nil {
			log.Printf("Skipping invalid subscription topic (%s): %v", redactTopic(topic), err)
			continue
		}

		key := normServer + "/" + normTopic
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, SubscriptionConfig{
			Server: normServer,
			Topic:  normTopic,
		})
	}

	return result
}
