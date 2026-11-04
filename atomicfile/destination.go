package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var (
	// ErrUnsafeDestination indicates that the destination cannot be safely replaced.
	ErrUnsafeDestination = errors.New("unsafe destination")
	// ErrDestinationExists indicates that an existing destination requires overwrite permission.
	ErrDestinationExists = errors.New("destination exists")
	// ErrDestinationChanged indicates that the destination changed after inspection.
	ErrDestinationChanged = errors.New("destination changed")
	// ErrDestinationInUse indicates that another handle prevents replacement.
	ErrDestinationInUse = errors.New("destination is in use")
	// ErrTemporaryCreate indicates that a temporary file could not be created.
	ErrTemporaryCreate = errors.New("temporary file creation failed")
	// ErrTemporaryPermissions indicates that temporary file permissions could not be restricted.
	ErrTemporaryPermissions = errors.New("temporary file permission restriction failed")
)

// Destination is a destination path and its state when it was inspected.
// Only values returned by Inspect are usable; the zero value fails closed.
type Destination struct {
	path    string
	initial os.FileInfo
	valid   bool
}

// Inspect validates path as an atomic-replacement destination.
func Inspect(path string, overwrite bool) (Destination, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return Destination{path: path, valid: true}, nil
	}
	if err != nil {
		return Destination{}, fmt.Errorf("%w: %w", ErrUnsafeDestination, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return Destination{}, ErrUnsafeDestination
	}
	if !overwrite {
		return Destination{}, ErrDestinationExists
	}
	// Go's Windows FileInfo resolves the file ID lazily from its retained path.
	// Materialize it now so a later path replacement cannot change the identity
	// represented by initial. On Unix this is an immediate identity self-check.
	if !os.SameFile(info, info) {
		return Destination{}, ErrUnsafeDestination
	}
	return Destination{path: path, initial: info, valid: true}, nil
}

// CheckReplaceable probes an existing regular destination without changing it.
// The handle is released immediately; Commit still guards later publication.
func CheckReplaceable(path string) error {
	destination, err := Inspect(path, true)
	if err != nil || destination.initial == nil {
		return err
	}
	return checkReplaceable(path)
}

// CreateTemp creates a permission-restricted temporary file beside the destination.
func (destination Destination) CreateTemp(pattern string) (*os.File, error) {
	return destination.createTemp(pattern, func(temporary *os.File) error {
		// Always request owner-only permissions. Windows uses the owner-writable
		// bit to control its read-only attribute and does not expose exact bits.
		return temporary.Chmod(0o600)
	})
}

// createTemp accepts only the permission operation as a test seam so its
// failure classification and cleanup can be exercised without shared hooks.
func (destination Destination) createTemp(pattern string, restrictPermissions func(*os.File) error) (*os.File, error) {
	if !destination.valid {
		return nil, ErrUnsafeDestination
	}
	temporary, err := os.CreateTemp(filepath.Dir(destination.path), pattern)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTemporaryCreate, err)
	}
	if err := restrictPermissions(temporary); err != nil {
		_ = temporary.Close()
		_ = os.Remove(temporary.Name())
		return nil, fmt.Errorf("%w: %w", ErrTemporaryPermissions, err)
	}
	return temporary, nil
}

// Commit publishes a closed staging file after validating the inspected destination.
// An error can follow successful installation if staging-file cleanup fails.
// Use Publication.Commit when the caller needs an explicit installed result.
func (destination Destination) Commit(temporaryPath string) error {
	_, err := destination.commit(temporaryPath, replace)
	return err
}

type replaceOperation func(source, destination string, destinationExists bool) (bool, error)

func (destination Destination) commit(temporaryPath string, replaceFile replaceOperation) (bool, error) {
	if !destination.valid {
		return false, ErrUnsafeDestination
	}
	current, err := os.Lstat(destination.path)
	if destination.initial == nil {
		if errors.Is(err, os.ErrNotExist) {
			return replaceFile(temporaryPath, destination.path, false)
		}
		return false, ErrDestinationChanged
	}
	if err != nil ||
		current.Mode()&os.ModeSymlink != 0 ||
		!current.Mode().IsRegular() ||
		!os.SameFile(destination.initial, current) {
		return false, ErrDestinationChanged
	}
	return replaceFile(temporaryPath, destination.path, true)
}
