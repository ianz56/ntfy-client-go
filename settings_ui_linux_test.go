//go:build linux

package main

import (
	"os"
	"testing"
)

func TestGtkInit(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("Skipping GTK test: No DISPLAY or WAYLAND_DISPLAY available")
	}

	configs, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	if len(configs) == 0 {
		t.Log("Loaded empty or default config")
	} else {
		t.Logf("Loaded %d subscription(s)", len(configs))
	}
}
