package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"os"
	"github.com/gogpu/systray"
)

//go:embed icon.png
var iconBytes []byte

func main() {
	topic := flag.String("topic", "", "ntfy topic to subscribe to")
	server := flag.String("server", "https://ntfy.sh", "ntfy server address")
	setupAutoRun := flag.Bool("autorun", false, "Set application to run automatically on Windows startup using current config")
	removeAutoRun := flag.Bool("no-autorun", false, "Remove application from Windows startup")
	flag.Parse()

	if *removeAutoRun {
		err := RemoveAutoRun()
		if err != nil {
			log.Fatalf("Failed to remove autorun: %v", err)
		}
		fmt.Println("Successfully removed from Windows Startup registry.")
		return
	}

	if *topic == "" {
		log.Fatal("Error: -topic argument is required")
	}

	if *setupAutoRun {
		err := SaveConfigAndSetupAutoRun(*topic, *server)
		if err != nil {
			log.Fatalf("Failed to setup autorun: %v", err)
		}
		fmt.Println("Successfully configured to run automatically on Windows Startup with these options.")
	}

	fmt.Printf("Subscribing to topic '%s' on %s...\n", *topic, *server)

	// Send initial startup notification
	err := ShowNotification("ntfy Client Started", fmt.Sprintf("Monitoring topic: %s", *topic), "")
	if err != nil {
		log.Printf("Warning: Failed to show startup notification: %v", err)
	}

	// Start ntfy subscription in a background goroutine
	go func() {
		err := Subscribe(*server, *topic, func(msg NtfyMessage) {
			fmt.Printf("[%s] %s: %s\n", msg.Topic, msg.Title, msg.Message)
			title := msg.Title
			if title == "" {
				title = fmt.Sprintf("ntfy: %s", msg.Topic)
			}
			
			err := ShowNotification(title, msg.Message, msg.Click)
			if err != nil {
				log.Printf("Error showing notification: %v", err)
			}
		})
		if err != nil {
			log.Printf("Subscription failed: %v", err)
			systray.New().Remove()
			os.Exit(1)
		}
	}()

	// Initialize and run the System Tray Menu
	tray := systray.New()
	tray.SetIcon(iconBytes)
	tray.SetTooltip(fmt.Sprintf("ntfy Client: %s", *topic))

	menu := systray.NewMenu()
	
	infoItem := fmt.Sprintf("Topic: %s", *topic)
	menu.Add(infoItem, func() {})
	menu.Add("---", nil) // Separator is just empty/nil handler

	menu.Add("Exit", func() {
		tray.Remove()
		os.Exit(0)
	})

	tray.SetMenu(menu)
	tray.Show()

	if err := tray.Run(); err != nil {
		log.Fatalf("System Tray run failed: %v", err)
	}
}
