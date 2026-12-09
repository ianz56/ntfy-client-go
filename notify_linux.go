//go:build linux

package main

import (
	"fmt"
	"log"
	"os/exec"
	"sync"

	"github.com/godbus/dbus/v5"
)

var (
	actionsOnce sync.Once
	actionsLock sync.Mutex
	pendingURLs = make(map[uint32]string)
)

const maxPendingNotificationURLs = 128

func initNotificationListener(conn *dbus.Conn) {
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.Notifications"),
		dbus.WithMatchMember("ActionInvoked"),
	); err != nil {
		log.Printf("Warning: Failed to add D-Bus match for ActionInvoked: %v", err)
		return
	}
	_ = conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.Notifications"),
		dbus.WithMatchMember("NotificationClosed"),
	)

	ch := make(chan *dbus.Signal, 16)
	conn.Signal(ch)
	go func() {
		for sig := range ch {
			if sig == nil {
				return
			}
			switch sig.Name {
			case "org.freedesktop.Notifications.ActionInvoked":
				if len(sig.Body) < 2 {
					continue
				}
				id, ok1 := sig.Body[0].(uint32)
				actionKey, ok2 := sig.Body[1].(string)
				if ok1 && ok2 && (actionKey == "default" || actionKey == "view") {
					actionsLock.Lock()
					rawURL, exists := pendingURLs[id]
					if exists {
						delete(pendingURLs, id)
					}
					actionsLock.Unlock()

					if exists {
						if safeURL, ok := ValidateClickURL(rawURL); ok {
							_ = exec.Command("xdg-open", safeURL).Start()
						}
					}
				}
			case "org.freedesktop.Notifications.NotificationClosed":
				if len(sig.Body) >= 1 {
					if id, ok := sig.Body[0].(uint32); ok {
						actionsLock.Lock()
						delete(pendingURLs, id)
						actionsLock.Unlock()
					}
				}
			}
		}
	}()
}

// ShowNotification displays a native desktop notification via D-Bus
// org.freedesktop.Notifications, falling back to notify-send if D-Bus fails.
func ShowNotification(title, message, clickURL string) error {
	safeTitle := SanitizeNotificationText(title, maxNotificationTitleRunes)
	safeMessage := SanitizeNotificationText(message, maxNotificationMessageRunes)
	safeURL, hasValidURL := ValidateClickURL(clickURL)

	conn, err := dbus.SessionBus()
	if err == nil {
		return showNotificationOnConn(conn, title, message, clickURL)
	}

	return sendViaNotifySend(safeTitle, safeMessage, safeURL, hasValidURL, err)
}

func showNotificationOnConn(conn *dbus.Conn, title, message, clickURL string) error {
	safeTitle := SanitizeNotificationText(title, maxNotificationTitleRunes)
	safeMessage := SanitizeNotificationText(message, maxNotificationMessageRunes)
	safeURL, hasValidURL := ValidateClickURL(clickURL)

	actionsOnce.Do(func() {
		initNotificationListener(conn)
	})

	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")

	var actions []string
	if hasValidURL {
		actions = []string{"default", "Open", "view", "Open Link"}
	}

	hints := map[string]dbus.Variant{}
	var notifID uint32
	call := obj.Call(
		"org.freedesktop.Notifications.Notify",
		0,
		"ntfy-client",
		uint32(0),
		"dialog-information",
		safeTitle,
		safeMessage,
		actions,
		hints,
		int32(6000),
	)

	if call.Err == nil {
		if err := call.Store(&notifID); err == nil && hasValidURL {
			actionsLock.Lock()
			if len(pendingURLs) >= maxPendingNotificationURLs {
				clear(pendingURLs)
			}
			pendingURLs[notifID] = safeURL
			actionsLock.Unlock()
		}
		return nil
	}

	return sendViaNotifySend(safeTitle, safeMessage, safeURL, hasValidURL, call.Err)
}

func sendViaNotifySend(safeTitle, safeMessage, safeURL string, hasValidURL bool, dbusErr error) error {
	args := []string{}
	if hasValidURL {
		args = append(args, "--action=default=Open")
	}
	args = append(args, "--", safeTitle, safeMessage)

	cmd := exec.Command("notify-send", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("D-Bus notification failed (%v) and notify-send failed: %w", dbusErr, err)
	}
	return nil
}
