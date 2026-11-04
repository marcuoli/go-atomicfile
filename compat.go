package atomicfile

import core "github.com/marcuoli/go-atomicfile/atomicfile"

// Destination is the published compatibility alias for the functional package type.
type Destination = core.Destination

// Publication is the published compatibility alias for serial publication state.
type Publication = core.Publication

var (
	// ErrUnsafeDestination retains the published error identity.
	ErrUnsafeDestination = core.ErrUnsafeDestination
	// ErrDestinationExists retains the published error identity.
	ErrDestinationExists = core.ErrDestinationExists
	// ErrDestinationChanged retains the published error identity.
	ErrDestinationChanged = core.ErrDestinationChanged
	// ErrDestinationInUse retains the published error identity.
	ErrDestinationInUse = core.ErrDestinationInUse
	// ErrTemporaryCreate retains the published error identity.
	ErrTemporaryCreate = core.ErrTemporaryCreate
	// ErrTemporaryPermissions retains the published error identity.
	ErrTemporaryPermissions = core.ErrTemporaryPermissions
)

// Inspect delegates destination admission to the functional package.
func Inspect(path string, overwrite bool) (Destination, error) { return core.Inspect(path, overwrite) }

// CheckReplaceable delegates the platform replacement probe.
func CheckReplaceable(path string) error { return core.CheckReplaceable(path) }

// NewPublication delegates construction of serial publication state.
func NewPublication(path string, overwrite bool) (*Publication, error) {
	return core.NewPublication(path, overwrite)
}

// Replace delegates platform replacement, including possible post-install cleanup errors.
func Replace(source, destination string, destinationExists bool) error {
	return core.Replace(source, destination, destinationExists)
}
