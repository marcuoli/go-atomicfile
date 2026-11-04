package atomicfile_test

import (
	"errors"
	legacy "github.com/marcuoli/go-atomicfile"
	core "github.com/marcuoli/go-atomicfile/atomicfile"
	"path/filepath"
	"testing"
)

func TestPublishedErrorAndStateAliases(t *testing.T) {
	if legacy.ErrUnsafeDestination != core.ErrUnsafeDestination || legacy.ErrDestinationChanged != core.ErrDestinationChanged || legacy.ErrDestinationInUse != core.ErrDestinationInUse {
		t.Fatal("published error identity changed")
	}
	var destination legacy.Destination
	var functional core.Destination = destination
	_, err := functional.CreateTemp("unused-*")
	if !errors.Is(err, legacy.ErrUnsafeDestination) {
		t.Fatal("zero-value error identity changed")
	}
	publication, err := legacy.NewPublication(filepath.Join(t.TempDir(), "settings.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	var functionalPublication *core.Publication = publication
	file, err := functionalPublication.CreateTemp("settings-*.tmp")
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
}
