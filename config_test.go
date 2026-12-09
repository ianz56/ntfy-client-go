package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSaveAndLoadConfigFromPath(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "ntfy-client", "config.json")

	want := []SubscriptionConfig{
		{Server: "https://ntfy.sh", Topic: "unit-test-1"},
		{Server: "https://custom.ntfy.net/sub", Topic: "unit-test-2"},
	}

	if err := saveConfigToPath(cfgPath, want); err != nil {
		t.Fatalf("saveConfigToPath failed: %v", err)
	}

	got, err := loadConfigFromPath(cfgPath)
	if err != nil {
		t.Fatalf("loadConfigFromPath failed: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d configs, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d: got %+v, want %+v", i, got[i], want[i])
		}
	}

	// Ensure no leftover temp files remain in the config directory
	entries, err := os.ReadDir(filepath.Dir(cfgPath))
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".config-") {
			t.Fatalf("leftover temp file found: %s", entry.Name())
		}
	}
}

func TestLoadConfigFromPath_MissingCreatesDefault(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	got, err := loadConfigFromPath(cfgPath)
	if err != nil {
		t.Fatalf("expected default config, got error: %v", err)
	}
	if len(got) != 1 || got[0].Topic != placeholderTopic {
		t.Fatalf("unexpected default config: %+v", got)
	}
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected default config file to be created: %v", err)
	}
}

func TestLoadConfigFromPath_EmptyFilePreservedAndErrors(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	if err := os.WriteFile(cfgPath, []byte("   \n"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadConfigFromPath(cfgPath); err == nil {
		t.Fatal("expected error for empty config file, got nil")
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "   \n" {
		t.Fatalf("empty config file was modified: %q", string(data))
	}
}

func TestLoadConfigFromPath_InvalidJSONPreservedAndBackedUp(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	corruptContent := `[{"server": "https://ntfy.sh", "topic": "my-secret"`

	if err := os.WriteFile(cfgPath, []byte(corruptContent), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadConfigFromPath(cfgPath); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}

	// Original file must remain intact
	origData, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(origData) != corruptContent {
		t.Fatalf("corrupt config file was overwritten: %q", string(origData))
	}

	// Backup file must be created with original contents
	bakData, err := os.ReadFile(cfgPath + ".corrupt.bak")
	if err != nil {
		t.Fatalf("expected backup file: %v", err)
	}
	if string(bakData) != corruptContent {
		t.Fatalf("backup content mismatch: %q", string(bakData))
	}
}

func TestLoadConfigFromPath_NullJSONErrors(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(cfgPath, []byte("null"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadConfigFromPath(cfgPath); err == nil {
		t.Fatal("expected error for null JSON, got nil")
	}
}

func TestSaveConfigToPath_PermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permission test requires non-root POSIX environment")
	}

	tmpDir := t.TempDir()
	readOnlyDir := filepath.Join(tmpDir, "readonly")
	if err := os.MkdirAll(readOnlyDir, 0500); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(readOnlyDir, 0700) }()

	cfgPath := filepath.Join(readOnlyDir, "config.json")
	err := saveConfigToPath(cfgPath, []SubscriptionConfig{{Server: "https://ntfy.sh", Topic: "t"}})
	if err == nil {
		t.Fatal("expected permission error, got nil")
	}
}

func TestNormalizeSubscriptionsForRun_DeduplicatesAndFilters(t *testing.T) {
	input := []SubscriptionConfig{
		{Server: "https://ntfy.sh", Topic: placeholderTopic},
		{Server: "https://ntfy.sh", Topic: ""},
		{Server: "https://ntfy.sh/", Topic: "alerts"},
		{Server: "https://ntfy.sh", Topic: "alerts"},
		{Server: "not-a-url", Topic: "alerts"},
		{Server: "https://custom.example.com/ntfy/", Topic: "ops"},
	}

	got := NormalizeSubscriptionsForRun(input)
	if len(got) != 2 {
		t.Fatalf("expected 2 normalized configs, got %d: %+v", len(got), got)
	}
	if got[0].Server != "https://ntfy.sh" || got[0].Topic != "alerts" {
		t.Fatalf("unexpected first entry: %+v", got[0])
	}
	if got[1].Server != "https://custom.example.com/ntfy" || got[1].Topic != "ops" {
		t.Fatalf("unexpected second entry: %+v", got[1])
	}
}
