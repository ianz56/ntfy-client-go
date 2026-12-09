//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDarwinLaunchAgentLifecycle(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	agentsDir := filepath.Join(tmpHome, "Library", "LaunchAgents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatal(err)
	}
	unrelated := filepath.Join(agentsDir, "com.example.other.plist")
	if err := os.WriteFile(unrelated, []byte("<plist/>"), 0644); err != nil {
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

	plistPath, err := getLaunchAgentPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(plistPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), launchAgentLabel) || !strings.Contains(string(data), "<key>RunAtLoad</key>") {
		t.Fatalf("unexpected plist content:\n%s", string(data))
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

	// Unrelated plist must remain intact
	if _, err := os.Stat(unrelated); err != nil {
		t.Fatalf("unrelated plist should not be removed: %v", err)
	}
}
