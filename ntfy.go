package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// NtfyMessage represents the JSON structure sent by ntfy.sh
type NtfyMessage struct {
	ID       string   `json:"id"`
	Time     int64    `json:"time"`
	Event    string   `json:"event"`
	Topic    string   `json:"topic"`
	Title    string   `json:"title"`
	Message  string   `json:"message"`
	Priority int      `json:"priority"`
	Tags     []string `json:"tags"`
	Click    string   `json:"click"`
}

// SubscribeWithContext listens to the given ntfy topic and handles cancellations using context
func SubscribeWithContext(ctx context.Context, server, topic string, handler func(NtfyMessage)) error {
	url := fmt.Sprintf("%s/%s/json", server, topic)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	
	// Create channel to read scanner input to respect ctx cancellation
	lines := make(chan []byte)
	errs := make(chan error, 1)

	go func() {
		for scanner.Scan() {
			lines <- scanner.Bytes()
		}
		errs <- scanner.Err()
	}()

	// ntfy.sh sends a newline keepalive every 45 seconds.
	// If we don't receive any data (keepalive or message) for 75 seconds,
	// we assume the connection is dead/hung and force reconnect.
	const idleTimeout = 75 * time.Second
	watchdog := time.NewTimer(idleTimeout)
	defer watchdog.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errs:
			return err
		case <-watchdog.C:
			// Force close the connection body to release the blocked goroutine
			resp.Body.Close()
			return fmt.Errorf("connection idle timeout (no data for %v)", idleTimeout)
		case line := <-lines:
			// Reset watchdog timer
			if !watchdog.Stop() {
				select {
				case <-watchdog.C:
				default:
				}
			}
			watchdog.Reset(idleTimeout)

			if len(line) == 0 {
				continue
			}

			var msg NtfyMessage
			if err := json.Unmarshal(line, &msg); err != nil {
				continue
			}

			if msg.Event == "message" {
				handler(msg)
			}
		}
	}
}
