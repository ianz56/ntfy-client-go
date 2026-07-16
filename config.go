package main

import (
	"fmt"
	"os"
	"path/filepath"
	"golang.org/x/sys/windows/registry"
)

const registryKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const appRegistryName = "NtfyClientGo"

// SaveConfigAndSetupAutoRun saves the command to the Windows Registry for startup
func SaveConfigAndSetupAutoRun(topic, server string) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}
	
	// Convert to absolute path
	absExePath, err := filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Prepare command: "C:\path\to\ntfy-client.exe" -topic "mytopic" -server "https://ntfy.sh"
	cmdLine := fmt.Sprintf(`"%s" -topic "%s" -server "%s"`, absExePath, topic, server)

	// Open Current User Run key
	key, err := registry.OpenKey(registry.CURRENT_USER, registryKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("failed to open registry key: %w", err)
	}
	defer key.Close()

	// Write string value
	err = key.SetStringValue(appRegistryName, cmdLine)
	if err != nil {
		return fmt.Errorf("failed to set registry value: %w", err)
	}

	return nil
}

// RemoveAutoRun deletes the Registry key
func RemoveAutoRun() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, registryKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	return key.DeleteValue(appRegistryName)
}
