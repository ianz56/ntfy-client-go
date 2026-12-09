package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSubscriptionManager_DeduplicationAndCancel(t *testing.T) {
	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	var started atomic.Int32
	var active atomic.Int32

	mgr := NewSubscriptionManager(rootCtx, func(ctx context.Context, server, topic string, handler func(NtfyMessage)) error {
		started.Add(1)
		active.Add(1)
		defer active.Add(-1)
		<-ctx.Done()
		return ctx.Err()
	}, func(title, message, clickURL string) error {
		return nil
	})

	mgr.Reload([]SubscriptionConfig{
		{Server: "https://ntfy.sh", Topic: "dup-topic"},
		{Server: "https://ntfy.sh/", Topic: "dup-topic"},
		{Server: "https://ntfy.sh", Topic: "other-topic"},
		{Server: "https://ntfy.sh", Topic: placeholderTopic},
	})

	if mgr.ActiveCount() != 2 {
		t.Fatalf("expected 2 active subscriptions, got %d", mgr.ActiveCount())
	}

	deadline := time.Now().Add(time.Second)
	for active.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if started.Load() != 2 || active.Load() != 2 {
		t.Fatalf("expected 2 workers running, started=%d active=%d", started.Load(), active.Load())
	}

	mgr.Stop()
	if active.Load() != 0 || mgr.ActiveCount() != 0 {
		t.Fatalf("expected all workers stopped, active=%d count=%d", active.Load(), mgr.ActiveCount())
	}
}

func TestSubscriptionManager_ReloadStopsOldWorkersBeforeStartingNew(t *testing.T) {
	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	var concurrentWorkers atomic.Int32
	var maxObserved atomic.Int32

	mgr := NewSubscriptionManager(rootCtx, func(ctx context.Context, server, topic string, handler func(NtfyMessage)) error {
		cur := concurrentWorkers.Add(1)
		for {
			prev := maxObserved.Load()
			if cur <= prev || maxObserved.CompareAndSwap(prev, cur) {
				break
			}
		}
		defer concurrentWorkers.Add(-1)

		// Simulate cleanup delay before exiting
		<-ctx.Done()
		time.Sleep(30 * time.Millisecond)
		return ctx.Err()
	}, func(title, message, clickURL string) error {
		return nil
	})

	mgr.Reload([]SubscriptionConfig{{Server: "https://ntfy.sh", Topic: "topic-a"}})
	time.Sleep(20 * time.Millisecond)

	mgr.Reload([]SubscriptionConfig{{Server: "https://ntfy.sh", Topic: "topic-b"}})
	time.Sleep(20 * time.Millisecond)

	mgr.Stop()

	// If old worker wasn't waited on before starting new worker, maxObserved would be 2.
	if maxObserved.Load() != 1 {
		t.Fatalf("expected no overlapping workers during reload, max concurrent=%d", maxObserved.Load())
	}
}

func TestSubscriptionManager_ReconnectAfterFailure(t *testing.T) {
	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	var attempts atomic.Int32
	var delivered atomic.Int32

	mgr := NewSubscriptionManager(rootCtx, func(ctx context.Context, server, topic string, handler func(NtfyMessage)) error {
		n := attempts.Add(1)
		if n == 1 {
			return errors.New("simulated disconnect")
		}
		handler(NtfyMessage{ID: "m1", Event: "message", Topic: topic, Message: "reconnected"})
		<-ctx.Done()
		return ctx.Err()
	}, func(title, message, clickURL string) error {
		delivered.Add(1)
		return nil
	})
	mgr.initialWait = 20 * time.Millisecond
	mgr.maxWait = 50 * time.Millisecond

	mgr.Reload([]SubscriptionConfig{{Server: "https://ntfy.sh", Topic: "reconnect-topic"}})

	deadline := time.Now().Add(2 * time.Second)
	for delivered.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	mgr.Stop()

	if attempts.Load() < 2 {
		t.Fatalf("expected reconnect attempt >= 2, got %d", attempts.Load())
	}
	if delivered.Load() != 1 {
		t.Fatalf("expected 1 delivered notification, got %d", delivered.Load())
	}
}

func TestRedactTopic(t *testing.T) {
	if got := redactTopic(""); got != "<empty>" {
		t.Fatalf("got %q", got)
	}
	if got := redactTopic("abc"); got != "****" {
		t.Fatalf("got %q", got)
	}
	if got := redactTopic("my-secret-topic"); got != "my***ic" {
		t.Fatalf("got %q", got)
	}
}

func TestWatchConfig_DetectsValidChangeAndIgnoresCorrupt(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	if err := saveConfigToPath(cfgPath, []SubscriptionConfig{{Server: "https://ntfy.sh", Topic: "initial"}}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	var reloads [][]SubscriptionConfig
	var done sync.WaitGroup
	done.Add(1)
	go func() {
		defer done.Done()
		watchConfig(ctx, cfgPath, 25*time.Millisecond, func(cfgs []SubscriptionConfig) {
			mu.Lock()
			reloads = append(reloads, cfgs)
			mu.Unlock()
		})
	}()

	// Write invalid JSON — watcher must ignore it
	if err := os.WriteFile(cfgPath, []byte(`[{"server":`), 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond)

	mu.Lock()
	if len(reloads) != 0 {
		mu.Unlock()
		t.Fatalf("expected 0 reloads on corrupt JSON, got %d", len(reloads))
	}
	mu.Unlock()

	// Write valid updated config — watcher must reload
	if err := saveConfigToPath(cfgPath, []SubscriptionConfig{{Server: "https://ntfy.sh", Topic: "updated"}}); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(time.Second)
	for {
		mu.Lock()
		n := len(reloads)
		mu.Unlock()
		if n >= 1 || time.Now().After(deadline) {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	mu.Lock()
	if len(reloads) != 1 || reloads[0][0].Topic != "updated" {
		mu.Unlock()
		t.Fatalf("expected 1 reload with updated topic, got %+v", reloads)
	}
	mu.Unlock()

	cancel()
	done.Wait()
}

func TestSubscriptionManager_ConcurrentReloadAndStopStress(t *testing.T) {
	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	mgr := NewSubscriptionManager(rootCtx, func(ctx context.Context, server, topic string, handler func(NtfyMessage)) error {
		<-ctx.Done()
		return ctx.Err()
	}, func(title, message, clickURL string) error {
		return nil
	})

	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 15; i++ {
				if (id+i)%5 == 0 {
					mgr.Stop()
				} else {
					mgr.Reload([]SubscriptionConfig{
						{Server: "https://ntfy.sh", Topic: "stress-a"},
						{Server: "https://ntfy.sh", Topic: "stress-b"},
					})
				}
				_ = mgr.ActiveCount()
			}
		}(g)
	}

	wg.Wait()
	mgr.Stop()
	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected 0 active subscriptions after Stop, got %d", mgr.ActiveCount())
	}
}
