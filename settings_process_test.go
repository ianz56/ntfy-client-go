package main

import (
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"
)

func TestSettingsHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_SETTINGS_HELPER") != "1" {
		return
	}
	mode := os.Getenv("SETTINGS_HELPER_MODE")
	switch mode {
	case "quick":
		time.Sleep(40 * time.Millisecond)
	case "block":
		time.Sleep(10 * time.Second)
	}
	os.Exit(0)
}

func startTestHelperCmd(t *testing.T, mode string) StartProcessFunc {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return func() (*exec.Cmd, error) {
		cmd := exec.Command(exe, "-test.run=^TestSettingsHelperProcess$")
		cmd.Env = append(os.Environ(),
			"GO_WANT_SETTINGS_HELPER=1",
			"SETTINGS_HELPER_MODE="+mode,
		)
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return cmd, nil
	}
}

func TestSettingsProcessManager_PreventsDuplicatesAndReopensAfterExit(t *testing.T) {
	mgr := NewSettingsProcessManager(startTestHelperCmd(t, "quick"), terminateProcessGracefully)
	defer mgr.Stop(200 * time.Millisecond)

	if !mgr.Open() {
		t.Fatal("expected first Open() to launch helper")
	}
	if !mgr.IsRunning() {
		t.Fatal("expected IsRunning() == true while helper is active")
	}

	// Duplicate Open() while helper is still active must be rejected
	if mgr.Open() {
		t.Fatal("expected second concurrent Open() to be prevented")
	}

	// Wait for quick helper to exit naturally and be reaped
	deadline := time.Now().Add(2 * time.Second)
	for mgr.IsRunning() && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	if mgr.IsRunning() {
		t.Fatal("expected helper to exit and be reaped")
	}

	// Should be able to open again after previous helper closed
	if !mgr.Open() {
		t.Fatal("expected Open() to succeed after previous helper exited")
	}
}

func TestSettingsProcessManager_StopTerminatesChildAndBlocksReopen(t *testing.T) {
	mgr := NewSettingsProcessManager(startTestHelperCmd(t, "block"), terminateProcessGracefully)

	if !mgr.Open() {
		t.Fatal("expected Open() to launch blocking helper")
	}
	if !mgr.IsRunning() {
		t.Fatal("expected helper to be running")
	}

	start := time.Now()
	mgr.Stop(500 * time.Millisecond)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("Stop() took too long: %v", elapsed)
	}

	if mgr.IsRunning() {
		t.Fatal("expected IsRunning() == false after Stop()")
	}
	if mgr.Open() {
		t.Fatal("expected Open() to return false after Stop()")
	}
}

func TestSettingsProcessManager_StopForceKillsUnresponsiveChild(t *testing.T) {
	noopTerminate := func(cmd *exec.Cmd) error {
		return nil // simulate child ignoring graceful close
	}
	mgr := NewSettingsProcessManager(startTestHelperCmd(t, "block"), noopTerminate)

	if !mgr.Open() {
		t.Fatal("expected Open() to launch blocking helper")
	}

	mgr.Stop(60 * time.Millisecond)
	if mgr.IsRunning() {
		t.Fatal("expected unresponsive helper to be force-killed by Stop()")
	}
}

func TestSettingsProcessManager_ConcurrentStress(t *testing.T) {
	mgr := NewSettingsProcessManager(startTestHelperCmd(t, "quick"), terminateProcessGracefully)

	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				if (id+i)%4 == 0 {
					_ = mgr.IsRunning()
				} else {
					mgr.Open()
				}
				time.Sleep(5 * time.Millisecond)
			}
		}(g)
	}
	wg.Wait()
	mgr.Stop(200 * time.Millisecond)
	if mgr.IsRunning() {
		t.Fatal("expected no running helper after Stop()")
	}
}
