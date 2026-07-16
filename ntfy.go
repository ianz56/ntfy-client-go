package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errs:
			return err
		case line := <-lines:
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
