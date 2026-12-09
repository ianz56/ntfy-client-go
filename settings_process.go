package main

import (
	"log"
	"os/exec"
	"sync"
	"time"
)

type StartProcessFunc func() (*exec.Cmd, error)
type TerminateProcessFunc func(cmd *exec.Cmd) error

// SettingsProcessManager tracks the lifecycle of the -ui-mode Settings helper
// process so at most one Settings window runs at a time and daemon shutdown
// cleanly closes any open Settings window without leaving orphan processes.
type SettingsProcessManager struct {
	startFn     StartProcessFunc
	terminateFn TerminateProcessFunc

	mu       sync.Mutex
	cmd      *exec.Cmd
	done     chan struct{}
	stopping bool
}

// NewSettingsProcessManager creates a SettingsProcessManager with the given
// platform start and graceful-termination functions.
func NewSettingsProcessManager(startFn StartProcessFunc, terminateFn TerminateProcessFunc) *SettingsProcessManager {
	if startFn == nil {
		startFn = startSettingsCommand
	}
	if terminateFn == nil {
		terminateFn = terminateProcessGracefully
	}
	return &SettingsProcessManager{
		startFn:     startFn,
		terminateFn: terminateFn,
	}
}

// Open launches the Settings helper subprocess if one is not already running.
// Returns true if a new subprocess was started, false if one is already active
// or shutdown is in progress.
func (m *SettingsProcessManager) Open() bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopping {
		return false
	}
	if m.cmd != nil {
		select {
		case <-m.done:
			m.cmd = nil
		default:
			// Helper is already running; prevent duplicate Settings windows.
			return false
		}
	}

	cmd, err := m.startFn()
	if err != nil {
		log.Printf("Failed to start settings subprocess: %v", err)
		return false
	}

	done := make(chan struct{})
	m.cmd = cmd
	m.done = done

	go func(c *exec.Cmd, ch chan struct{}) {
		_ = c.Wait()
		m.mu.Lock()
		if m.cmd == c {
			m.cmd = nil
		}
		m.mu.Unlock()
		close(ch)
	}(cmd, done)

	return true
}

// IsRunning reports whether a Settings helper subprocess is currently active.
func (m *SettingsProcessManager) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd == nil {
		return false
	}
	select {
	case <-m.done:
		return false
	default:
		return true
	}
}

// Stop prevents new Settings subprocesses from starting and terminates any
// currently running Settings helper, waiting up to gracefulTimeout before
// forcing termination.
func (m *SettingsProcessManager) Stop(gracefulTimeout time.Duration) {
	m.mu.Lock()
	m.stopping = true
	cmd := m.cmd
	done := m.done
	m.mu.Unlock()

	if cmd == nil || done == nil {
		return
	}

	select {
	case <-done:
		return
	default:
	}

	if err := m.terminateFn(cmd); err != nil {
		log.Printf("Warning: Graceful settings termination failed: %v", err)
	}

	if gracefulTimeout <= 0 {
		gracefulTimeout = time.Second
	}

	timer := time.NewTimer(gracefulTimeout)
	defer timer.Stop()

	select {
	case <-done:
		return
	case <-timer.C:
	}

	if cmd.Process != nil {
		if err := cmd.Process.Kill(); err != nil {
			log.Printf("Warning: Failed to force-kill settings subprocess: %v", err)
		}
	}

	forceTimer := time.NewTimer(500 * time.Millisecond)
	defer forceTimer.Stop()
	select {
	case <-done:
	case <-forceTimer.C:
	}
}
