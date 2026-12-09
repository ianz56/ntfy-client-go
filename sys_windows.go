//go:build windows

package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"
)

// hideConsole detaches this process from its console window.
// FreeConsole() completely disconnects the process from the console, so:
//   - The console window closes automatically (no process attached)
//   - No CTRL_CLOSE_EVENT is sent when the console is closed
//   - The daemon cannot be killed by closing a console window
//
// This is safe to call even when built with -H windowsgui (no-op if no console).
func hideConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	freeConsole := kernel32.NewProc("FreeConsole")
	_, _, _ = freeConsole.Call()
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
	// CREATE_NO_WINDOW prevents the subprocess from creating a console window.
	// Walk's GUI window is unaffected by this flag.
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := cmd.Start(); err != nil {
		log.Printf("Failed to start settings subprocess: %v", err)
	}
}
