package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"sync"
	"time"
)

const (
	initialBackoff      = 1 * time.Second
	maxBackoff          = 2 * time.Minute
	healthyConnDuration = 15 * time.Second
)

// redactTopic masks sensitive topic names before logging.
func redactTopic(topic string) string {
	n := len(topic)
	if n == 0 {
		return "<empty>"
	}
	if n <= 4 {
		return "****"
	}
	return topic[:2] + "***" + topic[n-2:]
}

func redactSubscriptionKey(server, topic string) string {
	return fmt.Sprintf("%s/%s", server, redactTopic(topic))
}

// backoffWithJitter applies +/- 20% random jitter to a retry delay
// to avoid synchronized reconnect storms.
func backoffWithJitter(base time.Duration) time.Duration {
	if base <= 0 {
		return initialBackoff
	}
	// factor in [0.8, 1.2)
	factor := 0.8 + rand.Float64()*0.4
	jittered := time.Duration(float64(base) * factor)
	if jittered < 50*time.Millisecond {
		return 50 * time.Millisecond
	}
	return jittered
}

type SubscribeFunc func(ctx context.Context, server, topic string, handler func(NtfyMessage)) error
type NotifyFunc func(title, message, clickURL string) error

// SubscriptionManager manages the lifecycle of active ntfy subscription workers.
type SubscriptionManager struct {
	rootCtx     context.Context
	subscribeFn SubscribeFunc
	notifyFn    NotifyFunc

	mu          sync.Mutex
	runCancel   context.CancelFunc
	wg          sync.WaitGroup
	activeKeys  map[string]struct{}
	initialWait time.Duration
	maxWait     time.Duration
}

// NewSubscriptionManager creates a new SubscriptionManager bound to rootCtx.
func NewSubscriptionManager(rootCtx context.Context, subscribeFn SubscribeFunc, notifyFn NotifyFunc) *SubscriptionManager {
	if subscribeFn == nil {
		subscribeFn = SubscribeWithContext
	}
	if notifyFn == nil {
		notifyFn = ShowNotification
	}
	return &SubscriptionManager{
		rootCtx:     rootCtx,
		subscribeFn: subscribeFn,
		notifyFn:    notifyFn,
		activeKeys:  make(map[string]struct{}),
		initialWait: initialBackoff,
		maxWait:     maxBackoff,
	}
}

// Reload stops all existing workers, waits for them to exit cleanly,
// and starts workers for the deduplicated, validated configs.
func (m *SubscriptionManager) Reload(configs []SubscriptionConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.runCancel != nil {
		m.runCancel()
		m.wg.Wait()
		m.runCancel = nil
	}
	m.activeKeys = make(map[string]struct{})

	if m.rootCtx.Err() != nil {
		return
	}

	normalized := NormalizeSubscriptionsForRun(configs)
	if len(normalized) == 0 {
		return
	}

	runCtx, runCancel := context.WithCancel(m.rootCtx)
	m.runCancel = runCancel

	for _, cfg := range normalized {
		key := cfg.Server + "/" + cfg.Topic
		m.activeKeys[key] = struct{}{}

		m.wg.Add(1)
		go m.runWorker(runCtx, cfg)
	}
}

// Stop cancels all active subscription workers and waits for them to finish.
func (m *SubscriptionManager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.runCancel != nil {
		m.runCancel()
		m.wg.Wait()
		m.runCancel = nil
	}
	m.activeKeys = make(map[string]struct{})
}

// ActiveCount returns the number of currently configured active subscriptions.
func (m *SubscriptionManager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.activeKeys)
}

func (m *SubscriptionManager) runWorker(runCtx context.Context, cfg SubscriptionConfig) {
	defer m.wg.Done()

	backoff := m.initialWait
	redacted := redactSubscriptionKey(cfg.Server, cfg.Topic)

	for {
		if runCtx.Err() != nil {
			return
		}

		log.Printf("Connecting to subscription %s...", redacted)
		startTime := time.Now()

		err := m.subscribeFn(runCtx, cfg.Server, cfg.Topic, func(msg NtfyMessage) {
			title := msg.Title
			if title == "" {
				title = fmt.Sprintf("ntfy: %s", msg.Topic)
			}
			_ = m.notifyFn(title, msg.Message, msg.Click)
		})

		if runCtx.Err() != nil {
			return
		}

		if time.Since(startTime) > healthyConnDuration {
			backoff = m.initialWait
		}

		delay := backoffWithJitter(backoff)
		log.Printf("Subscription %s disconnected (%v). Retrying in %v...", redacted, err, delay.Round(time.Millisecond))

		timer := time.NewTimer(delay)
		select {
		case <-runCtx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		backoff *= 2
		if backoff > m.maxWait {
			backoff = m.maxWait
		}
	}
}

// watchConfig polls cfgPath for content changes and invokes onValidChange
// only when the configuration loads and parses cleanly.
func watchConfig(ctx context.Context, cfgPath string, pollInterval time.Duration, onValidChange func([]SubscriptionConfig)) {
	var lastHash [32]byte
	var hasHash bool

	if data, err := os.ReadFile(cfgPath); err == nil {
		lastHash = sha256.Sum256(data)
		hasHash = true
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			data, err := os.ReadFile(cfgPath)
			if err != nil {
				continue
			}

			hash := sha256.Sum256(data)
			if hasHash && hash == lastHash {
				continue
			}

			configs, err := loadConfigFromPath(cfgPath)
			if err != nil {
				log.Printf("Warning: Ignoring invalid configuration update: %v", err)
				continue
			}

			lastHash = hash
			hasHash = true
			log.Println("Configuration change detected, reloading subscriptions...")
			onValidChange(configs)
		}
	}
}
