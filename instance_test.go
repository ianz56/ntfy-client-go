package main

import (
	"testing"
)

func TestSingleInstanceLock(t *testing.T) {
	listener1, err := netListenSingleInstance()
	if err != nil {
		t.Fatalf("first netListenSingleInstance failed: %v", err)
	}

	// Second instance should fail to bind
	listener2, err := netListenSingleInstance()
	if err == nil {
		listener2.Close()
		listener1.Close()
		t.Fatal("expected second netListenSingleInstance to fail, but it succeeded")
	}

	// Close first listener
	if err := listener1.Close(); err != nil {
		t.Fatalf("failed to close listener1: %v", err)
	}

	// Now a new instance should succeed
	listener3, err := netListenSingleInstance()
	if err != nil {
		t.Fatalf("subsequent netListenSingleInstance failed after close: %v", err)
	}
	_ = listener3.Close()
}
