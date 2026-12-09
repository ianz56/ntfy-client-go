//go:build darwin

package main

import "C"
import "sync"

var (
	darwinTrayMu         sync.RWMutex
	darwinTrayOnSettings func()
	darwinTrayOnExit     func()
)

func setDarwinTrayCallbacks(onSettings, onExit func()) {
	darwinTrayMu.Lock()
	darwinTrayOnSettings = onSettings
	darwinTrayOnExit = onExit
	darwinTrayMu.Unlock()
}

//export goDarwinTraySettings
func goDarwinTraySettings() {
	darwinTrayMu.RLock()
	fn := darwinTrayOnSettings
	darwinTrayMu.RUnlock()
	if fn != nil {
		fn()
	}
}

//export goDarwinTrayExit
func goDarwinTrayExit() {
	darwinTrayMu.RLock()
	fn := darwinTrayOnExit
	darwinTrayMu.RUnlock()
	if fn != nil {
		fn()
	}
}
