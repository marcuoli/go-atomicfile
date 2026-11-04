package atomicfile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInspect(t *testing.T) {
	tests := []struct {
		name      string
		prepare   func(t *testing.T, path string)
		overwrite bool
		wantErr   error
	}{
		{name: "missing destination"},
		{
			name: "existing regular file without overwrite",
			prepare: func(t *testing.T, path string) {
				writeTestFile(t, path, "old")
			},
			wantErr: ErrDestinationExists,
		},
		{
			name: "existing regular file with overwrite",
			prepare: func(t *testing.T, path string) {
				writeTestFile(t, path, "old")
			},
			overwrite: true,
		},
		{
			name: "directory",
			prepare: func(t *testing.T, path string) {
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatal(err)
				}
			},
			overwrite: true,
			wantErr:   ErrUnsafeDestination,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "destination.out")
			if test.prepare != nil {
				test.prepare(t, path)
			}
			_, err := Inspect(path, test.overwrite)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Inspect() error = %v, want errors.Is(..., %v)", err, test.wantErr)
			}
		})
	}
}

func TestInspectRejectsSymlink(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "target.out")
	link := filepath.Join(directory, "destination.out")
	writeTestFile(t, target, "old")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	_, err := Inspect(link, true)
	if !errors.Is(err, ErrUnsafeDestination) {
		t.Fatalf("Inspect() error = %v, want ErrUnsafeDestination", err)
	}
}

func TestDestinationCreateTemp(t *testing.T) {
	directory := t.TempDir()
	destination, err := Inspect(filepath.Join(directory, "destination.out"), true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}

	temporary, err := destination.CreateTemp("publication-*.tmp")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	t.Cleanup(func() {
		_ = temporary.Close()
		_ = os.Remove(temporary.Name())
	})

	if got := filepath.Dir(temporary.Name()); got != directory {
		t.Errorf("temporary directory = %q, want %q", got, directory)
	}
	name := filepath.Base(temporary.Name())
	if !strings.HasPrefix(name, "publication-") || !strings.HasSuffix(name, ".tmp") {
		t.Errorf("temporary basename = %q, want publication-*.tmp", name)
	}
	info, err := temporary.Stat()
	if err != nil {
		t.Fatalf("temporary.Stat() error = %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Errorf("temporary mode = %v, want regular file", info.Mode())
	}
	// Windows exposes only the read-only attribute through os.Chmod, so it
	// cannot report the requested 0o600 permissions.
	if runtime.GOOS != "windows" {
		if got := info.Mode().Perm(); got != 0o600 {
			t.Errorf("temporary permissions = %#o, want %#o", got, 0o600)
		}
	}
}

func TestDestinationCreateTempWrapsCreateError(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "missing")
	destination, err := Inspect(filepath.Join(directory, "destination.out"), true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}

	temporary, err := destination.CreateTemp("publication-*.tmp")
	if temporary != nil {
		_ = temporary.Close()
		_ = os.Remove(temporary.Name())
		t.Fatalf("CreateTemp() temporary = %q, want nil", temporary.Name())
	}
	if !errors.Is(err, ErrTemporaryCreate) {
		t.Fatalf("CreateTemp() error = %v, want ErrTemporaryCreate", err)
	}
}

func TestDestinationCreateTempWrapsPermissionErrorAndCleansUp(t *testing.T) {
	directory := t.TempDir()
	destination, err := Inspect(filepath.Join(directory, "destination.out"), true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}

	temporary, err := destination.createTemp("publication-*.tmp", func(*os.File) error {
		return fs.ErrPermission
	})
	if temporary != nil {
		_ = temporary.Close()
		_ = os.Remove(temporary.Name())
		t.Fatalf("createTemp() temporary = %q, want nil", temporary.Name())
	}
	if !errors.Is(err, ErrTemporaryPermissions) {
		t.Fatalf("createTemp() error = %v, want ErrTemporaryPermissions", err)
	}
	temporaries, globErr := filepath.Glob(filepath.Join(directory, "publication-*.tmp"))
	if globErr != nil || len(temporaries) != 0 {
		t.Fatalf("temporary files = %v, error = %v; want none", temporaries, globErr)
	}
}

func TestDestinationZeroValueCreateTempFailsBeforeCreatingFile(t *testing.T) {
	t.Chdir(t.TempDir())
	var destination Destination

	temporary, err := destination.CreateTemp("zero-destination-*.tmp")
	if temporary != nil {
		_ = temporary.Close()
		_ = os.Remove(temporary.Name())
		t.Fatalf("CreateTemp() temporary = %q, want nil", temporary.Name())
	}
	if !errors.Is(err, ErrUnsafeDestination) {
		t.Fatalf("CreateTemp() error = %v, want ErrUnsafeDestination", err)
	}
	temporaries, globErr := filepath.Glob("zero-destination-*.tmp")
	if globErr != nil || len(temporaries) != 0 {
		t.Fatalf("temporary files = %v, error = %v; want none", temporaries, globErr)
	}
}

func TestDestinationZeroValueCommitFailsWithoutMovingSource(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "source.tmp")
	writeTestFile(t, source, "new")
	var destination Destination

	if err := destination.Commit(source); !errors.Is(err, ErrUnsafeDestination) {
		t.Fatalf("Commit() error = %v, want ErrUnsafeDestination", err)
	}
	assertFileContents(t, source, "new")
}

func TestDestinationCommitRejectsCreatedDestination(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "destination.out")
	destination, err := Inspect(path, true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	temporaryPath := createCommitTemp(t, destination, "new")
	writeTestFile(t, path, "intervening")

	err = destination.Commit(temporaryPath)
	if !errors.Is(err, ErrDestinationChanged) {
		t.Fatalf("Commit() error = %v, want ErrDestinationChanged", err)
	}
	assertFileContents(t, temporaryPath, "new")
	assertFileContents(t, path, "intervening")
}

func TestDestinationCommitRejectsRecreatedDestination(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "destination.out")
	interveningPath := filepath.Join(directory, "intervening.out")
	writeTestFile(t, path, "old")
	writeTestFile(t, interveningPath, "intervening")
	destination, err := Inspect(path, true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	temporaryPath := createCommitTemp(t, destination, "new")
	if err := os.Remove(path); err != nil {
		t.Fatalf("os.Remove(%q) error = %v", path, err)
	}
	if err := os.Rename(interveningPath, path); err != nil {
		t.Fatalf("os.Rename(%q, %q) error = %v", interveningPath, path, err)
	}

	// On Windows, os.FileInfo loads its file ID lazily. This assertion also
	// proves Inspect materialized the original identity before the path changed.
	err = destination.Commit(temporaryPath)
	if !errors.Is(err, ErrDestinationChanged) {
		t.Fatalf("Commit() error = %v, want ErrDestinationChanged", err)
	}
	assertFileContents(t, temporaryPath, "new")
	assertFileContents(t, path, "intervening")
}

func TestDestinationCommitRejectsRemovedDestination(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "destination.out")
	writeTestFile(t, path, "old")
	destination, err := Inspect(path, true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	temporaryPath := createCommitTemp(t, destination, "new")
	if err := os.Remove(path); err != nil {
		t.Fatalf("os.Remove(%q) error = %v", path, err)
	}

	err = destination.Commit(temporaryPath)
	if !errors.Is(err, ErrDestinationChanged) {
		t.Fatalf("Commit() error = %v, want ErrDestinationChanged", err)
	}
	assertFileContents(t, temporaryPath, "new")
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("destination exists or could not be inspected: %v", err)
	}
}

func TestDestinationCommitMovesToUnchangedMissingDestination(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "destination.out")
	destination, err := Inspect(path, true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	temporaryPath := createCommitTemp(t, destination, "new")

	if err := destination.Commit(temporaryPath); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	assertReplacedFile(t, temporaryPath, path, "new")
}

func TestDestinationCommitReplacesUnchangedExistingDestination(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "destination.out")
	writeTestFile(t, path, "old")
	destination, err := Inspect(path, true)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	temporaryPath := createCommitTemp(t, destination, "new")

	if err := destination.Commit(temporaryPath); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	assertReplacedFile(t, temporaryPath, path, "new")
}

func createCommitTemp(t *testing.T, destination Destination, content string) string {
	t.Helper()
	temporary, err := destination.CreateTemp("publication-*")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	temporaryPath := temporary.Name()
	t.Cleanup(func() {
		_ = os.Remove(temporaryPath)
	})
	if _, err := temporary.WriteString(content); err != nil {
		t.Fatalf("temporary.WriteString() error = %v", err)
	}
	if err := temporary.Close(); err != nil {
		t.Fatalf("temporary.Close() error = %v", err)
	}
	return temporaryPath
}

func assertFileContents(t *testing.T, path, want string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error = %v", path, err)
	}
	if got := string(content); got != want {
		t.Fatalf("file content = %q, want %q", got, want)
	}
}
