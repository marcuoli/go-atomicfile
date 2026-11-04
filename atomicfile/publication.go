package atomicfile

import (
	"crypto/sha256"
	"errors"
	"io"
	"os"
)

// Publication owns successive replacements of one inspected destination.
// It must be used serially. It never acquires fresh overwrite permission after
// construction, and detects observed content changes even when identity/mtime match.
type Publication struct {
	destination Destination
	digest      [sha256.Size]byte
	failed      bool
}

// NewPublication inspects path and records its initial overwrite permission.
// Existing contents are fingerprinted so later checkpoints can detect changes.
func NewPublication(path string, overwrite bool) (*Publication, error) {
	destination, err := Inspect(path, overwrite)
	if err != nil {
		return nil, err
	}
	publication := &Publication{destination: destination}
	if destination.initial != nil {
		publication.digest, _, err = publicationFingerprint(path)
		if err != nil {
			return nil, err
		}
	}
	return publication, nil
}

// CreateTemp creates a sibling staging file for the next checkpoint.
// The caller owns writing, closing and removing an unpublished temporary file.
func (publication *Publication) CreateTemp(pattern string) (*os.File, error) {
	if publication == nil || publication.failed {
		return nil, ErrUnsafeDestination
	}
	return publication.destination.CreateTemp(pattern)
}

// Commit returns whether replacement actually succeeded. All fallible revision
// bookkeeping is done before replacement so a successful commit needs no later
// path inspection and cannot be mistaken for an uncommitted checkpoint.
func (publication *Publication) Commit(temporaryPath string) (bool, error) {
	return publication.commit(temporaryPath, replace)
}

// commit injects only the platform replacement operation for fault validation.
func (publication *Publication) commit(temporaryPath string, replaceFile replaceOperation) (bool, error) {
	if publication == nil || publication.failed {
		return false, ErrUnsafeDestination
	}
	if publication.destination.initial != nil {
		currentDigest, _, err := publicationFingerprint(publication.destination.path)
		if err != nil || currentDigest != publication.digest {
			publication.failed = true
			return false, errors.Join(ErrDestinationChanged, err)
		}
	}
	digest, info, err := publicationFingerprint(temporaryPath)
	if err != nil {
		publication.failed = true
		return false, err
	}
	installed, err := publication.destination.commit(temporaryPath, replaceFile)
	if installed {
		publication.destination.initial = info
		publication.digest = digest
	}
	if err != nil {
		publication.failed = true
		return installed, err
	}
	return installed, nil
}

func publicationFingerprint(path string) ([sha256.Size]byte, os.FileInfo, error) {
	var digest [sha256.Size]byte
	entry, err := os.Lstat(path)
	if err != nil {
		return digest, nil, err
	}
	if entry.Mode()&os.ModeSymlink != 0 || !entry.Mode().IsRegular() {
		return digest, nil, ErrUnsafeDestination
	}
	file, err := os.Open(path)
	if err != nil {
		return digest, nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return digest, nil, err
	}
	// Windows identities are lazy. Materialize before the temporary path moves.
	if !info.Mode().IsRegular() || !os.SameFile(info, info) {
		return digest, nil, ErrUnsafeDestination
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return digest, nil, err
	}
	copy(digest[:], hash.Sum(nil))
	return digest, info, nil
}
