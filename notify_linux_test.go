//go:build linux

package main

import (
	"testing"
)

func TestShowNotification(t *testing.T) {
	err := ShowNotification("ntfy Test Title", "Testing notification body from Go test", "")
	if err != nil {
		t.Fatalf("ShowNotification failed: %v", err)
	}
}

func TestShowNotificationWithClick(t *testing.T) {
	err := ShowNotification("ntfy Click Test", "Testing notification with click URL", "https://ntfy.sh")
	if err != nil {
		t.Fatalf("ShowNotification with click URL failed: %v", err)
	}
}
