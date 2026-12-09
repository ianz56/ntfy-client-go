package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func waitForGoroutinesToSettle(t *testing.T, baseline int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if runtime.NumGoroutine() <= baseline+1 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("goroutine leak detected: baseline=%d, current=%d", baseline, runtime.NumGoroutine())
}

func TestBuildSubscribeURL(t *testing.T) {
	tests := []struct {
		name    string
		server  string
		topic   string
		want    string
		wantErr bool
	}{
		{
			name:   "standard ntfy.sh",
			server: "https://ntfy.sh",
			topic:  "alerts",
			want:   "https://ntfy.sh/alerts/json",
		},
		{
			name:   "trailing slash trimmed",
			server: "https://ntfy.sh/",
			topic:  "alerts",
			want:   "https://ntfy.sh/alerts/json",
		},
		{
			name:   "custom self-hosted subpath preserved",
			server: "https://example.com/ntfy/",
			topic:  "my-topic",
			want:   "https://example.com/ntfy/my-topic/json",
		},
		{
			name:   "http scheme allowed",
			server: "http://127.0.0.1:8080",
			topic:  "local_topic",
			want:   "http://127.0.0.1:8080/local_topic/json",
		},
		{
			name:    "missing scheme",
			server:  "ntfy.sh",
			topic:   "alerts",
			wantErr: true,
		},
		{
			name:    "unsupported scheme",
			server:  "ftp://ntfy.sh",
			topic:   "alerts",
			wantErr: true,
		},
		{
			name:    "empty topic",
			server:  "https://ntfy.sh",
			topic:   "   ",
			wantErr: true,
		},
		{
			name:    "topic with slash",
			server:  "https://ntfy.sh",
			topic:   "a/b",
			wantErr: true,
		},
		{
			name:    "topic with query injection",
			server:  "https://ntfy.sh",
			topic:   "alerts?since=all",
			wantErr: true,
		},
		{
			name:    "topic with path traversal",
			server:  "https://ntfy.sh",
			topic:   "..",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildSubscribeURL(tc.server, tc.topic)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSubscribeWithContext_ValidAndIgnoredEvents(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/testtopic/json" {
			http.Error(w, "bad path", http.StatusBadRequest)
			return
		}
		flusher := w.(http.Flusher)
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.WriteHeader(http.StatusOK)

		_, _ = fmt.Fprintln(w, `{"id":"open1","event":"open","topic":"testtopic"}`)
		_, _ = fmt.Fprintln(w, ``)
		_, _ = fmt.Fprintln(w, `{"id":"ka1","event":"keepalive","topic":"testtopic"}`)
		_, _ = fmt.Fprintln(w, `{invalid-json-line`)
		_, _ = fmt.Fprintln(w, `{"id":"msg1","time":1700000000,"event":"message","topic":"testtopic","title":"Hello","message":"World","click":"https://example.com"}`)
		_, _ = fmt.Fprintln(w, `{"id":"msg2","time":1700000001,"event":"message","topic":"testtopic","title":"Second","message":"Body"}`)
		flusher.Flush()

		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	var received []NtfyMessage

	errCh := make(chan error, 1)
	go func() {
		errCh <- SubscribeWithContext(ctx, server.URL, "testtopic", func(msg NtfyMessage) {
			mu.Lock()
			received = append(received, msg)
			count := len(received)
			mu.Unlock()
			if count == 2 {
				cancel()
			}
		})
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for SubscribeWithContext")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 2 {
		t.Fatalf("expected 2 messages, got %d: %+v", len(received), received)
	}
	if received[0].ID != "msg1" || received[0].Title != "Hello" || received[1].ID != "msg2" {
		t.Fatalf("unexpected messages: %+v", received)
	}
}

func TestSubscribeWithContext_HTTPStatusErrors(t *testing.T) {
	for _, code := range []int{http.StatusNotFound, http.StatusInternalServerError} {
		t.Run(fmt.Sprintf("HTTP_%d", code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "error", code)
			}))
			defer server.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			err := SubscribeWithContext(ctx, server.URL, "testtopic", nil)
			if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%d", code)) {
				t.Fatalf("expected error containing %d, got %v", code, err)
			}
		})
	}
}

func TestSubscribeWithContext_ConnectionClosedEOF(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, `{"id":"msg1","event":"message","topic":"t","message":"hi"}`)
	}))
	defer server.Close()

	var count atomic.Int32
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := SubscribeWithContext(ctx, server.URL, "t", func(msg NtfyMessage) {
		count.Add(1)
	})
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
	if count.Load() != 1 {
		t.Fatalf("expected 1 message before EOF, got %d", count.Load())
	}
}

func TestSubscribeWithContext_UnexpectedAbruptClose(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("webserver doesn't support hijacking")
		}
		conn, buf, err := hj.Hijack()
		if err != nil {
			t.Fatal(err)
		}
		_, _ = buf.WriteString("HTTP/1.1 200 OK\r\nContent-Type: application/x-ndjson\r\n\r\n{\"id\":\"partial\"")
		_ = buf.Flush()
		_ = conn.Close()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := SubscribeWithContext(ctx, server.URL, "t", nil)
	if err == nil {
		t.Fatal("expected error on abrupt connection close, got nil")
	}
}

func TestSubscribeWithContext_CancellationNoGoroutineLeak(t *testing.T) {
	baseline := runtime.NumGoroutine()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, `{"id":"open1","event":"open","topic":"t"}`)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			errCh <- SubscribeWithContext(ctx, server.URL, "t", nil)
		}()
		time.Sleep(15 * time.Millisecond)
		cancel()
		err := <-errCh
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("iteration %d: expected context.Canceled, got %v", i, err)
		}
	}

	server.Close()
	waitForGoroutinesToSettle(t, baseline)
}

func TestSubscribeWithContext_IdleWatchdogTimeoutAndNoLeak(t *testing.T) {
	baseline := runtime.NumGoroutine()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := subscribeWithOptions(ctx, server.Client(), server.URL, "t", 80*time.Millisecond, nil)
	if err == nil || !strings.Contains(err.Error(), "idle timeout") {
		t.Fatalf("expected idle timeout error, got %v", err)
	}

	server.Close()
	waitForGoroutinesToSettle(t, baseline)
}

func TestSubscribeWithContext_WatchdogResetOnKeepalive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
		flusher.Flush()

		ticker := time.NewTicker(35 * time.Millisecond)
		defer ticker.Stop()
		for i := 0; i < 4; i++ {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				_, _ = fmt.Fprintln(w, `{"id":"ka","event":"keepalive","topic":"t"}`)
				flusher.Flush()
			}
		}
		_, _ = fmt.Fprintln(w, `{"id":"final","event":"message","topic":"t","message":"survived"}`)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var got NtfyMessage
	err := subscribeWithOptions(ctx, server.Client(), server.URL, "t", 90*time.Millisecond, func(msg NtfyMessage) {
		got = msg
		cancel()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled after receiving message, got %v", err)
	}
	if got.ID != "final" || got.Message != "survived" {
		t.Fatalf("unexpected message: %+v", got)
	}
}

func TestSubscribeWithContext_LargeJSONPayload(t *testing.T) {
	largeBody := strings.Repeat("A", 150*1024) // > 64 KiB default bufio.Scanner limit

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"id":"big1","event":"message","topic":"t","title":"Big","message":%q}`+"\n", largeBody)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var got NtfyMessage
	err := SubscribeWithContext(ctx, server.URL, "t", func(msg NtfyMessage) {
		got = msg
		cancel()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if len(got.Message) != len(largeBody) {
		t.Fatalf("expected message len %d, got %d", len(largeBody), len(got.Message))
	}
}

func TestSubscribeWithContext_SlowConnection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
		flusher.Flush()
		time.Sleep(60 * time.Millisecond)
		_, _ = fmt.Fprintln(w, `{"id":"slow1","event":"message","topic":"t","message":"delayed"}`)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var got NtfyMessage
	err := subscribeWithOptions(ctx, server.Client(), server.URL, "t", 200*time.Millisecond, func(msg NtfyMessage) {
		got = msg
		cancel()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if got.ID != "slow1" {
		t.Fatalf("expected slow1, got %+v", got)
	}
}
