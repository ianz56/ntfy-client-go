//go:build darwin

package main

import (
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	launchAgentLabel    = "com.ianz56.ntfy-client"
	launchAgentFilename = "com.ianz56.ntfy-client.plist"
)

func getLaunchAgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = os.Getenv("HOME")
	}
	if home == "" {
		return "", fmt.Errorf("failed to determine user home directory")
	}
	agentsDir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create LaunchAgents directory: %w", err)
	}
	return filepath.Join(agentsDir, launchAgentFilename), nil
}

// SaveConfigAndSetupAutoRun writes a user-level macOS LaunchAgent plist and loads it.
func SaveConfigAndSetupAutoRun() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}
	absExePath, err := filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	plistPath, err := getLaunchAgentPath()
	if err != nil {
		return err
	}

	escapedExe := html.EscapeString(absExePath)
	plistContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<false/>
</dict>
</plist>
`, launchAgentLabel, escapedExe)

	dir := filepath.Dir(plistPath)
	tmp, err := os.CreateTemp(dir, ".launchagent-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary LaunchAgent plist: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.WriteString(plistContent); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write LaunchAgent plist: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close LaunchAgent plist: %w", err)
	}
	if err := os.Chmod(tmpName, 0644); err != nil {
		return fmt.Errorf("failed to set LaunchAgent plist permissions: %w", err)
	}
	if err := os.Rename(tmpName, plistPath); err != nil {
		return fmt.Errorf("failed to install LaunchAgent plist: %w", err)
	}
	cleanup = false

	domainTarget := "gui/" + strconv.Itoa(os.Getuid())
	serviceTarget := domainTarget + "/" + launchAgentLabel
	_ = exec.Command("launchctl", "bootout", serviceTarget).Run()
	if err := exec.Command("launchctl", "bootstrap", domainTarget, plistPath).Run(); err != nil {
		return fmt.Errorf("LaunchAgent plist was written to %s, but launchctl bootstrap failed: %w", plistPath, err)
	}
	return nil
}

// RemoveAutoRun unloads and deletes the ntfy-client LaunchAgent plist.
func RemoveAutoRun() error {
	plistPath, err := getLaunchAgentPath()
	if err != nil {
		return err
	}

	domainTarget := "gui/" + strconv.Itoa(os.Getuid())
	serviceTarget := domainTarget + "/" + launchAgentLabel
	_ = exec.Command("launchctl", "bootout", serviceTarget).Run()

	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove LaunchAgent plist: %w", err)
	}
	return nil
}

// IsAutoRunRegistered checks if the ntfy-client LaunchAgent plist exists and targets this executable.
func IsAutoRunRegistered() bool {
	plistPath, err := getLaunchAgentPath()
	if err != nil {
		return false
	}
	data, err := os.ReadFile(plistPath)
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
	expected := fmt.Sprintf("<string>%s</string>", html.EscapeString(absExePath))
	if !strings.Contains(string(data), expected) {
		return false
	}

	// A plist can exist even when launchd rejected bootstrap. Treat autostart
	// as enabled only when the user LaunchAgent is actually loaded.
	serviceTarget := "gui/" + strconv.Itoa(os.Getuid()) + "/" + launchAgentLabel
	if err := exec.Command("launchctl", "print", serviceTarget).Run(); err != nil {
		return false
	}
	return true
}
