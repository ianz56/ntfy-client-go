//go:build !windows && !linux && !darwin

package main

// ShowNotification is a no-op stub on non-Windows platforms until v1.2.0 Linux support.
func ShowNotification(title, message, clickURL string) error {
	return nil
}
