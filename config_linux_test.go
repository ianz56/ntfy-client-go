//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxXDGAutoRunLifecycle(t *testing.T) {
	tmpConfig := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpConfig)

	autostartDir := filepath.Join(tmpConfig, "autostart")
	if err := os.MkdirAll(autostartDir, 0755); err != nil {
		t.Fatal(err)
	}
	unrelated := filepath.Join(autostartDir, "other-app.desktop")
	if err := os.WriteFile(unrelated, []byte("[Desktop Entry]\nName=Other\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if IsAutoRunRegistered() {
		t.Fatal("expected autorun not to be registered initially")
	}

	if err := SaveConfigAndSetupAutoRun(); err != nil {
		t.Fatalf("SaveConfigAndSetupAutoRun failed: %v", err)
	}
	if !IsAutoRunRegistered() {
		t.Fatal("expected autorun to be registered after SaveConfigAndSetupAutoRun")
	}

	desktopPath, err := getAutostartFilePath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(desktopPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Type=Application") || !strings.Contains(string(data), "Exec=") {
		t.Fatalf("unexpected desktop file content:\n%s", string(data))
	}

	if err := RemoveAutoRun(); err != nil {
		t.Fatalf("RemoveAutoRun failed: %v", err)
	}
	if IsAutoRunRegistered() {
		t.Fatal("expected autorun not to be registered after RemoveAutoRun")
	}

	// Idempotent second removal
	if err := RemoveAutoRun(); err != nil {
		t.Fatalf("second RemoveAutoRun failed: %v", err)
	}

	// Unrelated autostart entry must remain untouched
	if _, err := os.Stat(unrelated); err != nil {
		t.Fatalf("unrelated desktop file should not be removed: %v", err)
	}
}
