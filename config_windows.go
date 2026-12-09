//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const registryKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const appRegistryName = "NtfyClientGo"

// SaveConfigAndSetupAutoRun registers the application in the Windows Current User Run registry key.
func SaveConfigAndSetupAutoRun() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	absExePath, err := filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	cmdLine := fmt.Sprintf(`"%s"`, absExePath)

	key, err := registry.OpenKey(registry.CURRENT_USER, registryKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("failed to open registry key: %w", err)
	}
	defer key.Close()

	if err := key.SetStringValue(appRegistryName, cmdLine); err != nil {
		return fmt.Errorf("failed to set registry value: %w", err)
	}

	return nil
}

// RemoveAutoRun deletes the application's Windows Startup registry entry.
// Returns nil if the entry does not exist.
func RemoveAutoRun() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, registryKeyPath, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	defer key.Close()

	if err := key.DeleteValue(appRegistryName); err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	return nil
}

// IsAutoRunRegistered checks if the application is currently registered to auto-run.
func IsAutoRunRegistered() bool {
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	absExePath, err := filepath.Abs(exePath)
	if err != nil {
		return false
	}
	expectedCmd := fmt.Sprintf(`"%s"`, absExePath)

	key, err := registry.OpenKey(registry.CURRENT_USER, registryKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()

	val, _, err := key.GetStringValue(appRegistryName)
	if err != nil {
		return false
	}

	return val == expectedCmd
}
