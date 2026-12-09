//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDarwinLaunchAgentLifecycle(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	agentsDir := filepath.Join(tmpHome, "Library", "LaunchAgents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Keep the test deterministic and avoid touching the runner's real launchd domain.
	binDir := filepath.Join(tmpHome, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	launchctl := filepath.Join(binDir, "launchctl")
	if err := os.WriteFile(launchctl, []byte("#!/bin/sh\\nexit 0\\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	unrelated := filepath.Join(agentsDir, "com.example.other.plist")
	if err := os.WriteFile(unrelated, []byte("<plist/>"), 0644); err != nil {
		t.Fatal(err)
	}

	if IsAutoRunRegistered() {
		t.Fatal("expected autorun not to be registered initially")
	}

	if err := SaveConfigAndSetupAutoRun(); err != nil {
		t.Fatalf("SaveConfigAndSetupAutoRun failed: %v", err)
	}
	if !IsAutoRunRegistered() {
		t.Fatal("expected autorun to be registered after SaveConfigAndSetupAutoRun")
	}

	plistPath, err := getLaunchAgentPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(plistPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), launchAgentLabel) || !strings.Contains(string(data), "<key>RunAtLoad</key>") {
		t.Fatalf("unexpected plist content:\n%s", string(data))
	}

	if err := RemoveAutoRun(); err != nil {
		t.Fatalf("RemoveAutoRun failed: %v", err)
	}
	if IsAutoRunRegistered() {
		t.Fatal("expected autorun not to be registered after RemoveAutoRun")
	}

	// Idempotent second removal
	if err := RemoveAutoRun(); err != nil {
		t.Fatalf("second RemoveAutoRun failed: %v", err)
	}

	// Unrelated plist must remain intact
	if _, err := os.Stat(unrelated); err != nil {
		t.Fatalf("unrelated plist should not be removed: %v", err)
	}
}


func TestSaveConfigAndSetupAutoRunReportsBootstrapFailure(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	binDir := filepath.Join(tmpHome, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	launchctl := filepath.Join(binDir, "launchctl")
	script := "#!/bin/sh\\nif [ \\"$1\\" = \\"bootstrap\\" ]; then exit 17; fi\\nexit 0\\n"
	if err := os.WriteFile(launchctl, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	err := SaveConfigAndSetupAutoRun()
	if err == nil {
		t.Fatal("expected LaunchAgent bootstrap failure to be returned")
	}

	plistPath, pathErr := getLaunchAgentPath()
	if pathErr != nil {
		t.Fatal(pathErr)
	}
	if _, statErr := os.Stat(plistPath); statErr != nil {
		t.Fatalf("LaunchAgent plist should remain installed for diagnosis/next login: %v", statErr)
	}
}
