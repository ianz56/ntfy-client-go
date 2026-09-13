//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const autostartDesktopFilename = "ntfy-client.desktop"

func getAutostartFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil || configDir == "" {
		home := os.Getenv("HOME")
		if home == "" {
			return "", fmt.Errorf("neither UserConfigDir nor HOME is available")
		}
		configDir = filepath.Join(home, ".config")
	}
	autostartDir := filepath.Join(configDir, "autostart")
	if err := os.MkdirAll(autostartDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create autostart directory: %w", err)
	}
	return filepath.Join(autostartDir, autostartDesktopFilename), nil
}

// SaveConfigAndSetupAutoRun creates an XDG autostart desktop entry for Linux
func SaveConfigAndSetupAutoRun() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}
	absExePath, err := filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	desktopFilePath, err := getAutostartFilePath()
	if err != nil {
		return err
	}

	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Version=1.0
Name=ntfy-client
Comment=ntfy desktop client
Exec="%s"
Terminal=false
Categories=Utility;Network;
X-GNOME-Autostart-enabled=true
`, absExePath)

	if err := os.WriteFile(desktopFilePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write autostart desktop file: %w", err)
	}
	return nil
}

// RemoveAutoRun deletes the XDG autostart desktop entry
func RemoveAutoRun() error {
	desktopFilePath, err := getAutostartFilePath()
	if err != nil {
		return err
	}
	if err := os.Remove(desktopFilePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove autostart desktop file: %w", err)
	}
	return nil
}

// IsAutoRunRegistered checks if the application is currently registered to auto-run on Linux
func IsAutoRunRegistered() bool {
	desktopFilePath, err := getAutostartFilePath()
	if err != nil {
		return false
	}
	data, err := os.ReadFile(desktopFilePath)
	if err != nil {
		return false
	}
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	absExePath, err := filepath.Abs(exePath)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), absExePath)
}

