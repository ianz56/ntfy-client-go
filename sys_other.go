//go:build !windows

package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"
)

func hideConsole() {}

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
