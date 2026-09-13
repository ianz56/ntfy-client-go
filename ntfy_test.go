package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestSubscribeWithContext(t *testing.T) {
	var received NtfyMessage
	var wg sync.WaitGroup
	wg.Add(1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.WriteHeader(http.StatusOK)
		flusher.Flush()

		// Write message
		msg := `{"event":"message","id":"test1","topic":"testtopic","title":"Hello","message":"World"}` + "\n"
		_, _ = fmt.Fprint(w, msg)
		flusher.Flush()

		// Keep connection open until client closes
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go func() {
		_ = SubscribeWithContext(ctx, server.URL, "testtopic", func(msg NtfyMessage) {
			received = msg
			wg.Done()
			cancel()
		})
	}()

	wg.Wait()

	if received.ID != "test1" || received.Title != "Hello" || received.Message != "World" {
		t.Fatalf("unexpected message received: %+v", received)
	}
}
