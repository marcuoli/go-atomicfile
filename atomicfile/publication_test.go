package atomicfile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPublicationRetainsOwnershipAcrossCheckpoints(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.xlsx")
	publication, err := NewPublication(path, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{"first", "second", "third"} {
		temporary, err := publication.CreateTemp(".checkpoint-*")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := temporary.WriteString(content); err != nil {
			t.Fatal(err)
		}
		if err := temporary.Close(); err != nil {
			t.Fatal(err)
		}
		committed, err := publication.Commit(temporary.Name())
		if err != nil || !committed {
			t.Fatalf("Commit = %v, %v", committed, err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != content {
			t.Fatalf("saved = %q, %v", got, err)
		}
	}
}

func TestPublicationRejectsSameFileEditWithRestoredMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.xlsx")
	if err := os.WriteFile(path, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	publication, err := NewPublication(path, true)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	temporary, err := publication.CreateTemp(".checkpoint-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.WriteString("later"); err != nil {
		t.Fatal(err)
	}
	if err := temporary.Close(); err != nil {
		t.Fatal(err)
	}
	committed, err := publication.Commit(temporary.Name())
	if committed || !errors.Is(err, ErrDestinationChanged) {
		t.Fatalf("Commit = %v, %v", committed, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "other" {
		t.Fatalf("foreign edit = %q, %v", got, err)
	}
}

func TestPublicationRejectsForeignReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.xlsx")
	if err := os.WriteFile(path, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	publication, err := NewPublication(path, true)
	if err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(filepath.Dir(path), "foreign")
	if err := os.WriteFile(foreign, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Replace(foreign, path, true); err != nil {
		t.Fatal(err)
	}
	temporary, err := publication.CreateTemp(".checkpoint-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(temporary.Name())
	if err := temporary.Close(); err != nil {
		t.Fatal(err)
	}
	committed, err := publication.Commit(temporary.Name())
	if committed || !errors.Is(err, ErrDestinationChanged) {
		t.Fatalf("Commit = %v, %v", committed, err)
	}
}

func TestPublicationFirstCommitFailurePreservesOriginal(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(map[bool]string{false: "absent", true: "existing"}[existing], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "results.xlsx")
			if existing {
				if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			publication, err := NewPublication(path, existing)
			if err != nil {
				t.Fatal(err)
			}
			committed, err := publication.Commit(filepath.Join(filepath.Dir(path), "missing"))
			if committed || err == nil {
				t.Fatalf("Commit = %v, %v", committed, err)
			}
			got, readErr := os.ReadFile(path)
			if existing && (readErr != nil || string(got) != "original") {
				t.Fatalf("saved = %q, %v", got, readErr)
			}
			if !existing && !errors.Is(readErr, os.ErrNotExist) {
				t.Fatal(readErr)
			}
		})
	}
}

func TestPublicationRejectsSymlinkTemporary(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "results.xlsx")
	target := filepath.Join(directory, "foreign.xlsx")
	if err := os.WriteFile(target, []byte("foreign"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(directory, "temporary.xlsx")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	publication, err := NewPublication(path, false)
	if err != nil {
		t.Fatal(err)
	}
	installed, err := publication.Commit(link)
	if installed || !errors.Is(err, ErrUnsafeDestination) {
		t.Fatalf("symlink temporary accepted: installed=%t, error=%v", installed, err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unsafe output installed: %v", err)
	}
}

func TestPublicationDisclosesInstallBeforeCleanupFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.xlsx")
	publication, err := NewPublication(path, false)
	if err != nil {
		t.Fatal(err)
	}
	temporary, err := publication.CreateTemp(".checkpoint-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.WriteString("installed revision"); err != nil {
		t.Fatal(err)
	}
	if err := temporary.Close(); err != nil {
		t.Fatal(err)
	}
	cleanupError := errors.New("temporary hard-link cleanup failed")
	installed, err := publication.commit(temporary.Name(), func(source, destination string, existing bool) (bool, error) {
		if existing {
			t.Fatal("unexpected overwrite permission")
		}
		if err := os.Link(source, destination); err != nil {
			return false, err
		}
		return true, cleanupError
	})
	if !installed || !errors.Is(err, cleanupError) {
		t.Fatalf("installed revision misreported: installed=%t, error=%v", installed, err)
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "installed revision" {
		t.Fatalf("installed destination=%q, error=%v", content, err)
	}
	if _, err := publication.CreateTemp(".after-failure-*"); !errors.Is(err, ErrUnsafeDestination) {
		t.Fatalf("publication continued after cleanup failure: %v", err)
	}
}
