//go:build !windows && !linux && !darwin

package main

// SaveConfigAndSetupAutoRun is a no-op stub on non-Windows platforms until v1.2.0.
func SaveConfigAndSetupAutoRun() error {
	return nil
}

// RemoveAutoRun is a no-op stub on non-Windows platforms until v1.2.0.
func RemoveAutoRun() error {
	return nil
}

// IsAutoRunRegistered is a no-op stub on non-Windows platforms until v1.2.0.
func IsAutoRunRegistered() bool {
	return false
}
