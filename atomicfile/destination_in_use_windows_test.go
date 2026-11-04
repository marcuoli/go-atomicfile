//go:build windows

package atomicfile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestCheckReplaceableUsesReplacementSharing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		share  uint32
		locked bool
	}{
		{"replacement blocked", windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE, true},
		{"replacement compatible reader", windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "result.xlsx")
			writeTestFile(t, path, "existing workbook")
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			pointer, err := windows.UTF16PtrFromString(path)
			if err != nil {
				t.Fatal(err)
			}
			handle, err := windows.CreateFile(pointer, windows.GENERIC_READ, tc.share, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
			if err != nil {
				t.Fatal(err)
			}
			err = CheckReplaceable(path)
			if closeErr := windows.CloseHandle(handle); closeErr != nil {
				t.Fatal(closeErr)
			}
			if errors.Is(err, ErrDestinationInUse) != tc.locked || (!tc.locked && err != nil) {
				t.Fatalf("replaceability = %v, locked=%t", err, tc.locked)
			}
			after, statErr := os.Stat(path)
			if statErr != nil || !os.SameFile(before, after) || before.ModTime() != after.ModTime() {
				t.Fatalf("probe changed original file: %v", statErr)
			}
			assertFileContents(t, path, "existing workbook")
			if err := CheckReplaceable(path); err != nil {
				t.Fatalf("probe retained a lock: %v", err)
			}
		})
	}
}

func TestCheckReplaceableDoesNotCreateMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.xlsx")
	if err := CheckReplaceable(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("probe created a file: %v", err)
	}
}

func TestReplaceClassifiesLateSharingViolation(t *testing.T) {
	directory := t.TempDir()
	path, next := filepath.Join(directory, "result.xlsx"), filepath.Join(directory, "next.tmp")
	writeTestFile(t, path, "saved workbook")
	writeTestFile(t, next, "new workbook")
	if err := CheckReplaceable(path); err != nil {
		t.Fatal(err)
	}
	pointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(pointer, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = Replace(next, path, true)
	if closeErr := windows.CloseHandle(handle); closeErr != nil {
		t.Fatal(closeErr)
	}
	if !errors.Is(err, ErrDestinationInUse) || !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Fatalf("late lock not classified: %v", err)
	}
	assertFileContents(t, path, "saved workbook")
	assertFileContents(t, next, "new workbook")
}

func TestReplaceReadOnlyFailureIsNotFileInUse(t *testing.T) {
	directory := t.TempDir()
	path, next := filepath.Join(directory, "result.xlsx"), filepath.Join(directory, "next.tmp")
	writeTestFile(t, path, "saved workbook")
	writeTestFile(t, next, "new workbook")
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, 0o600); err != nil {
			t.Error(err)
		}
	})
	if err := Replace(next, path, true); err == nil || errors.Is(err, ErrDestinationInUse) {
		t.Fatalf("read-only permission failure mislabeled: %v", err)
	}
	assertFileContents(t, path, "saved workbook")
}
