//go:build linux

package main

import (
	"bufio"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"
)

type mockNotificationsServer struct {
	mu      sync.Mutex
	calls   []mockNotifyCall
	nextID  uint32
}

type mockNotifyCall struct {
	AppName string
	Summary string
	Body    string
	Actions []string
}

func (m *mockNotificationsServer) Notify(
	appName string,
	replacesID uint32,
	appIcon string,
	summary string,
	body string,
	actions []string,
	hints map[string]dbus.Variant,
	expireTimeout int32,
) (uint32, *dbus.Error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	m.calls = append(m.calls, mockNotifyCall{
		AppName: appName,
		Summary: summary,
		Body:    body,
		Actions: actions,
	})
	return m.nextID, nil
}

func TestLinuxDBusNotifications(t *testing.T) {
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon not installed")
	}

	cmd := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start dbus-daemon: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	reader := bufio.NewReader(stdout)
	addr, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("failed to read dbus address: %v", err)
	}
	addr = strings.TrimSpace(addr)

	serverConn, err := dbus.Dial(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer serverConn.Close()
	if err := serverConn.Auth(nil); err != nil {
		t.Fatal(err)
	}
	if err := serverConn.Hello(); err != nil {
		t.Fatal(err)
	}

	mock := &mockNotificationsServer{}
	if err := serverConn.Export(mock, "/org/freedesktop/Notifications", "org.freedesktop.Notifications"); err != nil {
		t.Fatal(err)
	}
	reply, err := serverConn.RequestName("org.freedesktop.Notifications", dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("failed to own org.freedesktop.Notifications: err=%v reply=%v", err, reply)
	}

	clientConn, err := dbus.Dial(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer clientConn.Close()
	if err := clientConn.Auth(nil); err != nil {
		t.Fatal(err)
	}
	if err := clientConn.Hello(); err != nil {
		t.Fatal(err)
	}

	// Valid HTTPS URL + NUL byte sanitization
	if err := showNotificationOnConn(clientConn, "Alert\x00", "Server up", "https://example.com/alert"); err != nil {
		t.Fatalf("showNotificationOnConn failed: %v", err)
	}

	// Dangerous file:// URL must be stripped
	if err := showNotificationOnConn(clientConn, "Untrusted", "Body", "file:///etc/passwd"); err != nil {
		t.Fatalf("showNotificationOnConn failed: %v", err)
	}

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if len(mock.calls) != 2 {
		t.Fatalf("expected 2 D-Bus Notify calls, got %d", len(mock.calls))
	}
	if mock.calls[0].Summary != "Alert" || len(mock.calls[0].Actions) == 0 {
		t.Fatalf("unexpected first call: %+v", mock.calls[0])
	}
	if len(mock.calls[1].Actions) != 0 {
		t.Fatalf("expected no actions for rejected file:// URL, got %+v", mock.calls[1].Actions)
	}
}
