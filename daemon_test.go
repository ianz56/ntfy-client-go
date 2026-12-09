package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type mockFailingTray struct {
	initErr error
	runErr  error
	removed atomic.Bool
}

func (m *mockFailingTray) Init(icon []byte, tooltip string, onSettings func(), onExit func()) error {
	return m.initErr
}

func (m *mockFailingTray) Run() error {
	return m.runErr
}

func (m *mockFailingTray) Remove() {
	m.removed.Store(true)
}

func TestTrayInitFailureDoesNotBlockCoreFunctionality(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, `{"id":"m1","event":"message","topic":"alerts","title":"Ping","message":"Body","click":"https://example.com"}`)
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	var deliveredTitle, deliveredMsg, deliveredURL string
	var deliveredCount atomic.Int32
	var mu sync.Mutex

	subMgr := NewSubscriptionManager(rootCtx, SubscribeWithContext, func(title, message, clickURL string) error {
		mu.Lock()
		deliveredTitle = title
		deliveredMsg = message
		deliveredURL = clickURL
		mu.Unlock()
		deliveredCount.Add(1)
		return nil
	})
	defer subMgr.Stop()

	tray := &mockFailingTray{initErr: errors.New("simulated tray init failure")}
	trayAvailable := true
	if err := tray.Init(nil, "ntfy", nil, nil); err != nil {
		trayAvailable = false
	}
	if trayAvailable {
		t.Fatal("expected trayAvailable == false")
	}

	subMgr.Reload([]SubscriptionConfig{{Server: server.URL, Topic: "alerts"}})

	loopDone := make(chan struct{})
	go func() {
		runEventLoop(rootCtx, tray, trayAvailable, func(ctx context.Context) {
			<-ctx.Done()
		})
		close(loopDone)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for deliveredCount.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}

	if deliveredCount.Load() != 1 {
		t.Fatalf("expected notification delivery despite tray failure, got count=%d", deliveredCount.Load())
	}

	mu.Lock()
	if deliveredTitle != "Ping" || deliveredMsg != "Body" || deliveredURL != "https://example.com" {
		mu.Unlock()
		t.Fatalf("unexpected notification: title=%q msg=%q url=%q", deliveredTitle, deliveredMsg, deliveredURL)
	}
	mu.Unlock()

	rootCancel()
	subMgr.Stop()
	tray.Remove()

	select {
	case <-loopDone:
	case <-time.After(time.Second):
		t.Fatal("fallback event loop did not exit on context cancellation")
	}
	if !tray.removed.Load() {
		t.Fatal("expected tray.Remove() to be called on shutdown")
	}
}

func TestTrayRuntimeErrorFallsBackToBackgroundLoop(t *testing.T) {
	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	tray := &mockFailingTray{runErr: errors.New("simulated runtime tray crash")}
	var fallbackEntered atomic.Bool

	loopDone := make(chan struct{})
	go func() {
		runEventLoop(rootCtx, tray, true, func(ctx context.Context) {
			fallbackEntered.Store(true)
			<-ctx.Done()
		})
		close(loopDone)
	}()

	deadline := time.Now().Add(time.Second)
	for !fallbackEntered.Load() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !fallbackEntered.Load() {
		t.Fatal("expected fallbackLoop to run after tray.Run() error")
	}

	rootCancel()
	select {
	case <-loopDone:
	case <-time.After(time.Second):
		t.Fatal("runEventLoop did not exit after rootCtx cancellation")
	}
}

func TestSubscriptionManager_MultipleSubscriptionsSimultaneousDelivery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
		switch r.URL.Path {
		case "/topic-one/json":
			_, _ = fmt.Fprintln(w, `{"id":"1","event":"message","topic":"topic-one","message":"msg-one"}`)
		case "/topic-two/json":
			_, _ = fmt.Fprintln(w, `{"id":"2","event":"message","topic":"topic-two","message":"msg-two"}`)
		}
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	var mu sync.Mutex
	got := make(map[string]bool)

	subMgr := NewSubscriptionManager(rootCtx, SubscribeWithContext, func(title, message, clickURL string) error {
		mu.Lock()
		got[message] = true
		mu.Unlock()
		return nil
	})
	defer subMgr.Stop()

	subMgr.Reload([]SubscriptionConfig{
		{Server: server.URL, Topic: "topic-one"},
		{Server: server.URL, Topic: "topic-two"},
	})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		done := got["msg-one"] && got["msg-two"]
		mu.Unlock()
		if done {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	mu.Lock()
	ok := got["msg-one"] && got["msg-two"]
	mu.Unlock()
	if !ok {
		t.Fatalf("expected both subscriptions to deliver messages, got %+v", got)
	}
}
