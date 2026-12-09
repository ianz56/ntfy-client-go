//go:build linux

package main

import (
	"os"
	"testing"
)

func TestLinuxValidateSubscriptionHelper(t *testing.T) {
	s, err := NormalizeServerURL("https://ntfy.sh/")
	if err != nil || s != "https://ntfy.sh" {
		t.Fatalf("unexpected NormalizeServerURL result: %q, %v", s, err)
	}
	if _, err := NormalizeServerURL("ftp://invalid"); err == nil {
		t.Fatal("expected error for ftp:// scheme")
	}
	if _, err := ValidateTopic("bad/topic"); err == nil {
		t.Fatal("expected error for topic containing slash")
	}
}

func TestLinuxGTKSettingsWindowSmoke(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no DISPLAY or WAYLAND_DISPLAY available; run under xvfb-run")
	}
	res := smokeTestGTKSettingsWindow()
	if res != 0 {
		t.Fatalf("expected smokeTestGTKSettingsWindow() == 0 (clean close), got %d", res)
	}
}
