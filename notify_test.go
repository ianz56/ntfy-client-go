package main

import (
	"strings"
	"testing"
)

func TestValidateClickURL(t *testing.T) {
	tests := []struct {
		raw  string
		ok   bool
		want string
	}{
		{"https://example.com/path", true, "https://example.com/path"},
		{"http://localhost:8080/alert", true, "http://localhost:8080/alert"},
		{"  HTTPS://Example.COM/foo  ", true, "https://Example.COM/foo"},
		{"", false, ""},
		{"   ", false, ""},
		{"file:///C:/Windows/System32/cmd.exe", false, ""},
		{"smb://attacker.example/share", false, ""},
		{"ms-msdt:id PCWDiagnostic", false, ""},
		{"javascript:alert(1)", false, ""},
		{"cmd:/c calc.exe", false, ""},
		{"https://", false, ""},
		{"://missing-scheme", false, ""},
	}

	for _, tc := range tests {
		got, ok := ValidateClickURL(tc.raw)
		if ok != tc.ok {
			t.Errorf("ValidateClickURL(%q): ok=%v, want %v (got=%q)", tc.raw, ok, tc.ok, got)
			continue
		}
		if ok && got != tc.want {
			t.Errorf("ValidateClickURL(%q): got=%q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestSanitizeNotificationText(t *testing.T) {
	if got := SanitizeNotificationText("hello\x00world", 100); got != "helloworld" {
		t.Fatalf("expected NUL bytes stripped, got %q", got)
	}
	long := strings.Repeat("x", 300)
	got := SanitizeNotificationText(long, 256)
	if len([]rune(got)) != 256 || !strings.HasSuffix(got, "...") {
		t.Fatalf("unexpected truncation: len=%d, suffix=%q", len([]rune(got)), got[len(got)-3:])
	}
}
