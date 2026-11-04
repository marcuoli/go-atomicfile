//go:build !windows

// Package atomicfile provides platform-specific atomic file replacement.
package atomicfile

import "os"

// Open readers do not ordinarily prevent rename-based replacement on Unix.
// Inspect and Commit retain the platform's existing safety/error behavior.
func checkReplaceable(string) error { return nil }

// Replace moves source to destination. When destinationExists is false, it
// publishes with a hard link so an intervening destination cannot be
// overwritten. A true value authorizes the existing replacement behavior.
// If removing source after linking fails, destination is installed and the error
// reports only the cleanup failure; both paths can still exist.
func Replace(source, destination string, destinationExists bool) error {
	_, err := replace(source, destination, destinationExists)
	return err
}

func replace(source, destination string, destinationExists bool) (bool, error) {
	if destinationExists {
		err := os.Rename(source, destination)
		return err == nil, err
	}
	if err := os.Link(source, destination); err != nil {
		return false, err
	}
	// The destination is already installed even if source cleanup fails.
	return true, os.Remove(source)
}
