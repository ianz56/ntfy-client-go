//go:build darwin

package main

import (
	"sync/atomic"
	"testing"
)

func TestDarwinTrayCallbacksAndValidation(t *testing.T) {
	var settingsCalled atomic.Bool
	var exitCalled atomic.Bool

	setDarwinTrayCallbacks(
		func() { settingsCalled.Store(true) },
		func() { exitCalled.Store(true) },
	)
	defer setDarwinTrayCallbacks(nil, nil)

	goDarwinTraySettings()
	goDarwinTrayExit()

	if !settingsCalled.Load() {
		t.Fatal("expected goDarwinTraySettings to invoke Settings callback")
	}
	if !exitCalled.Load() {
		t.Fatal("expected goDarwinTrayExit to invoke Exit callback")
	}
}

func TestDarwinTrayInitRejectsEmptyIcon(t *testing.T) {
	tray := newAppTray()
	if err := tray.Init(nil, "test", nil, nil); err == nil {
		tray.Remove()
		t.Fatal("expected tray.Init with nil icon to return an explicit error")
	}
}
