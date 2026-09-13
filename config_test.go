package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetConfigPath(t *testing.T) {
	path := getConfigPath()
	if path == "" {
		t.Fatal("getConfigPath returned empty string")
	}
	if filepath.Base(path) != "config.json" {
		t.Fatalf("expected config.json, got %s", filepath.Base(path))
	}
	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Fatalf("expected config dir %s to exist", dir)
	}
}

func TestLoadAndSaveConfig(t *testing.T) {
	// Backup original config if exists
	origPath := getConfigPath()
	var origData []byte
	hadOrig := false
	if data, err := os.ReadFile(origPath); err == nil {
		origData = data
		hadOrig = true
	}
	defer func() {
		if hadOrig {
			_ = os.WriteFile(origPath, origData, 0644)
		} else {
			_ = os.Remove(origPath)
		}
	}()

	// Test saving custom config
	testConfigs := []SubscriptionConfig{
		{Server: "https://ntfy.sh", Topic: "unit-test-1"},
		{Server: "https://custom.ntfy.net", Topic: "unit-test-2"},
	}

	if err := saveConfig(testConfigs); err != nil {
		t.Fatalf("saveConfig failed: %v", err)
	}

	loaded, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	if len(loaded) != 2 {
		t.Fatalf("expected 2 configs, got %d", len(loaded))
	}
	if loaded[0].Topic != "unit-test-1" || loaded[1].Server != "https://custom.ntfy.net" {
		t.Fatalf("unexpected loaded config content: %+v", loaded)
	}
}

func TestAutoRunLifecycle(t *testing.T) {
	// Clean initial state
	_ = RemoveAutoRun()

	if IsAutoRunRegistered() {
		t.Fatal("expected autorun not to be registered after RemoveAutoRun")
	}

	if err := SaveConfigAndSetupAutoRun(); err != nil {
		t.Fatalf("SaveConfigAndSetupAutoRun failed: %v", err)
	}

	if !IsAutoRunRegistered() {
		t.Fatal("expected autorun to be registered after SaveConfigAndSetupAutoRun")
	}

	if err := RemoveAutoRun(); err != nil {
		t.Fatalf("RemoveAutoRun failed: %v", err)
	}

	if IsAutoRunRegistered() {
		t.Fatal("expected autorun to not be registered after second RemoveAutoRun")
	}
}
