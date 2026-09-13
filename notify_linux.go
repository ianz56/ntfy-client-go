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

func initNotificationListener(conn *dbus.Conn) {
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.Notifications"),
		dbus.WithMatchMember("ActionInvoked"),
	); err != nil {
		log.Printf("Warning: Failed to add D-Bus match for ActionInvoked: %v", err)
		return
	}

	ch := make(chan *dbus.Signal, 10)
	conn.Signal(ch)
	go func() {
		for sig := range ch {
			if sig == nil {
				return
			}
			if sig.Name == "org.freedesktop.Notifications.ActionInvoked" && len(sig.Body) >= 2 {
				id, ok1 := sig.Body[0].(uint32)
				actionKey, ok2 := sig.Body[1].(string)
				if ok1 && ok2 && (actionKey == "default" || actionKey == "view") {
					actionsLock.Lock()
					url, exists := pendingURLs[id]
					if exists {
						delete(pendingURLs, id)
					}
					actionsLock.Unlock()

					if exists && url != "" {
						_ = exec.Command("xdg-open", url).Start()
					}
				}
			}
		}
	}()
}

// ShowNotification displays a native desktop notification via D-Bus org.freedesktop.Notifications
// with fallback to notify-send.
func ShowNotification(title, message, clickURL string) error {
	conn, err := dbus.SessionBus()
	if err == nil {
		actionsOnce.Do(func() {
			initNotificationListener(conn)
		})

		obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")

		var actions []string
		if clickURL != "" {
			actions = []string{"default", "Open", "view", "Open Link"}
		}

		hints := make(map[string]dbus.Variant)

		var notifID uint32
		call := obj.Call(
			"org.freedesktop.Notifications.Notify",
			0,
			"ntfy-client",
			uint32(0),
			"dialog-information",
			title,
			message,
			actions,
			hints,
			int32(6000),
		)

		if call.Err == nil {
			if err := call.Store(&notifID); err == nil && clickURL != "" {
				actionsLock.Lock()
				pendingURLs[notifID] = clickURL
				actionsLock.Unlock()
			}
			return nil
		}
		log.Printf("D-Bus notification failed: %v. Falling back to notify-send...", call.Err)
	}

	// Fallback to notify-send utility
	args := []string{title, message}
	if clickURL != "" {
		args = append(args, "--action=default=Open")
	}
	cmd := exec.Command("notify-send", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to send notification via notify-send: %w", err)
	}
	return nil
}

