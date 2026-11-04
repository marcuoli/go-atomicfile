package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceMovesSourceToNewDestination(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "source.tmp")
	destination := filepath.Join(directory, "destination.out")
	writeTestFile(t, source, "new content")

	if err := Replace(source, destination, false); err != nil {
		t.Fatalf("Replace() error = %v", err)
	}
	assertReplacedFile(t, source, destination, "new content")
}

func TestReplaceDoesNotOverwriteUnexpectedDestination(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "source.tmp")
	destination := filepath.Join(directory, "destination.out")
	writeTestFile(t, source, "new content")
	writeTestFile(t, destination, "intervening content")

	if err := Replace(source, destination, false); err == nil {
		t.Fatal("Replace() overwrote a destination that was expected to be absent")
	}
	assertFileContents(t, source, "new content")
	assertFileContents(t, destination, "intervening content")
}

func TestReplaceReplacesExistingDestination(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "source.tmp")
	destination := filepath.Join(directory, "destination.out")
	writeTestFile(t, source, "new content")
	writeTestFile(t, destination, "old content")

	if err := Replace(source, destination, true); err != nil {
		t.Fatalf("Replace() error = %v", err)
	}
	assertReplacedFile(t, source, destination, "new content")
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v", path, err)
	}
}

func assertReplacedFile(t *testing.T, source, destination, want string) {
	t.Helper()
	if _, err := os.Stat(source); !os.IsNotExist(err) {
		t.Fatalf("source still exists or could not be inspected: %v", err)
	}
	content, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error = %v", destination, err)
	}
	if string(content) != want {
		t.Fatalf("destination content = %q, want %q", content, want)
	}
}
