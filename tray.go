package main

// appTray abstracts system tray / menu bar lifecycle with explicit error reporting.
type appTray interface {
	Init(icon []byte, tooltip string, onSettings func(), onExit func()) error
	Run() error
	Remove()
}
