//go:build !darwin

package main

import "github.com/gogpu/systray"

type systrayAppTray struct {
	tray *systray.SystemTray
}

func newAppTray() appTray {
	return &systrayAppTray{}
}

func (t *systrayAppTray) Init(icon []byte, tooltip string, onSettings func(), onExit func()) error {
	tray := systray.New()
	tray.SetIcon(icon)
	tray.SetTooltip(tooltip)

	menu := systray.NewMenu()
	menu.Add("Settings", onSettings)
	menu.AddSeparator()
	menu.Add("Exit", onExit)

	tray.SetMenu(menu)
	tray.Show()
	t.tray = tray
	return nil
}

func (t *systrayAppTray) Run() error {
	if t.tray == nil {
		return nil
	}
	return t.tray.Run()
}

func (t *systrayAppTray) Remove() {
	if t.tray != nil {
		t.tray.Remove()
	}
}
