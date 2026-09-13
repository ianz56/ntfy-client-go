//go:build linux

package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"
)

// hideConsole is a no-op on Linux.
func hideConsole() {
	// Not applicable on Linux desktop
}

// openSettingsSubprocess launches a new process with -ui-mode to show the
// settings window independently from the daemon.
func openSettingsSubprocess() {
	exePath, err := os.Executable()
	if err != nil {
		log.Printf("Failed to get executable path: %v", err)
		return
	}
	cmd := exec.Command(exePath, "-ui-mode")
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
	if err := cmd.Start(); err != nil {
		log.Printf("Failed to start settings subprocess: %v", err)
	}
}

