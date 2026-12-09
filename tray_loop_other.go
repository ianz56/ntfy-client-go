//go:build !darwin

package main

import "context"

// runBackgroundEventLoop keeps the daemon alive until ctx is cancelled when
// the optional system tray is unavailable.
func runBackgroundEventLoop(ctx context.Context) {
	<-ctx.Done()
}
