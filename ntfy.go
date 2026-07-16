package main

import (
	"bufio"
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

// Subscribe listens to the given ntfy topic and invokes a handler callback for each message
func Subscribe(server, topic string, handler func(NtfyMessage)) error {
	url := fmt.Sprintf("%s/%s/json", server, topic)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var msg NtfyMessage
		if err := json.Unmarshal(line, &msg); err != nil {
			// Skip or log parsing errors for keep-alive comments or malformed lines
			continue
		}

		// ntfy sends "open" and "keepalive" events which do not contain user messages
		if msg.Event == "message" {
			handler(msg)
		}
	}

	return scanner.Err()
}
