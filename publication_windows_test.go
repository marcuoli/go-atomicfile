//go:build windows

package atomicfile

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestPublicationLockedDestinationPreservesLastRevision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.xlsx")
	publication, err := NewPublication(path, false)
	if err != nil {
		t.Fatal(err)
	}
	first, err := publication.CreateTemp(".checkpoint-*")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.WriteString("saved revision"); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if installed, err := publication.Commit(first.Name()); err != nil || !installed {
		t.Fatalf("first commit: %t, %v", installed, err)
	}
	pointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	// An Excel-style sharing lock permits reads but prohibits replacement.
	handle, err := windows.CreateFile(pointer, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	next, err := publication.CreateTemp(".checkpoint-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(next.Name())
	if _, err := next.WriteString("unsaved revision"); err != nil {
		t.Fatal(err)
	}
	if err := next.Close(); err != nil {
		t.Fatal(err)
	}
	if installed, err := publication.Commit(next.Name()); installed || err == nil {
		t.Fatalf("locked replacement succeeded: %t, %v", installed, err)
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "saved revision" {
		t.Fatalf("last revision damaged: %q, %v", content, err)
	}
}
