package main

import (
	"net/url"
	"strings"
)

const (
	maxNotificationTitleRunes   = 256
	maxNotificationMessageRunes = 2048
)

// ValidateClickURL ensures a notification click URL uses a safe http/https scheme
// and has a valid host. Dangerous schemes such as file://, smb://, cmd:, ms-msdt:
// are rejected to prevent arbitrary protocol execution from untrusted payloads.
func ValidateClickURL(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return "", false
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", false
	}

	if u.Host == "" {
		return "", false
	}

	return u.String(), true
}

// SanitizeNotificationText removes NUL bytes and bounds text length for safe toast rendering.
func SanitizeNotificationText(s string, maxRunes int) string {
	cleaned := strings.ReplaceAll(s, "\x00", "")
	if maxRunes <= 0 {
		return cleaned
	}
	runes := []rune(cleaned)
	if len(runes) <= maxRunes {
		return cleaned
	}
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}
