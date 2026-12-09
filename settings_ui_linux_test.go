//go:build linux

package main

import "testing"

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
