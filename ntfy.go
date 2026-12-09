package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// ntfy.sh sends a keepalive event/newline every 45 seconds.
	// If no data arrives for 75 seconds, we assume the connection is dead/hung.
	defaultIdleTimeout = 75 * time.Second

	// maxScanTokenSize allows large JSON message payloads (up to 4 MiB)
	// instead of failing at bufio.MaxScanTokenSize (64 KiB).
	maxScanTokenSize = 4 * 1024 * 1024
)

var defaultStreamClient = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		ForceAttemptHTTP2:     true,
	},
	// Timeout must remain 0 for long-lived streaming connections.
}

// NtfyMessage represents the JSON structure sent by ntfy.sh.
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

// NormalizeServerURL validates and normalizes a ntfy server base URL
// without altering custom self-hosted path prefixes.
func NormalizeServerURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("server URL cannot be empty")
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid server URL: %w", err)
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", errors.New("server URL must start with http:// or https://")
	}
	if u.Host == "" {
		return "", errors.New("server URL must include a host")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("server URL must not contain query parameters or fragments")
	}

	u.Scheme = scheme
	u.Path = strings.TrimRight(u.Path, "/")
	return strings.TrimRight(u.String(), "/"), nil
}

// ValidateTopic validates a ntfy topic name.
func ValidateTopic(raw string) (string, error) {
	topic := strings.TrimSpace(raw)
	if topic == "" {
		return "", errors.New("topic cannot be empty")
	}
	if strings.ContainsAny(topic, "/?#\\ \t\r\n") {
		return "", errors.New("topic must not contain slashes, query characters, or whitespace")
	}
	if topic == "." || topic == ".." || strings.Contains(topic, "..") {
		return "", errors.New("topic contains invalid path sequence")
	}
	return topic, nil
}

func buildSubscribeURL(server, topic string) (string, error) {
	normServer, err := NormalizeServerURL(server)
	if err != nil {
		return "", err
	}
	normTopic, err := ValidateTopic(topic)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/json", normServer, url.PathEscape(normTopic)), nil
}

// SubscribeWithContext listens to the given ntfy topic and handles cancellations using context.
func SubscribeWithContext(ctx context.Context, server, topic string, handler func(NtfyMessage)) error {
	return subscribeWithOptions(ctx, defaultStreamClient, server, topic, defaultIdleTimeout, handler)
}

type scanResult struct {
	line []byte
	err  error
}

func subscribeWithOptions(
	ctx context.Context,
	client *http.Client,
	server, topic string,
	idleTimeout time.Duration,
	handler func(NtfyMessage),
) error {
	endpoint, err := buildSubscribeURL(server, topic)
	if err != nil {
		return err
	}
	if client == nil {
		client = defaultStreamClient
	}
	if idleTimeout <= 0 {
		idleTimeout = defaultIdleTimeout
	}

	streamCtx, streamCancel := context.WithCancel(ctx)
	defer streamCancel()

	req, err := http.NewRequestWithContext(streamCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxScanTokenSize)

	results := make(chan scanResult)
	readerDone := make(chan struct{})

	go func() {
		defer close(readerDone)
		for scanner.Scan() {
			// Copy bytes so scanner's internal buffer can be safely reused.
			raw := scanner.Bytes()
			cp := make([]byte, len(raw))
			copy(cp, raw)

			select {
			case results <- scanResult{line: cp}:
			case <-streamCtx.Done():
				return
			}
		}

		scanErr := scanner.Err()
		if scanErr == nil {
			scanErr = fmt.Errorf("stream closed by server: %w", io.EOF)
		}
		select {
		case results <- scanResult{err: scanErr}:
		case <-streamCtx.Done():
		}
	}()

	cleanup := func() {
		streamCancel()
		_ = resp.Body.Close()
		<-readerDone
	}

	watchdog := time.NewTimer(idleTimeout)
	defer watchdog.Stop()

	for {
		select {
		case <-ctx.Done():
			cleanup()
			return ctx.Err()

		case <-watchdog.C:
			cleanup()
			return fmt.Errorf("connection idle timeout (no data for %v)", idleTimeout)

		case res := <-results:
			if res.err != nil {
				cleanup()
				return res.err
			}

			if !watchdog.Stop() {
				select {
				case <-watchdog.C:
				default:
				}
			}
			watchdog.Reset(idleTimeout)

			trimmed := bytes.TrimSpace(res.line)
			if len(trimmed) == 0 {
				continue
			}

			var msg NtfyMessage
			if err := json.Unmarshal(trimmed, &msg); err != nil {
				continue
			}

			if msg.Event == "message" && handler != nil {
				handler(msg)
			}
		}
	}
}
