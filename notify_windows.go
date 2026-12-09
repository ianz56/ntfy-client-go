//go:build windows

package main

import (
	"github.com/go-toast/toast"
)

// ShowNotification displays a native Windows toast notification.
func ShowNotification(title, message, clickURL string) error {
	safeTitle := SanitizeNotificationText(title, maxNotificationTitleRunes)
	safeMessage := SanitizeNotificationText(message, maxNotificationMessageRunes)

	notification := toast.Notification{
		AppID:   "ntfy-client",
		Title:   safeTitle,
		Message: safeMessage,
	}
	if safeURL, ok := ValidateClickURL(clickURL); ok {
		notification.Actions = []toast.Action{
			{Type: "protocol", Label: "Open Link", Arguments: safeURL},
		}
	}
	return notification.Push()
}
