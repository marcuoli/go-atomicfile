//go:build windows

// Package atomicfile provides platform-specific atomic file replacement.
package atomicfile

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
)

func checkReplaceable(path string) error {
	pointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Replacement needs DELETE sharing, not exclusive read access. Readers that
	// allow replacement remain valid. OPEN_EXISTING never creates a destination.
	handle, err := windows.CreateFile(pointer, windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return replacementError(err)
	}
	return windows.CloseHandle(handle)
}

func replacementError(err error) error {
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return fmt.Errorf("%w: %w", ErrDestinationInUse, err)
	}
	return err
}

// Replace moves source to destination. When destinationExists is false,
// MoveFileEx is called without replacement permission so an intervening
// destination cannot be overwritten. A true value authorizes replacement.
func Replace(source, destination string, destinationExists bool) error {
	_, err := replace(source, destination, destinationExists)
	return err
}

func replace(source, destination string, destinationExists bool) (bool, error) {
	sourcePointer, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return false, err
	}
	destinationPointer, err := windows.UTF16PtrFromString(destination)
	if err != nil {
		return false, err
	}
	flags := uint32(windows.MOVEFILE_WRITE_THROUGH)
	if destinationExists {
		flags |= windows.MOVEFILE_REPLACE_EXISTING
	}
	err = windows.MoveFileEx(sourcePointer, destinationPointer, flags)
	// MoveFileEx can report ACCESS_DENIED for a sharing conflict. Confirm with
	// DELETE sharing rather than mislabeling permissions/read-only files as busy.
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		if probeErr := checkReplaceable(destination); errors.Is(probeErr, ErrDestinationInUse) {
			return false, errors.Join(err, probeErr)
		}
	}
	return err == nil, replacementError(err)
}
