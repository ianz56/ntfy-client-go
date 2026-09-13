//go:build windows

package main

import (
	"github.com/go-toast/toast"
)

// ShowNotification displays a native Windows toast notification
func ShowNotification(title, message, clickURL string) error {
	notification := toast.Notification{
		AppID:   "ntfy-client",
		Title:   title,
		Message: message,
	}
	if clickURL != "" {
		notification.Actions = []toast.Action{
			{Type: "protocol", Label: "Open Link", Arguments: clickURL},
		}
	}
	return notification.Push()
}

