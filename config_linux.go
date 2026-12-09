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
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		var err error
		configDir, err = os.UserConfigDir()
		if err != nil || configDir == "" {
			home := os.Getenv("HOME")
			if home == "" {
				return "", fmt.Errorf("neither XDG_CONFIG_HOME, UserConfigDir, nor HOME is available")
			}
			configDir = filepath.Join(home, ".config")
		}
	}
	autostartDir := filepath.Join(configDir, "autostart")
	if err := os.MkdirAll(autostartDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create autostart directory: %w", err)
	}
	return filepath.Join(autostartDir, autostartDesktopFilename), nil
}

// SaveConfigAndSetupAutoRun creates an XDG autostart desktop entry for Linux.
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
Comment=ntfy desktop notification client
Exec="%s"
Terminal=false
Categories=Utility;Network;
X-GNOME-Autostart-enabled=true
`, absExePath)

	dir := filepath.Dir(desktopFilePath)
	tmp, err := os.CreateTemp(dir, ".ntfy-client.desktop.*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary autostart file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write autostart desktop file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close autostart desktop file: %w", err)
	}
	if err := os.Chmod(tmpName, 0644); err != nil {
		return fmt.Errorf("failed to set permissions on autostart file: %w", err)
	}
	if err := os.Rename(tmpName, desktopFilePath); err != nil {
		return fmt.Errorf("failed to install autostart desktop file: %w", err)
	}
	cleanup = false
	return nil
}

// RemoveAutoRun deletes the XDG autostart desktop entry owned by ntfy-client.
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

// IsAutoRunRegistered checks if the application is currently registered to auto-run on Linux.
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
	expectedExec := fmt.Sprintf(`Exec="%s"`, absExePath)
	return strings.Contains(string(data), expectedExec)
}
